package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"

	"github.com/dworthen/cligo"
	"github.com/dworthen/gogent/agent"
	"github.com/dworthen/gogent/cmd/cli/contextcmd"
	"github.com/dworthen/gogent/cmd/cli/modelscmd"
	"github.com/dworthen/gogent/cmd/cli/sessionscmd"
	"github.com/dworthen/gogent/cmd/cli/skillscmd"
	"github.com/dworthen/gogent/cmd/cli/upgradecmd"
	"github.com/dworthen/gogent/cmd/cli/workflowscmd"
	"github.com/dworthen/gogent/internal/util"
	"golang.org/x/term"
)

type mainFlags struct {
	Session              string `cligo:"short=s,description=Session ID to use or resume."`
	WorkingDirectory     string `cligo:"short=w,description=Working directory to use."`
	Model                string `cligo:"short=m,description=Model ID to use."`
	Effort               string `cligo:"short=e,description=Reasoning effort for the model to use."`
	Workflow             string `cligo:"short=f,description=Workflow to use. This defines the system prompt that is used."`
	Delete               bool   `cligo:"short=d,description=Delete the session."`
	ContextWindow        int64  `cligo:"description=Context window size for the model."`
	InstructionsMaxChars int    `cligo:"description=Maximum number of characters for instructions."`
	BashTimeoutSeconds   int    `cligo:"short=t,description=Default timeout for bash commands in seconds."`
	MaxTurns             int    `cligo:"description=Maximum number of turns the agent can take in an autonomous loop."`
	ToolOutputMaxChars   int    `cligo:"description=Maximum number of characters to send to LLM for tool output."`
	GithubToken          string `cligo:"short=g,description=GitHub token to use.,env=GOGENT_GITHUB_TOKEN"`
	Verbose              bool   `cligo:"description=Enable verbose output."`
}

func main() {
	appDirectory := os.Getenv("GOGENT_DIRECTORY")
	if strings.TrimSpace(appDirectory) == "" {
		appDirectory = "~/.gogent"
	}
	appDirectory, err := util.ResolvePath(appDirectory)
	if err != nil {
		fmt.Println("Error resolving app directory:", err)
		os.Exit(1)
	}
	err = os.Setenv("GOGENT_DIRECTORY", appDirectory)
	if err != nil {
		fmt.Println("Error setting GOGENT_DIRECTORY:", err)
		os.Exit(1)
	}
	appDotEnvFilePath, err := util.ResolvePath(appDirectory, ".env")
	if err != nil {
		fmt.Println("Error resolving app .env file:", err)
		os.Exit(1)
	}

	rootCmd := cligo.MustNewCommand(
		cligo.WithName[mainFlags]("gogent"),
		cligo.WithDescription[mainFlags]("A simple agent harness."),
		cligo.WithSubCommands[mainFlags](modelscmd.ModelsCmd(), sessionscmd.SessionsCmd(), skillscmd.SkillsCmd(), workflowscmd.WorkflowsCmd(), contextcmd.ContextCmd(), upgradecmd.UpgradeCmd()),
		cligo.WithArgs[mainFlags]("[task]"),
		cligo.WithFlags(mainFlags{
			Session:              util.GenerateRandomHex(8),
			WorkingDirectory:     ".",
			Workflow:             "default",
			Delete:               false,
			ToolOutputMaxChars:   0,
			BashTimeoutSeconds:   120,
			InstructionsMaxChars: 0,
			MaxTurns:             0,
			ContextWindow:        200000,
			Verbose:              false,
		}),
		cligo.WithRun(func(args []string, flags mainFlags) error {
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			var task string
			if len(args) > 0 {
				task = args[0]
			}

			agentConfig, err := agent.NewAgentConfig(
				agent.WithAgentHomeDir(appDirectory),
				agent.WithWorkDir(flags.WorkingDirectory),
				agent.WithSessionName(flags.Session),
				agent.WithWorkflow(flags.Workflow),
				agent.WithToolOutputMaxChars(flags.ToolOutputMaxChars),
				agent.WithBashTimeoutS(flags.BashTimeoutSeconds),
				agent.WithInstructionsMaxChars(flags.InstructionsMaxChars),
				agent.WithMaxTurns(flags.MaxTurns),
				agent.WithContextWindow(flags.ContextWindow),
			)
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating agent config:", err)
				os.Exit(1)
			}

			a, err := agent.NewAgent(ctx, *agentConfig, agent.AgentWithGitHubToken(flags.GithubToken))
			if err != nil {
				fmt.Fprintln(os.Stderr, "Error creating agent:", err)
				os.Exit(1)
			}

			if flags.Model != "" {
				err = a.SetLLMConfig(&agent.LLMConfig{
					Model:           flags.Model,
					ReasoningEffort: flags.Effort,
				})
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error setting LLM config:", err)
					os.Exit(1)
				}
			} else if a.GetLLMConfig() == nil {
				if defaultLLMConfig := a.GetDefaultLLMConfig(); defaultLLMConfig != nil {
					err = a.SetLLMConfig(defaultLLMConfig)
					if err != nil {
						fmt.Fprintln(os.Stderr, "Error setting default LLM config:", err)
						os.Exit(1)
					}
				}
			}

			if a.GetLLMConfig() == nil {
				fmt.Fprintln(os.Stderr, "No LLM config set and no default available. Please specify a model using the -m flag or by running the models set-default command.")
				os.Exit(1)
			}

			var chatHistory *agent.ChatHistory
			if !flags.Delete {
				chatHistory, err = agent.LoadChatHistory(agentConfig.ChatHistoryPath(), 20000)
				if err != nil {
					fmt.Fprintln(os.Stderr, "Error loading chat history:", err)
					os.Exit(1)
				}
				defer func() {
					err := chatHistory.Save()
					if err != nil {
						fmt.Fprintln(os.Stderr, "Failed to save chat history:", err)
					}
				}()
			}

			if task == "" {
				if chatHistory != nil {
					fmt.Println(chatHistory.ToString())
				}

				a.OnDelta = func(delta string) {
					fmt.Print(delta)
				}
				if flags.Verbose {
					a.OnToolStart = func(call agent.ToolCall) {
						bashArgs, err := call.GetBashArgs()
						if err != nil {
							fmt.Fprintln(os.Stderr, "Failed to get bash args:", err)
						}
						entry := fmt.Sprintf("[Tool Started]: %s\n", bashArgs.Command)
						fmt.Print(entry)
					}
					a.OnToolEnd = func(call agent.ToolCall, fullPath string, result string) {
						bashArgs, err := call.GetBashArgs()
						if err != nil {
							fmt.Fprintln(os.Stderr, "Failed to get bash args:", err)
						}
						fmtResult := util.TruncateMiddleLines(result, 8, func(truncatedChars int) string {
							return fmt.Sprintf("…[%d lines truncated; full output: %s]…", truncatedChars, fullPath)
						})

						if chatHistory != nil {
							chatHistory.AddEntry("tool", fmt.Sprintf("%s\n%s\n[Tool ended]", bashArgs.Command, fmtResult))
						}
						fmt.Printf("%s\n[Tool ended]\n\n", fmtResult)
					}
				}
			}

			a.OnReply = func(reply agent.Reply) {
				switch reply.Type {
				case "assistant", "meter":
					if chatHistory != nil {
						chatHistory.AddEntry(reply.Type, reply.Message)
					}
					if reply.Type == "meter" && task == "" {
						fmt.Printf("\n\n%s\n\n", reply.Message)
						fmt.Print("> ")
					}
					if reply.Type == "assistant" && task != "" {
						fmt.Println(reply.Message)
					}
				case "error":
					if ctx.Err() == nil && chatHistory != nil {
						chatHistory.AddEntry("error", reply.Err.Error())
					}
					fmt.Printf("\n\n[error]%s\n\n", reply.Err.Error())
					if task == "" {
						fmt.Print("> ")
					}
				}
			}

			var wg sync.WaitGroup

			wg.Add(1)
			go func() {
				defer wg.Done()
				a.Run()
				if flags.Delete {
					err := a.DeleteSession()
					if err != nil {
						fmt.Fprintln(os.Stderr, "Failed to delete session:", err)
					}
				}
			}()

			go func() {
				defer a.Close()
				skills := a.GetSkills()

				if task != "" {
					if chatHistory != nil {
						chatHistory.AddEntry("user", task)
					}
					a.QueueMessage(task)
					return
				}

				in := bufio.NewReader(os.Stdin)
				for {
					input, err := util.Prompt(in, "> ")
					if err != nil {
						if ctx.Err() == nil && !errors.Is(err, io.EOF) {
							fmt.Fprintln(os.Stderr, "Failed to read input:", err)
						}
						break
					}
					trimmedInput := strings.TrimSpace(input)
					if trimmedInput == "" {
						break
					}

					if strings.HasPrefix(trimmedInput, "/skills") {
						_, skillName, found := strings.Cut(trimmedInput, " ")
						if found {
							located := false
							for _, skill := range skills {
								if skill.Name == skillName {
									fmt.Println(skill.Description)
									located = true
									break
								}
							}
							if !located {
								fmt.Println("Skill not found:", skillName)
							}
						} else {
							width, _, err := term.GetSize(int(os.Stdout.Fd()))
							if err != nil {
								width = 80 // stdout isn't a terminal (e.g. piped or redirected)
							}
							for _, skill := range skills {
								fmt.Println(skill.Name)
								desc := util.Clip(skill.Description, width-20) + "..."
								fmt.Printf("\t%s\n", desc)
							}
						}
					} else {
						a.QueueMessage(input)
						if chatHistory != nil {
							chatHistory.AddEntry("user", input)
						}
						fmt.Println("...thinking")
					}

				}
			}()
			wg.Wait()
			if task != "" && !flags.Delete {
				fmt.Println("[harness] session id:", flags.Session)
			}

			return nil
		}),
	)

	cligo.MustRunCommand(rootCmd, cligo.WithVersion(upgradecmd.Version), cligo.WithEnvFiles(".env", appDotEnvFilePath))
}
