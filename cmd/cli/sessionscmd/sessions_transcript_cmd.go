package sessionscmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

type sessionsTranscriptFlags struct {
	GithubToken string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func SessionsTranscriptCmd() cligo.Runnable {
	sessionsTranscriptCmd := cligo.MustNewCommand(
		cligo.WithName[sessionsTranscriptFlags]("transcript"),
		cligo.WithDescription[sessionsTranscriptFlags]("View the transcript of a past session."),
		cligo.WithArgs[sessionsTranscriptFlags]("<session-id>"),
		cligo.WithRun(func(args []string, flags sessionsTranscriptFlags) error {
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

			transcript := a.GetTranscript()
			if transcript == nil {
				return fmt.Errorf("no transcript found for session %s", sessionId)
			}
			serialized, err := transcript.Serialize()
			if err != nil {
				return err
			}
			fmt.Println(serialized)

			return nil
		}),
	)

	return sessionsTranscriptCmd
}
