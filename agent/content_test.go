package agent

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/microsoft/copilot-sdk/go/v2/rpc"
)

// A 1x1 PNG.
var pngBytes, _ = base64.StdEncoding.DecodeString(
	"iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==")

func writePNG(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(path, pngBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestItemJSONStringContentRoundTrip(t *testing.T) {
	in := `{"role":"tool","content":"ok","tool_call_id":"1"}`
	var it Item
	if err := json.Unmarshal([]byte(in), &it); err != nil {
		t.Fatal(err)
	}
	if it.Content != "ok" || it.Parts != nil || it.ToolCallID != "1" {
		t.Fatalf("got %+v", it)
	}
	out, err := json.Marshal(it)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Fatalf("round trip changed shape:\n got %s\nwant %s", out, in)
	}
	// Assistant items with only tool calls have empty content; keep it a string.
	out, _ = json.Marshal(Item{Role: "assistant", ToolCalls: []ToolCall{{ID: "x", Type: "function"}}})
	if !strings.Contains(string(out), `"content":""`) {
		t.Fatalf("empty content should stay a string: %s", out)
	}
}

func TestItemJSONNullContent(t *testing.T) {
	var it Item
	if err := json.Unmarshal([]byte(`{"role":"assistant","content":null}`), &it); err != nil {
		t.Fatal(err)
	}
	if it.Content != "" {
		t.Fatalf("got %+v", it)
	}
}

func TestItemJSONPartsRoundTrip(t *testing.T) {
	in := `{"role":"user","content":[{"type":"text","text":"look"},` +
		`{"type":"image_url","image_url":{"url":"file:///tmp/a.png"}},{"type":"text","text":"twice"}]}`
	var it Item
	if err := json.Unmarshal([]byte(in), &it); err != nil {
		t.Fatal(err)
	}
	if it.Content != "look\ntwice" || len(it.Parts) != 3 || !it.HasImages() {
		t.Fatalf("got %+v", it)
	}
	out, err := json.Marshal(it)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != in {
		t.Fatalf("round trip changed shape:\n got %s\nwant %s", out, in)
	}
}

func TestItemJSONTextOnlyPartsBecomeString(t *testing.T) {
	var it Item
	if err := json.Unmarshal([]byte(`{"role":"assistant","content":[{"type":"text","text":"hi"}]}`), &it); err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(it)
	if !strings.Contains(string(out), `"content":"hi"`) {
		t.Fatalf("text-only parts should be written as a string: %s", out)
	}
}

func TestItemJSONRejectsBadParts(t *testing.T) {
	for name, in := range map[string]string{
		"image on tool":   `{"role":"tool","tool_call_id":"1","content":[{"type":"image_url","image_url":{"url":"/a.png"}}]}`,
		"missing url":     `{"role":"user","content":[{"type":"image_url"}]}`,
		"unknown type":    `{"role":"user","content":[{"type":"audio"}]}`,
		"content is a no": `{"role":"user","content":5}`,
	} {
		var it Item
		if err := json.Unmarshal([]byte(in), &it); err == nil {
			t.Errorf("%s: expected an error, got %+v", name, it)
		}
	}
}

func TestLoadImage(t *testing.T) {
	path := writePNG(t)
	want := base64.StdEncoding.EncodeToString(pngBytes)
	for _, u := range []string{path, "file://" + path, "data:image/png;base64," + want} {
		data, mimeType, _, err := loadImage(u)
		if err != nil {
			t.Fatalf("%s: %v", u, err)
		}
		if data != want || mimeType != "image/png" {
			t.Fatalf("%s: got mime %q, data match %v", u, mimeType, data == want)
		}
	}
	txt := filepath.Join(t.TempDir(), "notes.txt")
	_ = os.WriteFile(txt, []byte("hello"), 0o600)
	for _, u := range []string{"relative.png", "https://example.com/a.png", txt,
		"data:text/plain;base64,aGk=", "data:image/png,raw", filepath.Join(t.TempDir(), "missing.png")} {
		if _, _, _, err := loadImage(u); err == nil {
			t.Errorf("%s: expected an error", u)
		}
	}
}

func TestToHistoryAttachesImages(t *testing.T) {
	path := writePNG(t)
	items := []Item{{Role: "user", Content: "see", Parts: []ContentPart{
		{Type: "text", Text: "see"},
		{Type: "image_url", ImageURL: &ImageURL{URL: "file://" + path}},
	}}}
	events, err := toHistory(items)
	if err != nil {
		t.Fatal(err)
	}
	msg := events[0].(rpc.HistoryImportConversationEventUserMessage).Data
	if msg.Content != "see" || len(msg.Attachments) != 1 {
		t.Fatalf("got %+v", msg)
	}
	a := msg.Attachments[0]
	if a.Type != rpc.HistoryImportAttachmentTypeBlob || a.MIMEType != "image/png" || a.DisplayName != "shot.png" ||
		a.Data != base64.StdEncoding.EncodeToString(pngBytes) {
		t.Fatalf("bad attachment %+v", a)
	}

	items[0].Parts[1].ImageURL.URL = "/does/not/exist.png"
	if _, err := toHistory(items); err == nil {
		t.Fatal("expected an error for a missing image")
	}
}

func TestAdoptEditsWithImage(t *testing.T) {
	dir := t.TempDir()
	tr := &Transcript{Dir: dir}
	path := writePNG(t)
	edit := `{"items":[{"role":"user","content":[{"type":"text","text":"hi"},` +
		`{"type":"image_url","image_url":{"url":"` + path + `"}}]}]}`
	if err := os.WriteFile(filepath.Join(dir, "transcript.json"), []byte(edit), 0o600); err != nil {
		t.Fatal(err)
	}
	note, err := tr.AdoptEdits()
	if err != nil || !strings.Contains(note, "loaded your edited") {
		t.Fatalf("note %q, err %v", note, err)
	}
	if len(tr.Items) != 1 || !tr.Items[0].HasImages() {
		t.Fatalf("got %+v", tr.Items)
	}

	// An unreadable image is reported and the previous transcript is kept.
	bad := strings.Replace(edit, path, "/does/not/exist.png", 1)
	if err := os.WriteFile(filepath.Join(dir, "transcript.json"), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	note, err = tr.AdoptEdits()
	if err != nil || !strings.Contains(note, "image could not be loaded") {
		t.Fatalf("note %q, err %v", note, err)
	}
	if len(tr.Items) != 1 || tr.Items[0].Parts[1].ImageURL.URL != path {
		t.Fatalf("previous transcript not kept: %+v", tr.Items)
	}
}
