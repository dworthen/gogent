package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/dworthen/gogent/internal/util"
	copilot "github.com/microsoft/copilot-sdk/go/v2"
)

type Reply struct {
	Type    string
	Message string
	Err     error
}

type Agent struct {
	config           AgentConfig
	llmConfig        *LLMConfig
	existingSession  bool
	systemPrompt     string
	environmentBlock string
	skills           []Skill
	instructions     string
	tools            []copilot.Tool
	transcript       *Transcript
	llm              Model
	meter            meter
	OnDelta          func(string)
	OnReply          func(reply Reply)
	OnToolStart      func(call ToolCall)
	OnToolEnd        func(call ToolCall, fullPath string, result string)
	inbox            chan string
	replies          chan Reply
	notes            []string
	isFirstMessage   bool
	githubToken      string
	ctx              context.Context
}

func (a *Agent) Validate() error {
	err := a.config.Validate()
	if err != nil {
		return err
	}
	if a.llmConfig == nil {
		return errors.New("LLMConfig is not set")
	}
	err = a.llmConfig.Validate()
	if err != nil {
		return err
	}
	if a.systemPrompt == "" {
		return errors.New("SystemPrompt is not set. Explicitly set system prompt or specify workflow")
	}
	return nil
}

func (a *Agent) saveLLMConfig() error {
	data, err := json.MarshalIndent(a.llmConfig, "", "  ")
	if err != nil {
		return err
	}
	return util.WriteAtomic(a.config.LLMConfigPath(), data, 0o600)
}

func (a *Agent) GetDefaultLLMConfig() *LLMConfig {
	data, err := os.ReadFile(a.config.DefaultLLMConfigPath())
	if err != nil {
		return nil
	}
	var cfg LLMConfig
	if err = json.Unmarshal(data, &cfg); err != nil {
		return nil
	}
	return &cfg
}

func (a *Agent) SetDefaultLLMConfig(llmConfig *LLMConfig) error {
	data, err := json.MarshalIndent(llmConfig, "", "  ")
	if err != nil {
		return err
	}
	return util.WriteAtomic(a.config.DefaultLLMConfigPath(), data, 0o600)
}

func (a *Agent) loadLLMConfig() {
	if a.llmConfig != nil {
		return
	}

	data, err := os.ReadFile(a.config.LLMConfigPath())
	if err != nil {
		a.llmConfig = a.GetDefaultLLMConfig()
		return
	}
	var cfg LLMConfig
	if err = json.Unmarshal(data, &cfg); err != nil {
		a.llmConfig = a.GetDefaultLLMConfig()
		return
	}
	a.llmConfig = &cfg
}

func (a *Agent) saveMeter() error {
	data, err := json.MarshalIndent(a.meter, "", "  ")
	if err != nil {
		return err
	}
	return util.WriteAtomic(a.config.MeterPath(), data, 0o600)
}

func (a *Agent) loadMeter() error {
	data, err := os.ReadFile(a.config.MeterPath())
	if errors.Is(err, os.ErrNotExist) {
		a.meter = meter{}
		return nil
	}
	if err != nil {
		return err
	}
	var cfg meter
	if err = json.Unmarshal(data, &cfg); err != nil {
		return err
	}
	a.meter = cfg
	return nil
}

func (a *Agent) SetLLMConfig(llmConfig *LLMConfig) error {
	a.llmConfig = llmConfig
	return a.saveLLMConfig()
}

func (a *Agent) ListModels() ([]ModelDetails, error) {
	return a.llm.ListModels(a.ctx)
}

func (a *Agent) MeterLine() string {
	return a.meter.line(a.config.ContextWindow)
}

func (a *Agent) GetSkills() []Skill {
	return a.skills
}

func (a *Agent) GetSystemPrompt() string {
	return a.systemPrompt
}

func (a *Agent) GetEnvironmentBlock() string {
	return a.environmentBlock
}

func (a *Agent) GetInstructions() string {
	return a.instructions
}

func (a *Agent) GetLLMConfig() *LLMConfig {
	return a.llmConfig
}

func (a *Agent) GetConfig() AgentConfig {
	return a.config
}

func (a *Agent) GetTools() []copilot.Tool {
	return a.tools
}

func (a *Agent) IsExistingSession() bool {
	return a.existingSession
}

func (a *Agent) GetTranscript() *Transcript {
	return a.transcript
}

func (a *Agent) ListSessions() ([]string, error) {
	return util.ListDirectories(a.config.SessionsDirPath())
}

func (a *Agent) GetWorkflows() ([]Workflow, error) {
	return discoverWorkflows(a.config.RootWorkflowsDirPath(), a.config.WorkDir)
}

func (a *Agent) DeleteSession() error {
	if a.config.SessionName == "" { // never remove the whole sessions directory
		return errors.New("no session name set")
	}
	// The session directory holds transcript.json, meter.json, log/, outputs/...
	// RemoveAll returns nil if it is already gone.
	return os.RemoveAll(a.config.SessionDirPath())
}

func (a *Agent) GetContextBlock() string {
	return joinContextBlocks(
		a.environmentBlock,
		a.instructions,
		skillsIndex(a.skills),
	)
}

func (a *Agent) QueueMessage(msg string) {
	msg = expandSkillCommand(msg, a.skills)
	if !a.existingSession && a.isFirstMessage {
		msg = a.GetContextBlock() + msg
		a.isFirstMessage = false
	}
	a.inbox <- msg
}

func (a *Agent) Run() {
	a.loadLLMConfig()

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		for reply := range a.replies {
			if a.OnReply != nil {
				a.OnReply(reply)
			}
		}
	}()
	// Run is the only sender on replies, so it closes it on every exit path,
	// then waits until every reply has been handed to OnReply.
	defer func() {
		close(a.replies)
		wg.Wait()
	}()

	if err := a.Validate(); err != nil {
		a.replies <- Reply{
			Type:    "error",
			Message: "",
			Err:     err,
		}
		return
	}

	if err := os.MkdirAll(a.config.OutputsDirPath(), 0o700); err != nil {
		a.replies <- Reply{
			Type:    "error",
			Message: "",
			Err:     err,
		}
		return
	}

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "bash"
	}
	shellName := filepath.Base(shell)

	for {
		var firstMessage string
		select {
		case <-a.ctx.Done():
			a.replies <- Reply{
				Type:    "error",
				Message: "",
				Err:     fmt.Errorf("cancelled. ...exiting"),
			}
			return
		case m, ok := <-a.inbox:
			if !ok { // Close was called and all queued messages are handled: normal exit
				return
			}
			firstMessage = m
		}
		a.meter.Turn = 0
		startTime := time.Now()
		for start := a.meter.Turn; ; {
			if a.config.MaxTurns > 0 && a.meter.Turn-start >= a.config.MaxTurns {
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     fmt.Errorf("max turns exceeded: %d", a.config.MaxTurns),
				}
				break
			}
			if err := a.ctx.Err(); err != nil {
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     fmt.Errorf("cancelled. ...exiting"),
				}
				return
			}

			a.adopt()                    // 1. model or user edits of transcript.json
			a.deliverQueue(firstMessage) // 2. messages typed mid-turn join here
			firstMessage = ""            // deliver the request only on the first turn
			a.flushNotes()               // 3. system notes are appended to the transcript
			a.meter.TotalTurns++
			a.meter.Turn++

			sent := a.transcript.Items

			request := ModelRequest{
				Model:   a.llmConfig.Model,
				Effort:  a.llmConfig.ReasoningEffort,
				Prompt:  a.systemPrompt,
				Tools:   a.tools,
				Items:   sent,
				OnDelta: a.OnDelta,
			}
			resp, err := a.llm.Infer(a.ctx, request)
			var apiErr *APIError
			if errors.As(err, &apiErr) && a.transcript.Edited && (apiErr.Status == 400 || apiErr.Status == 422) {
				if err := a.transcript.RestoreGood(); err == nil { // 4. Recovery, not stategy
					a.notes = append(a.notes, "[harness] the API rejected you edited transcript; "+
						"the last accepted transcript was restored")
					continue
				}
			}
			if err != nil {
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     fmt.Errorf("error calling LLM API %w", err),
				}
				break
			}

			_ = a.transcript.MarkGood(sent)
			a.meter.add(resp.Usage)
			_ = a.saveMeter()
			a.transcript.Items = append(a.transcript.Items, resp.Reply)
			if resp.Refused {
				err = a.transcript.Save()
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     fmt.Errorf("response refused %w", err),
				}
				break
			}

			interrupted := false
			for k, call := range resp.Reply.ToolCalls { // 5. Gogent, not copilot, runs every command
				// Every tool call must get a tool result, even if the turn was
				// interrupted; otherwise the API rejects the transcript (400).
				if interrupted {
					a.transcript.Items = append(a.transcript.Items, Item{
						Role:       "tool",
						ToolCallID: call.ID,
						Content:    "[harness] not run: the person interrupted the turn",
					})
					continue
				}
				out := filepath.Join(a.config.OutputsDirPath(), fmt.Sprintf("t%d_%d.txt", a.meter.TotalTurns, k+1))
				if a.OnToolStart != nil {
					a.OnToolStart(call)
				}
				result := "unknown tool " + call.Function.Name
				if call.Function.Name == shellName {
					var runErr error
					if result, runErr = runBash(a.ctx, a.config, call.Function.Arguments, out); runErr != nil {
						interrupted = true
						result = fmt.Sprintf("[harness] interrupted: %v", runErr)
					}
				}
				if a.OnToolEnd != nil {
					a.OnToolEnd(call, out, result)
				}
				a.transcript.Items = append(a.transcript.Items, Item{
					Role:       "tool",
					ToolCallID: call.ID,
					Content:    result,
				})
			}
			if interrupted { // save a consistent transcript, then stop like other cancellations
				saveErr := a.transcript.Save()
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     errors.Join(fmt.Errorf("cancelled: %w", a.ctx.Err()), saveErr),
				}
				return
			}

			a.adopt()      // 5. a command may have rewritten the transcript mid-turn.
			a.flushNotes() // 6. any system notes generated by the command are appended to the transcript
			a.meter.Duration = time.Since(startTime).Minutes()
			a.transcript.Items = append(a.transcript.Items, Item{
				Role:    "user",
				Content: a.MeterLine(),
			})
			if err := a.transcript.Save(); err != nil {
				a.replies <- Reply{
					Type:    "error",
					Message: "",
					Err:     fmt.Errorf("failed to save transcript: %w", err),
				}
				return
			}
			if len(resp.Reply.ToolCalls) == 0 && !resp.Truncated {
				a.replies <- Reply{
					Type:    "assistant",
					Message: resp.Reply.Content,
					Err:     nil,
				}
				a.replies <- Reply{
					Type:    "meter",
					Message: a.MeterLine(),
					Err:     nil,
				}
				break
			}
		}
	}
}

func (a *Agent) adopt() {
	note, err := a.transcript.AdoptEdits()
	if err != nil {
		note = fmt.Sprintf("[harness] transcript.json could not be read: %v", err)
	}
	if note != "" {
		a.notes = append(a.notes, note)
	}
}

func (a *Agent) deliverQueue(firstMessage string) {
	if firstMessage != "" {
		a.transcript.Items = append(a.transcript.Items, Item{
			Role:    "user",
			Content: firstMessage,
		})
	}
	for {
		select {
		case text, ok := <-a.inbox:
			if !ok { // closed: a receive would succeed forever with ""
				return
			}
			a.transcript.Items = append(a.transcript.Items, Item{
				Role:    "user",
				Content: text,
			})
		default:
			return
		}
	}
}

func (a *Agent) flushNotes() {
	if len(a.notes) == 0 {
		return
	}
	text := strings.Join(a.notes, "\n")
	a.transcript.Items = append(a.transcript.Items, Item{
		Role:    "user",
		Content: text,
	})
	a.notes = nil
}

func NewAgent(ctx context.Context, config AgentConfig, opts ...func(*Agent)) (*Agent, error) {

	if config.SessionName == "" {
		config.SessionName = util.GenerateRandomHex(8)
	}

	if err := initWorkflowFiles(config.RootWorkflowsDirPath()); err != nil {
		return nil, err
	}

	if err := initSkillFiles(config.RootSkillsDirPath()); err != nil {
		return nil, err
	}

	transcript := &Transcript{
		Dir: config.SessionDirPath(),
	}
	if _, err := transcript.AdoptEdits(); err != nil {
		return nil, err
	}
	transcript.Edited = false

	agent := &Agent{
		config:           config,
		existingSession:  len(transcript.Items) > 0,
		environmentBlock: getEnvironmentBlock(config.WorkDir, config.BashTimeoutS),
		skills:           discoverSkills(config.RootSkillsDirPath(), config.WorkDir),
		instructions:     instructionSections(config.AgentHomeDir, config.WorkDir, config.InstructionsMaxChars),
		tools:            []copilot.Tool{bashToolDefinition()},
		transcript:       transcript,
		inbox:            make(chan string, 16),
		replies:          make(chan Reply),
		isFirstMessage:   true,
		ctx:              ctx,
		githubToken:      "",
		systemPrompt:     "",
	}

	for _, opt := range opts {
		opt(agent)
	}

	if agent.systemPrompt == "" {
		p, err := getWorkflow(config.RootWorkflowsDirPath(), config.WorkDir, config.Workflow, config.TranscriptPath())
		if err != nil {
			return nil, err
		}
		agent.systemPrompt = p
	}

	if agent.llm == nil {
		llm, err := NewCopilot(ctx, config.AgentHomeDir, agent.githubToken)
		if err != nil {
			return nil, err
		}
		agent.llm = llm
	}

	if err := agent.loadMeter(); err != nil {
		return nil, err
	}

	return agent, nil
}

func AgentWithLLM(llm Model) func(*Agent) {
	return func(agent *Agent) {
		agent.llm = llm
	}
}

func AgentWithGitHubToken(token string) func(*Agent) {
	return func(agent *Agent) {
		agent.githubToken = token
	}
}

func AgentWithSystemPrompt(systemPrompt string) func(*Agent) {
	return func(agent *Agent) {
		agent.systemPrompt = systemPrompt
	}
}

// Close says no more messages will be queued. Run finishes the messages
// already queued, then returns; Run closes replies itself.
func (a *Agent) Close() {
	close(a.inbox)
}
