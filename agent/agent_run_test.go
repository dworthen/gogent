package agent

import (
	"context"
	"testing"
	"time"
)

type fakeLLM struct{}

func (fakeLLM) Infer(ctx context.Context, req ModelRequest) (*ModelResponse, error) {
	return &ModelResponse{Reply: Item{Role: "assistant", Content: "done"}}, nil
}
func (fakeLLM) ListModels(ctx context.Context) ([]ModelDetails, error) { return nil, nil }

// Regression: closing the inbox after queueing a task must let Run finish the task
// and return, not spin forever on the closed channel.
func TestTaskModeTerminates(t *testing.T) {
	home := t.TempDir()
	cfg, err := NewAgentConfig(WithAgentHomeDir(home), WithWorkDir(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	a, err := NewAgent(context.Background(), *cfg, AgentWithLLM(fakeLLM{}))
	if err != nil {
		t.Fatal(err)
	}
	a.llmConfig = &LLMConfig{Model: "fake"}
	var got []Reply
	a.OnReply = func(r Reply) { got = append(got, r) }
	done := make(chan struct{})
	go func() { defer close(done); a.Run() }()
	a.QueueMessage("List the files here.")
	a.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatalf("Run did not return; transcript items=%d", len(a.transcript.Items))
	}
	t.Logf("replies: %+v", got)
	if len(got) == 0 || got[0].Type != "assistant" || got[0].Message != "done" {
		t.Fatalf("unexpected replies: %+v", got)
	}
}
