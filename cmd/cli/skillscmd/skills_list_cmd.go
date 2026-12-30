package skillscmd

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

type skillsListFlags struct {
	WorkingDirectory string `cligo:"short=w,description=Working directory to use."`
	GithubToken      string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
}

func SkillsListCmd() cligo.Runnable {
	skillsListCmd := cligo.MustNewCommand(
		cligo.WithName[skillsListFlags]("list"),
		cligo.WithDescription[skillsListFlags]("List all skills."),
		cligo.WithFlags(skillsListFlags{
			WorkingDirectory: ".",
		}),
		cligo.WithRun(func(args []string, flags skillsListFlags) error {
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

			skills := a.GetSkills()

			jsonSkills, err := json.MarshalIndent(map[string][]agent.Skill{"skills": skills}, "", "  ")
			if err != nil {
				return err
			}
			fmt.Println(string(jsonSkills))

			return nil
		}),
	)

	return skillsListCmd
}
