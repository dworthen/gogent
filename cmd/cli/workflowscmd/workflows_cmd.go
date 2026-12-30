package workflowscmd

import "github.com/dworthen/cligo"

func WorkflowsCmd() cligo.Runnable {
	workflowsCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("workflows"),
		cligo.WithDescription[struct{}]("Workflows related commands."),
		cligo.WithSubCommands[struct{}](WorkflowsListCmd()),
	)
	return workflowsCmd
}
