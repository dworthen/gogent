package modelscmd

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

type modelsListFlags struct {
	GithubToken string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func ModelsListCmd() cligo.Runnable {
	modelsListCmd := cligo.MustNewCommand(
		cligo.WithName[modelsListFlags]("list"),
		cligo.WithDescription[modelsListFlags]("List available models."),
		cligo.WithRun(func(args []string, flags modelsListFlags) error {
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
			// Here you would list the available models using llm

			models, err := a.ListModels()
			if err != nil {
				return err
			}
			jsonModels, err := json.MarshalIndent(models, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(jsonModels))

			return nil
		}),
	)

	return modelsListCmd
}
