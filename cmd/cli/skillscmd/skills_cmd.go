package skillscmd

import "github.com/dworthen/cligo"

func SkillsCmd() cligo.Runnable {
	skillsCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("skills"),
		cligo.WithDescription[struct{}]("Skills related commands."),
		cligo.WithSubCommands[struct{}](SkillsListCmd()),
	)
	return skillsCmd
}
