package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	copilot "github.com/microsoft/copilot-sdk/go/v2"
	"github.com/microsoft/copilot-sdk/go/v2/rpc"
)

// APIError carries only a status and a fixed message: service errors can
// contain URLs, headers or tokens, and they must not reach the transcript.
type APIError struct {
	Status int
	Msg    string
}

func (e *APIError) Error() string { return fmt.Sprintf("copilot: %s (status %d)", e.Msg, e.Status) }

var ErrNotSignedIn = errors.New("not signed in with GitHub Copilot")

// Copilot is the provider. One long-lived client; one disposable session per inference.
type Copilot struct{ client *copilot.Client }

func NewCopilot(ctx context.Context, gogentHome string, ghToken string) (Model, error) {
	client := copilot.NewClient(&copilot.ClientOptions{
		Mode: copilot.ModeEmpty, // no built-in tools, no ambient context: opt in to nothing
		Runtime: copilot.InProcessConnection{
			BaseDirectory: filepath.Join(gogentHome, "copilot-sdk"), // not ~/.copilot
		},
		GitHub: copilot.ClientGitHubOptions{
			Token: ghToken,
		},
	})

	if err := client.Start(ctx); err != nil {
		return nil, err
	}
	status, err := client.GetAuthStatus(ctx)
	if err == nil && !status.IsAuthenticated {
		err = ErrNotSignedIn
	}
	if err != nil {
		_ = client.Stop()
		return nil, err
	}
	return &Copilot{client: client}, nil
}

func (c *Copilot) ListModels(ctx context.Context) ([]ModelDetails, error) {
	copilotModels, err := c.client.ListModels(ctx)
	if err != nil {
		return nil, err
	}
	models := []ModelDetails{}
	for _, m := range copilotModels {
		if m.ID == "" || m.Name == "" {
			continue
		}
		if len(m.SupportedReasoningEfforts) == 0 {
			continue
		}
		if *m.DefaultReasoningEffort == "" {
			continue
		}

		models = append(models, ModelDetails{
			ID:                        m.ID,
			Name:                      m.Name,
			DefaultReasoningEffort:    *m.DefaultReasoningEffort,
			SupportedReasoningEfforts: m.SupportedReasoningEfforts,
		})
	}
	return models, nil
}

func (c *Copilot) Close() error { return c.client.Stop() }

// sessionOptions turns off everything that would decide something for the model.
func sessionOptions(req ModelRequest) *copilot.CreateSessionOptions {
	off, on := copilot.Bool(false), copilot.Bool(true)
	oneToolTurn, noContinues := uint32(1), int64(0)
	available := make([]string, len(req.Tools))
	for i, t := range req.Tools {
		available[i] = "custom:" + t.Name
	}
	return &copilot.CreateSessionOptions{
		Model:                 req.Model,
		SystemMessage:         &copilot.SystemMessageConfig{Mode: "replace", Content: req.Prompt},
		Tools:                 copilot.SessionToolOptions{Definitions: req.Tools, AvailableTools: available},
		EnableConfigDiscovery: off,
		Instructions:          copilot.CreateSessionInstructionOptions{SkipCustomInstructions: on},
		Hooks:                 copilot.SessionHookOptions{EnableRepositoryHooks: off, EnableHostHooks: off},
		Skills:                copilot.SessionSkillOptions{Enabled: off},
		State: copilot.SessionStateOptions{
			InfiniteSessions:        &copilot.InfiniteSessionConfig{Enabled: off}, // no auto-compaction
			Memory:                  &copilot.MemoryConfiguration{Enabled: false},
			EnableCrossSessionStore: off,
			SkipEmbeddingRetrieval:  on,
		},
		Execution: copilot.SessionExecutionOptions{
			MaxToolTurns: &oneToolTurn, // propose tool calls once, then hand back
			Autopilot:    &rpc.AutopilotOptions{ContinuationEnabled: off, MaxContinues: &noContinues},
		},
		GitHub:    copilot.SessionGitHubOptions{FetchManagedSettings: on},
		Events:    copilot.SessionEventOptions{Streaming: on},
		Inference: copilot.SessionInferenceOptions{ReasoningEffort: req.Effort},
	}
}

// Infer makes exactly one model inference over the whole transcript.
func (c *Copilot) Infer(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	session, err := c.client.CreateSession(ctx, sessionOptions(req))
	if err != nil {
		return nil, err
	}
	defer func() {
		// The tool has no handler: abort rather than invent a result, then forget the session.
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = session.Abort(cleanup)
		_ = c.client.DeleteSession(cleanup, session.SessionID)
	}()

	t := newTurn(req.OnDelta)
	unsubscribe := session.On(t.handle) // subscribe before sending, so no event is missed
	defer unsubscribe()

	if err := checkPolicy(ctx, session); err != nil {
		return nil, err
	}
	events, err := toHistory(req.Items)
	if err != nil {
		return nil, err
	}
	if _, err := session.RPC.History.ImportConversation(ctx,
		&rpc.SessionHistoryImportConversationRequest{Events: events}); err != nil {
		return nil, err
	}
	one := int64(1)
	if _, err := session.RPC.SendMessages(ctx,
		&rpc.SendMessagesRequest{Messages: []rpc.SendMessageItem{}, MaxToolTurns: &one}); err != nil {
		return nil, err
	}
	select {
	case <-t.done:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err := checkPolicy(ctx, session); err != nil {
		return nil, err
	}
	return t.result()
}

// toHistory replays the transcript as Copilot session events. Nothing is executed.
func toHistory(items []Item) ([]rpc.HistoryImportConversationEvent, error) {
	args := func(s string) json.RawMessage {
		if s == "" {
			s = "{}"
		}
		return json.RawMessage(s)
	}
	var events []rpc.HistoryImportConversationEvent
	for i, it := range items {
		switch it.Role {
		case "user":
			msg := rpc.HistoryImportUserMessage{Content: it.Content}
			for k, p := range it.Parts {
				if p.Type != "image_url" {
					continue
				}
				data, mimeType, name, err := loadImage(p.ImageURL.URL)
				if err != nil {
					return nil, fmt.Errorf("transcript item %d, part %d: %w", i, k, err)
				}
				msg.Attachments = append(msg.Attachments, rpc.HistoryImportAttachment{
					Type: rpc.HistoryImportAttachmentTypeBlob, Data: data, MIMEType: mimeType, DisplayName: name})
			}
			events = append(events, rpc.HistoryImportConversationEventUserMessage{Data: msg})
		case "assistant":
			msg := rpc.HistoryImportAssistantMessage{MessageID: fmt.Sprintf("gogent-%d", i), Content: it.Content}
			for _, c := range it.ToolCalls {
				msg.ToolRequests = append(msg.ToolRequests, rpc.HistoryImportToolRequest{
					ToolCallID: c.ID, Name: c.Function.Name, Arguments: args(c.Function.Arguments)})
			}
			events = append(events, rpc.HistoryImportConversationEventAssistantMessage{Data: msg})
			for _, c := range it.ToolCalls {
				events = append(events, rpc.HistoryImportConversationEventToolExecutionStart{
					Data: rpc.HistoryImportToolInvocation{
						ToolCallID: c.ID, ToolName: c.Function.Name, Arguments: args(c.Function.Arguments)}})
			}
		case "tool":
			events = append(events, rpc.HistoryImportConversationEventToolExecutionComplete{
				Data: rpc.HistoryImportToolCompletion{ToolCallID: it.ToolCallID, Success: true,
					Result: &rpc.HistoryImportToolOutput{Content: it.Content}}})
		default:
			return nil, fmt.Errorf("unsupported transcript role %q", it.Role)
		}
	}
	return events, nil
}

func checkPolicy(ctx context.Context, s *copilot.Session) error {
	// p, err := s.RPC.ManagedSettings.Get(ctx)
	// if err != nil {
	// 	return err
	// }
	// fmt.Printf("Managed settings: %+v\n", p)
	// if p == nil || p.FailClosed || len(p.ManagedKeys) > 0 || p.BypassPermissionsDisabled ||
	// 	p.PolicyHelperFailure != nil ||
	// 	(p.SandboxEnabledByUndeterminedPolicy != nil && *p.SandboxEnabledByUndeterminedPolicy) {
	// 	return &APIError{Status: 403, Msg: "this connection has managed settings; use an approved Copilot client"}
	// }
	return nil
}

// turn collects one inference from the session's event stream.
type turn struct {
	mu       sync.Mutex
	onDelta  func(string)
	active   bool
	messages []*copilot.AssistantMessageData
	usage    *copilot.AssistantUsageData
	err      error
	done     chan struct{}
	once     sync.Once
}

func newTurn(onDelta func(string)) *turn { return &turn{onDelta: onDelta, done: make(chan struct{})} }

func (t *turn) finish(err error) { t.once.Do(func() { t.err = err; close(t.done) }) }

func (t *turn) handle(ev copilot.SessionEvent) {
	if ev.AgentID != nil {
		return // never mix in sub-agent events
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	switch d := ev.Data.(type) {
	case *copilot.AssistantTurnStartData:
		t.active = true // events before this belong to the history import
	case *copilot.AssistantMessageDeltaData:
		if t.active && t.onDelta != nil {
			t.onDelta(d.DeltaContent)
		}
	case *copilot.AssistantMessageData:
		if t.active {
			t.messages = append(t.messages, d)
		}
	case *copilot.AssistantUsageData:
		if t.active {
			t.usage = d
		}
	case *copilot.SessionErrorData:
		// MaxToolTurns=1 ends in a max_tool_turns error once the calls are proposed:
		// that is the hand-off back to Freehand, not a failure.
		if d.ErrorType == "max_tool_turns" && t.complete() {
			t.finish(nil)
			return
		}
		status := 400
		if d.StatusCode != nil {
			status = int(*d.StatusCode)
		}
		t.finish(&APIError{Status: status, Msg: "Copilot could not complete the request"})
	case *copilot.SessionIdleData:
		t.finish(nil)
	}
	if t.complete() {
		t.finish(nil)
	}
}

func (t *turn) complete() bool {
	if len(t.messages) == 0 || t.usage == nil {
		return false
	}
	last := t.messages[len(t.messages)-1]
	index, count := int64(0), int64(1)
	if last.ChunkIndex != nil {
		index = *last.ChunkIndex
	}
	if last.ChunkCount != nil {
		count = *last.ChunkCount
	}
	return index+1 >= count
}

func (t *turn) result() (*ModelResponse, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.err != nil {
		return nil, t.err
	}
	if len(t.messages) == 0 {
		return nil, &APIError{Status: 502, Msg: "Copilot ended the request without an assistant response"}
	}
	reply, seen := Item{Role: "assistant"}, map[string]bool{}
	for _, m := range t.messages {
		reply.Content += m.Content
		for _, r := range m.ToolRequests {
			if seen[r.ToolCallID] {
				continue
			}
			seen[r.ToolCallID] = true
			args, _ := json.Marshal(r.Arguments)
			if r.Arguments == nil {
				args = []byte("{}")
			}
			reply.ToolCalls = append(reply.ToolCalls, ToolCall{ID: r.ToolCallID, Type: "function",
				Function: FunctionCall{Name: r.Name, Arguments: string(args)}})
		}
	}
	resp := &ModelResponse{Reply: reply}
	if u := t.usage; u != nil {
		resp.Usage = ModelUsage{Input: val(u.InputTokens), Cached: val(u.CacheReadTokens), Output: val(u.OutputTokens)}
		finish := ""
		if u.FinishReason != nil {
			finish = *u.FinishReason
		}
		resp.Truncated = finish == "length" || finish == "max_tokens"
		resp.Refused = finish == "content_filter" || (u.ContentFilterTriggered != nil && *u.ContentFilterTriggered)
	}
	return resp, nil
}

func val(p *int64) int64 {
	if p == nil {
		return 0
	}
	return *p
}
