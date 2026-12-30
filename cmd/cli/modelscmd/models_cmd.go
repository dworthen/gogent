package modelscmd

import "github.com/dworthen/cligo"

func ModelsCmd() cligo.Runnable {
	modelsCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("models"),
		cligo.WithDescription[struct{}]("Model related commands."),
		cligo.WithSubCommands[struct{}](ModelsListCmd(), ModelsSetDefaultCmd()),
	)
	return modelsCmd
}
