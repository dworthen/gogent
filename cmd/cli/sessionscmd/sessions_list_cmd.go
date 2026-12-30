package sessionscmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

type sessionsListFlags struct {
	GithubToken string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func SessionsListCmd() cligo.Runnable {
	sessionsListCmd := cligo.MustNewCommand(
		cligo.WithName[sessionsListFlags]("list"),
		cligo.WithDescription[sessionsListFlags]("List past sessions."),
		cligo.WithRun(func(args []string, flags sessionsListFlags) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			appDirectory := os.Getenv("GOGENT_DIRECTORY")

			agentConfig, err := agent.NewAgentConfig(
				agent.WithAgentHomeDir(appDirectory),
			)
			if err != nil {
				return err
			}

			a, err := agent.NewAgent(ctx, *agentConfig, agent.AgentWithGitHubToken(flags.GithubToken))
			if err != nil {
				return err
			}

			sessions, err := a.ListSessions()
			if err != nil {
				return err
			}
			jsonSessions, err := json.MarshalIndent(map[string][]string{"sessions": sessions}, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(jsonSessions))

			return nil
		}),
	)

	return sessionsListCmd
}
