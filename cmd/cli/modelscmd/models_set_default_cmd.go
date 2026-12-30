package modelscmd

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

type modelsSetDefaultFlags struct {
	Model       string `cligo:"short=m,required,description=Model ID to set as default"`
	Effort      string `cligo:"short=e,required,description=Reasoning effort level for the model"`
	GithubToken string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func ModelsSetDefaultCmd() cligo.Runnable {
	modelsSetDefaultCmd := cligo.MustNewCommand(
		cligo.WithName[modelsSetDefaultFlags]("set-default"),
		cligo.WithDescription[modelsSetDefaultFlags]("Set the default model."),
		cligo.WithRun(func(args []string, flags modelsSetDefaultFlags) error {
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

			return a.SetDefaultLLMConfig(&agent.LLMConfig{
				Model:           flags.Model,
				ReasoningEffort: flags.Effort,
			})
		}),
	)

	return modelsSetDefaultCmd
}
