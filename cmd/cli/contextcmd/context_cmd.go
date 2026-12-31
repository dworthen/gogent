package contextcmd

import "github.com/dworthen/cligo"

func ContextCmd() cligo.Runnable {
	contextCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("context"),
		cligo.WithDescription[struct{}]("Context related commands."),
		cligo.WithSubCommands[struct{}](ContextViewCmd(), ContextToolsCmd()),
	)
	return contextCmd
}
