package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/dworthen/gogent/internal/util"
	copilot "github.com/microsoft/copilot-sdk/go/v2"
)

func bashToolDefinition() copilot.Tool {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "bash"
	}
	name := filepath.Base(shell)
	return copilot.Tool{
		Name: name,
		Description: "Run a " + name + " shell command (" + name + " -lc) in the cwd from <environment>. " +
			"Returns combined stdout+stderr and the exit code; the process group is killed after " +
			"timeout_s seconds (default from <environment>). For a job that should keep running, start it " +
			"detached and log to a file: nohup CMD > LOG 2>&1 &  then read LOG later.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"command":     map[string]any{"type": "string"},
				"timeout_s":   map[string]any{"type": "integer", "description": "seconds before the command is killed"},
				"description": map[string]any{"type": "string", "description": "What this command does, for the person."},
			},
			"required":             []string{"command", "description"},
			"additionalProperties": false,
		},
		OverridesBuiltInTool: true,                   // a built-in "bash" must never win the name
		Defer:                copilot.ToolDeferNever, // always in the request; no tool search
	}
}

type BashArgs struct {
	Command     string `json:"command"`
	TimeoutS    *int   `json:"timeout_s,omitempty"`
	Description string `json:"description"` // for the person watching; never interpreted
}

// runBash runs one model command the way Freehand does: bash -lc in its own
// process group, a timeout the model chose, combined output saved to a file,
// and a middle-truncated copy plus an exit line returned to the model.
func runBash(ctx context.Context, cfg AgentConfig, rawArgs, outFile string) (string, error) {
	var args BashArgs
	if err := json.Unmarshal([]byte(rawArgs), &args); err != nil {
		return fmt.Sprintf("bash: arguments are not valid JSON (%v)", err), nil
	}
	timeout := cfg.BashTimeoutS
	if args.TimeoutS != nil {
		timeout = *args.TimeoutS
	}
	if timeout < 1 || timeout > 86400 {
		return fmt.Sprintf("bash: timeout_s must be between 1 and 86400 seconds, got %d; "+
			"the command was not run", timeout), nil
	}
	f, err := os.Create(outFile)
	if err != nil { // not the model's fault, but report it as a result rather than abort the turn
		return fmt.Sprintf("bash: could not create output file %s (%v); the command was not run", outFile, err), nil
	}
	defer f.Close()

	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "bash"
	}

	cmd := exec.Command(shell, "-lc", args.Command)
	cmd.Dir, cmd.Stdout, cmd.Stderr = cfg.WorkDir, f, f // Stdin nil = /dev/null
	cmd.Env = append(os.Environ(), "GOGENT_SESSION="+cfg.SessionDirPath())
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // a kill reaches the whole tree
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return fmt.Sprintf("bash: could not start (%v)", err), nil
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	killed := false
	select {
	case <-done:
	case <-time.After(time.Duration(timeout) * time.Second):
		killed = true
	case <-ctx.Done(): // the person interrupted: end the turn, show nothing
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		return "", ctx.Err()
	}
	if killed {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
	}

	out, _ := os.ReadFile(outFile)
	// shown := truncateMiddle(string(out), cfg.ToolOutputMaxChars, outFile)
	shown := util.TruncateMiddle(string(out), cfg.ToolOutputMaxChars, func(truncatedChars int) string {
		return fmt.Sprintf("…[%d chars truncated; full output: %s]…", truncatedChars, outFile)
	})
	if shown != "" && shown[len(shown)-1] != '\n' {
		shown += "\n"
	}
	if killed {
		return shown + fmt.Sprintf("[killed after %ds timeout]", timeout), nil
	}
	return shown + fmt.Sprintf("[exit %d, %.1fs]", cmd.ProcessState.ExitCode(), time.Since(start).Seconds()), nil
}
