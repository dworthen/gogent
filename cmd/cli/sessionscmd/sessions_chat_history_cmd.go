package sessionscmd

import (
	"fmt"
	"os"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
)

func SessionsChatHistoryCmd() cligo.Runnable {
	sessionsChatHistoryCmd := cligo.MustNewCommand(
		cligo.WithName[struct{}]("chat-history"),
		cligo.WithDescription[struct{}]("View the chat history of a past session."),
		cligo.WithArgs[struct{}]("<session-id>"),
		cligo.WithRun(func(args []string, flags struct{}) error {

			appDirectory := os.Getenv("GOGENT_DIRECTORY")

			sessionId := args[0]

			agentConfig, err := agent.NewAgentConfig(
				agent.WithAgentHomeDir(appDirectory),
				agent.WithSessionName(sessionId),
			)
			if err != nil {
				return err
			}

			chatHistory, err := agent.LoadChatHistory(agentConfig.ChatHistoryPath(), 20000)
			if err != nil {
				return err
			}
			serialized, err := chatHistory.Serialize()
			if err != nil {
				return err
			}
			fmt.Println(serialized)

			return nil
		}),
	)

	return sessionsChatHistoryCmd
}
