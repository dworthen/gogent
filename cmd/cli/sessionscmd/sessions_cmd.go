package sessionscmd

import "github.com/dworthen/cligo"

func SessionsCmd() cligo.Runnable {
	sessionsCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("sessions"),
		cligo.WithDescription[struct{}]("Session related commands."),
		cligo.WithSubCommands[struct{}](SessionsListCmd(), SessionsChatHistoryCmd(), SessionsTranscriptCmd(), SessionsDeleteCmd()),
	)
	return sessionsCmd
}
