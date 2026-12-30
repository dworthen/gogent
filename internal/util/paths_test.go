package util

import (
	"os"
	"strings"
	"testing"
)

func TestResolvePath(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get current working directory: %v", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Failed to get home directory: %v", err)
	}
	cwd = strings.ReplaceAll(cwd, "\\", "/")
	home = strings.ReplaceAll(home, "\\", "/")

	cases := []struct {
		input    []string
		expected string
	}{
		{[]string{""}, cwd},
		{[]string{"."}, cwd},
		{[]string{"~/"}, home},
		{[]string{"~/test"}, home + "/test"},
		{[]string{"./test"}, cwd + "/test"},
		{[]string{"test"}, cwd + "/test"},
		{[]string{"test", "a", "b"}, cwd + "/test/a/b"},
		{[]string{".\\test"}, cwd + "/test"},
		{[]string{"a", "b", "~/c", "d"}, home + "/c/d"},
		{[]string{"a", "b", "~\\c", "d"}, home + "/c/d"},
	}

	for _, c := range cases {
		resolved, err := ResolvePath(c.input...)
		if err != nil {
			t.Fatalf("ResolvePath failed: %v", err)
		}
		if resolved != c.expected {
			t.Fatalf("ResolvePath returned %s, want %s", resolved, c.expected)
		}
	}
}
