package agent

import (
	"context"

	copilot "github.com/microsoft/copilot-sdk/go/v2"
)

type ModelRequest struct {
	Model   string
	Prompt  string // replaces Copilot's system prompt entirely
	Tools   []copilot.Tool
	Items   []Item
	Effort  string
	OnDelta func(text string) // live text for a display; may be nil
}

type ModelUsage struct{ Input, Cached, Output int64 }

type ModelResponse struct {
	Reply     Item // the assistant item: text plus proposed tool calls
	Usage     ModelUsage
	Truncated bool // cut off by the output limit: not the model's decision to stop
	Refused   bool
}

type ModelDetails struct {
	ID                        string   `json:"id"`
	Name                      string   `json:"name"`
	DefaultReasoningEffort    string   `json:"defaultReasoningEffort"`
	SupportedReasoningEfforts []string `json:"supportedReasoningEfforts"`
}

type Model interface {
	Infer(ctx context.Context, req ModelRequest) (*ModelResponse, error)
	ListModels(ctx context.Context) ([]ModelDetails, error)
}
