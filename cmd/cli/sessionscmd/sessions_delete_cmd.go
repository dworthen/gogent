package sessionscmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

type sessionsDeleteFlags struct {
	GithubToken string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func SessionsDeleteCmd() cligo.Runnable {
	sessionsDeleteCmd := cligo.MustNewCommand(
		cligo.WithName[sessionsDeleteFlags]("delete"),
		cligo.WithDescription[sessionsDeleteFlags]("Delete a past session."),
		cligo.WithArgs[sessionsDeleteFlags]("<session-id>"),
		cligo.WithRun(func(args []string, flags sessionsDeleteFlags) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			appDirectory := os.Getenv("GOGENT_DIRECTORY")

			sessionId := args[0]

			agentConfig, err := agent.NewAgentConfig(
				agent.WithAgentHomeDir(appDirectory),
				agent.WithSessionName(sessionId),
			)
			if err != nil {
				return err
			}

			a, err := agent.NewAgent(ctx, *agentConfig, agent.AgentWithGitHubToken(flags.GithubToken))
			if err != nil {
				return err
			}

			err = a.DeleteSession()
			if err != nil {
				return err
			}

			return nil
		}),
	)

	return sessionsDeleteCmd
}
