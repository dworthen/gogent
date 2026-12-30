package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/dworthen/gogent/internal/util"
)

type ChatEntry struct {
	Timestamp string `json:"timestamp"`
	Type      string `json:"type"`
	Message   string `json:"message"`
}

type ChatHistory struct {
	FilePath string      `json:"-"`
	Limit    int         `json:"-"`
	Entries  []ChatEntry `json:"entries"`
}

func LoadChatHistory(filePath string, limit int) (*ChatHistory, error) {
	data, err := os.ReadFile(filePath)
	if errors.Is(err, os.ErrNotExist) {
		return &ChatHistory{FilePath: filePath, Limit: limit}, nil
	}
	if err != nil {
		return nil, err
	}
	var history ChatHistory
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}
	history.FilePath = filePath
	history.Limit = limit
	return &history, nil
}

func (h *ChatHistory) Save() error {

	if h.Limit > 0 && len(h.Entries) > h.Limit {
		h.Entries = h.Entries[len(h.Entries)-h.Limit:]
	}

	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return err
	}
	return util.WriteAtomic(h.FilePath, data, 0644)
}

func (h *ChatHistory) AddEntry(messageType string, message string) {
	h.Entries = append(h.Entries, ChatEntry{
		Timestamp: time.Now().Format(time.DateTime),
		Type:      messageType,
		Message:   message,
	})
}

func (h *ChatHistory) ToString() string {
	var sb strings.Builder
	for _, entry := range h.Entries {
		switch entry.Type {
		case "assistant", "user", "error", "meter":
			fmt.Fprintf(&sb, "[%s - %s]: %s\n\n", entry.Type, entry.Timestamp, entry.Message)
		case "tool":
			fmt.Fprintf(&sb, "[tool - %s] %s\n\n", entry.Timestamp, entry.Message)
		}
	}
	return sb.String()
}

func (h *ChatHistory) Serialize() (string, error) {
	data, err := json.MarshalIndent(h, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}
