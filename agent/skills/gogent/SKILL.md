---
name: gogent
description: Use the `gogent` CLI to launch new agents or subagents, delegate a self-contained task to another agent, run several agents in parallel, resume or inspect gogent sessions, and manage gogent models, workflows, skills, context and upgrades. Use whenever a task could be split off to a separate agent run, even if the user only says "spin up an agent", "delegate", "fan out", "in parallel" or "ask another model", and for any `gogent` command. USE FOR: launch an agent; start a subagent; delegate a task; parallel agents; one-off ephemeral agent run (`-d`); resume a session (`-s`); run with another model, effort, workflow or working directory; `gogent sessions`, `gogent models`, `gogent workflows`, `gogent skills`, `gogent context`, `gogent upgrade`.
---

# Using `gogent`

`gogent` is the agent harness you may be running inside. Calling it from the shell starts a separate agent with its own session, context and tools. Use it to hand off self-contained tasks.

## Core rules

- **Put the task first, then flags**: `gogent "<task>" [...flags]`. Anything written before the task is not read as the task. `gogent -d "<task>"` silently drops the task, starts interactive mode, reads empty stdin and exits 0 without doing anything.
- **Quote the task as one argument.** Only the first positional argument is used.
- **Use `-d` for one-off runs.** It doesn't load or save chat history and deletes the session folder when the run ends. Leave `-d` off only if you'll resume the session.
- **One-shot output**: a run with a task streams nothing. It prints only the agent's final answer to stdout, and without `-d` it then prints `[harness] session id: <id>`. Errors print as `[error]...`, and the exit code is still 0, so read the output. Don't rely on the exit code.
- **Set a long shell timeout.** A subagent can take minutes. Give your shell call a big timeout (for example 1800s), or run it detached (see below). If your call times out, the subagent is killed.
- **Write self-contained prompts.** The subagent sees none of your conversation. Include the goal, the relevant paths, the constraints, what "done" means and the exact shape of the answer you want back (for example "Reply with only a JSON object {...}" or "Reply with a 5-line summary").
- **No sandbox**: subagents run shell commands with the user's permissions and don't ask first. Only delegate what you would do yourself.

## Launching agents

```bash
# one-off subagent in the current directory (default model and workflow)
gogent "<task>" -d

# another directory, model, effort or workflow
gogent "<task>" -d -w path/to/repo -m <model-id> -e high -f <workflow>

# cap the run and raise the subagent's own per-command timeout
gogent "<task>" -d --max-turns 30 -t 600

# run a skill as the task
gogent "/<skill-name> <text>" -d
```

- **Model**: the subagent does not inherit your model. It uses `-m`/`-e` if given, and the global default (`gogent models set-default`) otherwise. `-e` only applies together with `-m`. Run `gogent models list` (JSON) to see valid IDs and efforts.
- **Workflow** (`-f`, default `default`) sets the subagent's system prompt. Run `gogent workflows list -w <dir>` to see valid names. Pick one that runs autonomously, because a one-shot run ends as soon as the agent replies without a tool call. If a workflow stops to ask questions, you only get the questions back.
- **Working directory** (`-w`, default `.`) is where the subagent's commands run, and it decides which AGENTS.md, workflows and skills it finds.

## Parallel or long runs

Start each agent detached with its own log, then wait for all of them and read the logs:

```bash
nohup gogent "<task A>" -d -w repoA > /tmp/agent-a.log 2>&1 &
nohup gogent "<task B>" -d -w repoB > /tmp/agent-b.log 2>&1 &
wait   # only works in the same shell call; otherwise poll the logs (or pgrep -f gogent)
```

Don't point parallel agents at the same files in the same directory. They'll overwrite each other's edits.

## Resuming a session

Leave off `-d` when you need follow-ups. You can choose the ID with `-s`, or read it from the last output line:

```bash
gogent "<task>" -s review-auth             # creates or continues session "review-auth"
gogent "<follow-up>" -s review-auth        # same session, full history kept
gogent sessions delete review-auth         # clean up when done
```

The model saved for a session is reused on resume unless you pass `-m`.

## Other commands

All print JSON unless noted. Each accepts `-h`.

| Command | Purpose |
| --- | --- |
| `gogent sessions list` | Session IDs: `{"sessions": [...]}` |
| `gogent sessions transcript <id>` | The session's transcript.json (what the model saw) |
| `gogent sessions chat-history <id>` | Human-readable history: user, assistant, tool, meter and error entries |
| `gogent sessions delete <id>` | Delete a session folder |
| `gogent models list` | Models with `supportedReasoningEfforts` |
| `gogent models set-default -m <id> -e <effort>` | Set the global default model (both flags required) |
| `gogent workflows list [-w dir]` | Workflow names for `-f`, with path and full prompt |
| `gogent skills list [-w dir]` | Skills found for a directory |
| `gogent context view [-w dir]` | The context block added to the first message (text) |
| `gogent context tools [-w dir]` | Tools given to the model |
| `gogent upgrade [-c]` | Upgrade the binary (`-c` only checks) |

## Gotchas

- Running `gogent` with no task is interactive and waits on stdin. Never call it without a task from a non-interactive shell.
- Auth uses `GOGENT_GITHUB_TOKEN` (or `-g`, or `$GOGENT_DIRECTORY/.env`). `not signed in with GitHub Copilot` means the token is missing or invalid. `No LLM config set...` means you need to pass `-m` or run `models set-default`.
- `max turns exceeded: N` stops the request. Without `-d`, you can resume the session.
- Inside your own commands, `GOGENT_SESSION` points to your current session folder. It isn't the subagent's.
