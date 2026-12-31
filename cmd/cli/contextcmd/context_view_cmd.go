package contextcmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

type contextViewFlags struct {
	WorkingDirectory string `cligo:"short=w,description=Working directory to use."`
	GithubToken      string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func ContextViewCmd() cligo.Runnable {
	contextViewCmd := cligo.MustNewCommand(
		cligo.WithName[contextViewFlags]("view"),
		cligo.WithDescription[contextViewFlags]("View the generated context block that is prepended to first message."),
		cligo.WithFlags(contextViewFlags{
			WorkingDirectory: ".",
		}),
		cligo.WithRun(func(args []string, flags contextViewFlags) error {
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

			fmt.Println(a.GetContextBlock())

			return nil
		}),
	)

	return contextViewCmd
}
