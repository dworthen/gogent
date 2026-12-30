package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dworthen/gogent/internal/util"
)

// Item is one entry of transcript.json. It keeps the Chat Completions shape
// that Freehand's Copilot provider already uses, so sessions stay portable.
type Item struct {
	Role    string `json:"role"`    // "user" | "assistant" | "tool"
	Content string `json:"content"` // text; for multi-part content, the text parts joined
	// Parts is set only when content is an array of parts, which is how images
	// enter the conversation (user items only). See content.go.
	Parts      []ContentPart `json:"-"`
	ToolCalls  []ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID string        `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"` // always "function"
	Function FunctionCall `json:"function"`
}

type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"` // a JSON object, kept as text
}

// Transcript is the model's memory: a plain file it can rewrite with bash.
type Transcript struct {
	Dir      string
	Items    []Item
	Edited   bool   // an adopted edit the API has not accepted yet
	sha      string // hash of the bytes this process last wrote
	savedLen int    // len(Items) at the last save; later items belong to this turn
}

type transcriptFile struct {
	Items []Item `json:"items"`
}

func (tc *ToolCall) GetBashArgs() (*BashArgs, error) {
	var args BashArgs
	err := json.Unmarshal([]byte(tc.Function.Arguments), &args)
	if err != nil {
		return nil, err
	}
	return &args, nil
}

func (t *Transcript) path() string { return filepath.Join(t.Dir, "transcript.json") }
func (t *Transcript) goodPath() string {
	return filepath.Join(t.Dir, ".state", "transcript.last_good.json")
}

func (t *Transcript) Serialize() (string, error) {
	data, err := json.MarshalIndent(transcriptFile{Items: t.Items}, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func writeAtomic(path string, items []Item) ([]byte, error) {
	data, err := json.MarshalIndent(transcriptFile{Items: items}, "", "  ")
	if err != nil {
		return nil, err
	}
	return data, util.WriteAtomic(path, data, 0o600)
}

// Save writes exactly what the next request will send.
func (t *Transcript) Save() error {
	data, err := writeAtomic(t.path(), t.Items)
	if err != nil {
		return err
	}
	t.sha, t.savedLen = util.ShaHash(data), len(t.Items)
	return nil
}

// MarkGood keeps the transcript the API just accepted, for RestoreGood.
func (t *Transcript) MarkGood(sent []Item) error {
	t.Edited = false
	_, err := writeAtomic(t.goodPath(), sent)
	return err
}

// AdoptEdits loads transcript.json if its bytes differ from what this process
// wrote. The edited items win; items added since the last save (this turn's
// reply and tool results, when a command edited the file mid-turn) follow them.
func (t *Transcript) AdoptEdits() (note string, err error) {
	raw, err := os.ReadFile(t.path())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	if util.ShaHash(raw) == t.sha {
		return "", nil
	}
	t.sha = util.ShaHash(raw) // never retry the same broken bytes
	var file transcriptFile
	if err := json.Unmarshal(raw, &file); err != nil || file.Items == nil {
		if err == nil {
			err = errors.New(`expected {"items": [...]}`)
		}
		return fmt.Sprintf("[harness] transcript.json was edited but could not be loaded (%v); "+
			"the previous transcript is used.", err), nil
	}
	if err := checkImages(file.Items); err != nil {
		return fmt.Sprintf("[harness] transcript.json was edited but an image could not be loaded (%v); "+
			"the previous transcript is used.", err), nil
	}
	var tail []Item
	if t.savedLen <= len(t.Items) {
		tail = append(tail, t.Items[t.savedLen:]...)
	}
	before := len(t.Items)
	t.Items = append(file.Items, tail...)
	// The file now holds exactly file.Items, so only the tail is unsaved.
	// Without this, savedLen stayed 0 after loading at startup, and the next
	// mid-turn edit re-appended the whole old transcript as the "tail".
	t.savedLen = len(file.Items)
	t.Edited = true
	return fmt.Sprintf("[harness] loaded your edited transcript.json (%d -> %d items).", before, len(t.Items)), nil
}

// RestoreGood is recovery, not strategy: an edit the API rejected never stalls the session.
func (t *Transcript) RestoreGood() error {
	raw, err := os.ReadFile(t.goodPath())
	if err != nil {
		return err
	}
	var file transcriptFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return err
	}
	t.Items, t.Edited = file.Items, false
	return t.Save()
}
