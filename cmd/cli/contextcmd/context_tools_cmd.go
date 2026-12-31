package contextcmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
	copilot "github.com/microsoft/copilot-sdk/go/v2"
)

type contextToolsFlags struct {
	WorkingDirectory string `cligo:"short=w,description=Working directory to use."`
	GithubToken      string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func ContextToolsCmd() cligo.Runnable {
	contextViewCmd := cligo.MustNewCommand(
		cligo.WithName[contextToolsFlags]("tools"),
		cligo.WithDescription[contextToolsFlags]("View the tools available in the context."),
		cligo.WithFlags(contextToolsFlags{
			WorkingDirectory: ".",
		}),
		cligo.WithRun(func(args []string, flags contextToolsFlags) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			appDirectory := os.Getenv("GOGENT_DIRECTORY")

			agentConfig, err := agent.NewAgentConfig(
				agent.WithAgentHomeDir(appDirectory),
				agent.WithWorkDir(flags.WorkingDirectory),
			)
			if err != nil {
				return err
			}

			a, err := agent.NewAgent(ctx, *agentConfig, agent.AgentWithGitHubToken(flags.GithubToken))
			if err != nil {
				return err
			}

			tools := a.GetTools()

			jsonTools, err := json.MarshalIndent(map[string][]copilot.Tool{"tools": tools}, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(jsonTools))

			return nil
		}),
	)

	return contextViewCmd
}
