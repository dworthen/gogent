package agent

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func resolve(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		dir = real
	}
	return dir
}

func readHead(path string, n int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, n))
	return strings.ToValidUTF8(string(b), "\uFFFD"), err
}

// gitRoot is the repo a folder is in or ""
func gitRoot(dir string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "rev-parse", "--show-toplevel")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func getEnvironmentBlock(cwd string, bashTimeoutS int) string {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "bash"
	}
	shellName := filepath.Base(shell)
	lines := []string{"cwd: " + cwd, fmt.Sprintf("os: %s (%s)", runtime.GOOS, runtime.GOARCH),
		"shell: " + shellName + " (commands run in " + shellName + " -lc)",
		fmt.Sprintf("default timeout_s: %d (seconds before a command is killed)", bashTimeoutS),
		"date: " + time.Now().Format("2006-01-02")}
	if root := gitRoot(cwd); root != "" {
		lines = append(lines, "git repository: "+root)
	}
	return "<environment>\n" + strings.Join(lines, "\n") + "\n</environment>"
}

// ContextBlock is prepended to the first message of a session, once. Sections that are empty are left out, so a
// session without skills starts as it would have anyway. It is part of the transcript, not the system prompt, so
// the model can see it, and edit it away, like everything else it was sent.
func joinContextBlocks(sections ...string) string {
	var parts []string
	for _, s := range sections {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "<context>\n" + strings.Join(parts, "\n") + "\n</context>\n\n"
}
