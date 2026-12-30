package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dworthen/gogent/internal/util"
)

type AgentConfig struct {
	AgentHomeDir         string `json:"agentHomeDir"`
	WorkDir              string `json:"workDir"`
	SessionName          string `json:"sessionName"`
	BashTimeoutS         int    `json:"bashTimeoutS"`
	ToolOutputMaxChars   int    `json:"toolOutputMaxChars"`
	InstructionsMaxChars int    `json:"instructionsMaxChars"`
	MaxTurns             int    `json:"maxTurns"`
	ContextWindow        int64  `json:"contextWindow"`
	Workflow             string `json:"workflow"`
}

func (a *AgentConfig) SessionsDirPath() string {
	return filepath.Join(a.AgentHomeDir, "sessions")
}

func (a *AgentConfig) SessionDirPath() string {
	return filepath.Join(a.SessionsDirPath(), a.SessionName)
}

func (a *AgentConfig) DefaultLLMConfigPath() string {
	return filepath.Join(a.AgentHomeDir, "llm_config.json")
}

func (a *AgentConfig) LLMConfigPath() string {
	return filepath.Join(a.SessionDirPath(), "llm_config.json")
}

func (a *AgentConfig) TranscriptPath() string {
	return filepath.Join(a.SessionDirPath(), "transcript.json")
}

func (a *AgentConfig) MeterPath() string {
	return filepath.Join(a.SessionDirPath(), "meter.json")
}

func (a *AgentConfig) LogDirPath() string {
	return filepath.Join(a.SessionDirPath(), "log")
}

func (a *AgentConfig) OutputsDirPath() string {
	return filepath.Join(a.LogDirPath(), "outputs")
}

func (a *AgentConfig) ChatHistoryPath() string {
	return filepath.Join(a.LogDirPath(), "chat_history.json")
}

func (a *AgentConfig) RootWorkflowsDirPath() string {
	return filepath.Join(a.AgentHomeDir, "workflows")
}

func (a *AgentConfig) RootSkillsDirPath() string {
	return filepath.Join(a.AgentHomeDir, "skills")
}

func (a *AgentConfig) ToString() (string, error) {
	data, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (c *AgentConfig) Validate() error {
	if c.AgentHomeDir == "" {
		return fmt.Errorf("AgentHomeDir must be set")
	}
	if c.WorkDir == "" {
		return fmt.Errorf("WorkDir must be set")
	}
	if c.Workflow == "" {
		return fmt.Errorf("workflow must be set")
	}
	if c.BashTimeoutS <= 0 || c.BashTimeoutS > 86400 {
		return fmt.Errorf("BashTimeoutS must be greater than 0 and less than or equal to 86400")
	}
	return nil
}

func NewAgentConfig(opts ...func(*AgentConfig)) (*AgentConfig, error) {
	cfg := &AgentConfig{
		AgentHomeDir:         "",
		WorkDir:              "",
		SessionName:          "",
		BashTimeoutS:         120,
		ToolOutputMaxChars:   0,
		InstructionsMaxChars: 0,
		MaxTurns:             0,
		ContextWindow:        0,
		Workflow:             "default",
	}
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.WorkDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, err
		}
		cfg.WorkDir = cwd
	}

	return cfg, cfg.Validate()
}

func WithAgentHomeDir(agentHomeDir string) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		p, _ := util.ResolvePath(agentHomeDir)
		cfg.AgentHomeDir = p
	}
}

func WithBashTimeoutS(timeout int) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.BashTimeoutS = timeout
	}
}

func WithWorkDir(workDir string) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		p, _ := util.ResolvePath(workDir)
		cfg.WorkDir = p
	}
}

func WithSessionName(sessionName string) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.SessionName = sessionName
	}
}

func WithToolOutputMaxChars(maxChars int) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.ToolOutputMaxChars = maxChars
	}
}

func WithInstructionsMaxChars(maxChars int) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.InstructionsMaxChars = maxChars
	}
}

func WithMaxTurns(maxTurns int) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.MaxTurns = maxTurns
	}
}

func WithContextWindow(contextWindow int64) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.ContextWindow = contextWindow
	}
}

func WithWorkflow(workflow string) func(*AgentConfig) {
	return func(cfg *AgentConfig) {
		cfg.Workflow = workflow
	}
}

type LLMConfig struct {
	Model           string `json:"model"`
	ReasoningEffort string `json:"reasoningEffort"`
}

func (c *LLMConfig) Validate() error {
	if c.Model == "" {
		return fmt.Errorf("Model must be set")
	}
	return nil
}
