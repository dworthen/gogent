package workflowscmd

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

type workflowsListFlags struct {
	WorkingDirectory string `cligo:"short=w,description=Working directory to use."`
	GithubToken      string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func WorkflowsListCmd() cligo.Runnable {
	workflowsListCmd := cligo.MustNewCommand(
		cligo.WithName[workflowsListFlags]("list"),
		cligo.WithDescription[workflowsListFlags]("List all workflows."),
		cligo.WithFlags(workflowsListFlags{
			WorkingDirectory: ".",
		}),
		cligo.WithRun(func(args []string, flags workflowsListFlags) error {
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

			workflows, err := a.GetWorkflows()
			if err != nil {
				return err
			}

			jsonWorkflows, err := json.MarshalIndent(map[string][]agent.Workflow{"workflows": workflows}, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(jsonWorkflows))

			return nil
		}),
	)

	return workflowsListCmd
}
