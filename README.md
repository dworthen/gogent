# gogent

A simple agent harness, written in Go, that drives GitHub Copilot models with a single shell tool and a transcript the model can edit.

gogent runs one loop: it sends the conversation to the model, runs the shell commands the model asks for, appends the results and repeats until the model answers without calling a tool. How to plan, how to manage context and when to stop are left to the model and to the workflow (system prompt) you choose. You can use it as a command-line tool or embed it as a Go library (`github.com/dworthen/gogent/agent`).

## Install (Linux and macOS)

Prebuilt binaries are published on [GitHub Releases](https://github.com/dworthen/gogent/releases) for Linux and macOS on amd64 (x64) and arm64 (Apple silicon). The install script picks the right one for your machine:

```bash
curl -fsSL https://raw.githubusercontent.com/dworthen/gogent/main/scripts/install.sh | bash
```

The binary is installed to `~/.gogent/bin/gogent`, and that folder is added to your `PATH` (in `~/.zprofile`, `~/.bashrc` or `~/.profile`, depending on your shell). Restart your terminal afterwards.

Options:

```bash
# install a specific release and/or into another folder
curl -fsSL https://raw.githubusercontent.com/dworthen/gogent/main/scripts/install.sh | bash -s -- --version v0.1.0 --to ~/.local/bin
```

To install manually, download `linux-x64.tar.gz`, `linux-arm64.tar.gz`, `darwin-x64.tar.gz` or `darwin-arm64.tar.gz` from the releases page, extract it and put `gogent` on your `PATH`.

Update later with `gogent upgrade` (or `gogent upgrade -c` to only check).

## Quick start

gogent talks to models through GitHub Copilot, so you need a GitHub account with Copilot access and a GitHub token.

```bash
# authenticate: set the token (or pass -g/--github-token, or put it in ~/.gogent/.env)
export GOGENT_GITHUB_TOKEN=ghp_xxx

# choose a model
gogent models list                               # models available to your account (JSON)
gogent models set-default -m <model-id> -e medium

# interactive chat in the current directory
gogent

# a single task, then exit (prints the session id)
gogent "add a unit test for util.Clip"

# resume a session, interactively or with another task
gogent -s 3f9a0c1b2d4e5f60
gogent -s 3f9a0c1b2d4e5f60 "now add docs"

# work in another directory, with another model or workflow
gogent -w ~/src/myapp -m <model-id> -e high -f minimal "fix the failing test"

# sessions, skills and workflows
gogent sessions list
gogent skills list
gogent workflows list                            # names you can pass to -f
```

At the interactive `>` prompt, `/skills` lists the available skills, and `/<skill-name> [text]` runs one (for example `/create-skill a skill for writing changelogs`). Press Enter on an empty line to finish, or Ctrl+C to cancel.

> [!WARNING]
> The model's shell commands are not sandboxed and are not confirmed before they run. They have the same permissions as you. Only run gogent in folders and on machines where that's acceptable.

## Documentation

Full documentation is in [`docs/`](docs/index.html):

- [Overview](docs/index.html)
- [Getting started](docs/getting-started.html): install, authenticate, choose a model, first run
- [CLI reference](docs/cli.html): every command, flag, environment variable and interactive command
- [Concepts](docs/concepts.html): sessions, the editable transcript, workflows, skills, project instructions, the shell tool and the meter
- [Library guide](docs/library.html): embed the agent in your own Go program, with the API reference
