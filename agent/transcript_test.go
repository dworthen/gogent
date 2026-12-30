package agent

import (
	"os"
	"path/filepath"
	"testing"
)

// Reproduces the duplication: resume a session, start a turn, then a command
// rewrites transcript.json mid-turn before the turn's first Save.
func TestAdoptEditsAfterStartupDoesNotDuplicate(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".state"), 0o700); err != nil {
		t.Fatal(err)
	}
	old := []Item{{Role: "user", Content: "a"}, {Role: "assistant", Content: "b"}}
	if _, err := writeAtomic(filepath.Join(dir, "transcript.json"), old); err != nil {
		t.Fatal(err)
	}

	tr := &Transcript{Dir: dir} // as NewAgent does
	if _, err := tr.AdoptEdits(); err != nil {
		t.Fatal(err)
	}
	// This turn: user message + reply with a tool call + its result (unsaved).
	turn := []Item{
		{Role: "user", Content: "q"},
		{Role: "assistant", ToolCalls: []ToolCall{{ID: "1", Type: "function"}}},
		{Role: "tool", ToolCallID: "1", Content: "ok"},
	}
	tr.Items = append(tr.Items, turn...)

	// The command trims the transcript file: keeps only the first item.
	edited := []Item{old[0]}
	if _, err := writeAtomic(filepath.Join(dir, "transcript.json"), edited); err != nil {
		t.Fatal(err)
	}
	note, err := tr.AdoptEdits()
	if err != nil {
		t.Fatal(err)
	}
	if want := len(edited) + len(turn); len(tr.Items) != want {
		t.Fatalf("got %d items, want %d (note %q): %+v", len(tr.Items), want, note, tr.Items)
	}
	// Count of items in memory before -> after: 2 old + 3 this turn = 5, then 1 edited + 3 = 4.
	if want := "[harness] loaded your edited transcript.json (5 -> 4 items)."; note != want {
		t.Fatalf("note = %q, want %q", note, want)
	}
	if tr.Items[0].Content != "a" || tr.Items[1].Content != "q" {
		t.Fatalf("wrong order: %+v", tr.Items)
	}
}
