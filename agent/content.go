package agent

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// ContentPart is one element of a multi-part message, in the Chat Completions
// shape: {"type":"text","text":...} or {"type":"image_url","image_url":{"url":...}}.
type ContentPart struct {
	Type     string    `json:"type"` // "text" | "image_url"
	Text     string    `json:"text,omitempty"`
	ImageURL *ImageURL `json:"image_url,omitempty"`
}

// ImageURL points at an image: a data: URL (data:image/png;base64,...), a
// file:// URL or an absolute file path. Files are read when the request is
// sent, so the transcript stays small.
type ImageURL struct {
	URL    string `json:"url"`
	Detail string `json:"detail,omitempty"`
}

// maxImageBytes bounds a single image so one edit cannot blow up a request.
const maxImageBytes = 20 << 20

// HasImages reports whether the item carries at least one image part.
func (it Item) HasImages() bool {
	for _, p := range it.Parts {
		if p.Type == "image_url" {
			return true
		}
	}
	return false
}

type itemJSON struct {
	Role       string          `json:"role"`
	Content    json.RawMessage `json:"content"`
	ToolCalls  []ToolCall      `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

// MarshalJSON writes content as a plain string unless the item has images,
// so text-only transcripts keep their original shape.
func (it Item) MarshalJSON() ([]byte, error) {
	var content any = it.Content
	if it.HasImages() {
		content = it.Parts
	}
	raw, err := json.Marshal(content)
	if err != nil {
		return nil, err
	}
	return json.Marshal(itemJSON{Role: it.Role, Content: raw, ToolCalls: it.ToolCalls, ToolCallID: it.ToolCallID})
}

// UnmarshalJSON accepts content as a string, null, or an array of parts.
// For arrays, Content holds the text parts joined by newlines.
func (it *Item) UnmarshalJSON(data []byte) error {
	var j itemJSON
	if err := json.Unmarshal(data, &j); err != nil {
		return err
	}
	*it = Item{Role: j.Role, ToolCalls: j.ToolCalls, ToolCallID: j.ToolCallID}
	raw := strings.TrimSpace(string(j.Content))
	switch {
	case raw == "" || raw == "null":
	case strings.HasPrefix(raw, "["):
		var parts []ContentPart
		if err := json.Unmarshal(j.Content, &parts); err != nil {
			return fmt.Errorf("content parts: %w", err)
		}
		var texts []string
		for i, p := range parts {
			switch p.Type {
			case "text":
				texts = append(texts, p.Text)
			case "image_url":
				if p.ImageURL == nil || p.ImageURL.URL == "" {
					return fmt.Errorf("content part %d: image_url part needs {\"image_url\":{\"url\":...}}", i)
				}
				if it.Role != "user" {
					return fmt.Errorf("content part %d: images are only supported on user items, not %q", i, it.Role)
				}
			default:
				return fmt.Errorf("content part %d: unsupported type %q (want \"text\" or \"image_url\")", i, p.Type)
			}
		}
		it.Content = strings.Join(texts, "\n")
		it.Parts = parts
	default:
		if err := json.Unmarshal(j.Content, &it.Content); err != nil {
			return fmt.Errorf("content: %w", err)
		}
	}
	return nil
}

// loadImage resolves an image_url to base64 data, a MIME type and a display name.
func loadImage(u string) (data, mimeType, name string, err error) {
	if rest, ok := strings.CutPrefix(u, "data:"); ok {
		meta, payload, found := strings.Cut(rest, ",")
		if !found || !strings.HasSuffix(meta, ";base64") {
			return "", "", "", errors.New("data URL must look like data:image/png;base64,...")
		}
		mimeType = strings.TrimSuffix(meta, ";base64")
		raw, err := base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return "", "", "", fmt.Errorf("data URL: %w", err)
		}
		if err := checkImage(raw, mimeType); err != nil {
			return "", "", "", err
		}
		return payload, mimeType, "image", nil
	}

	path := u
	if strings.HasPrefix(u, "file://") {
		parsed, err := url.Parse(u)
		if err != nil {
			return "", "", "", err
		}
		path = parsed.Path
	} else if strings.Contains(u, "://") {
		return "", "", "", fmt.Errorf("unsupported image URL %q: use a data: URL, a file:// URL or an absolute path", u)
	}
	if !filepath.IsAbs(path) {
		return "", "", "", fmt.Errorf("image path %q must be absolute", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", "", "", err
	}
	if info.Size() > maxImageBytes {
		return "", "", "", fmt.Errorf("image %s is %d bytes; the limit is %d", path, info.Size(), maxImageBytes)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", "", "", err
	}
	mimeType = mime.TypeByExtension(strings.ToLower(filepath.Ext(path)))
	if !strings.HasPrefix(mimeType, "image/") {
		mimeType = http.DetectContentType(raw)
	}
	if err := checkImage(raw, mimeType); err != nil {
		return "", "", "", fmt.Errorf("%s: %w", path, err)
	}
	return base64.StdEncoding.EncodeToString(raw), mimeType, filepath.Base(path), nil
}

func checkImage(raw []byte, mimeType string) error {
	if len(raw) == 0 {
		return errors.New("image is empty")
	}
	if len(raw) > maxImageBytes {
		return fmt.Errorf("image is %d bytes; the limit is %d", len(raw), maxImageBytes)
	}
	if !strings.HasPrefix(mimeType, "image/") {
		return fmt.Errorf("not an image (MIME type %q)", mimeType)
	}
	return nil
}

// checkImages verifies every image in items can be loaded, so a bad edit is
// reported to the model instead of failing the request.
func checkImages(items []Item) error {
	for i, it := range items {
		for _, p := range it.Parts {
			if p.Type != "image_url" {
				continue
			}
			if _, _, _, err := loadImage(p.ImageURL.URL); err != nil {
				return fmt.Errorf("item %d: %w", i, err)
			}
		}
	}
	return nil
}
