---
name: create-workflow
description: >
  Create a new gogent workflow: a WORKFLOW.md system prompt built from the user's description
  of what the agent should do, saved to the project at .gogent/workflows/<name>/WORKFLOW.md,
  or globally at $GOGENT_DIRECTORY/workflows/<name>/WORKFLOW.md when the user asks for a
  global workflow. Use when the user asks to create, add, scaffold or write a gogent workflow,
  a new agent mode, or a WORKFLOW.md, even if they only describe the agent's behavior.
  USE FOR: new workflow; create workflow <name>; create a global workflow; add a WORKFLOW.md;
  workflow system prompt.
user-invocable: true
---

# Create a gogent workflow

Goal: write a `WORKFLOW.md`, a system prompt for the gogent agent loop. The file has a fixed header, a body you write from the user's description, and a fixed footer copied verbatim. Where it is saved depends on the scope:

- **Project (default):** `.gogent/workflows/<WORKFLOW_NAME>/WORKFLOW.md`, relative to the project root.
- **Global:** `$GOGENT_DIRECTORY/workflows/<WORKFLOW_NAME>/WORKFLOW.md`, available in every project. Use this only when the user explicitly asks for a global workflow (e.g. "global", "globally", "for all projects").

Below, `<path>` means the path for the chosen scope.

## Process

1. **Get the workflow name.** Use the name given when the skill was called. If none was given, **ask the user for it and stop until they answer**. Do not make one up. It must be lowercase letters, digits and single hyphens (e.g. `code-review`). If the user's name doesn't fit, suggest the normalized form (`Code Review` → `code-review`) and confirm it with them.
2. **Decide the scope.** If the user explicitly asked for a global workflow, the scope is global. Otherwise it is project. Don't ask about the scope.
3. **Get the workflow description.** Use the user's description of what the workflow's agent should do. If there is none, or it is too vague to act on, ask for it. Ask at most 2 short questions about what is missing, such as the goal, the inputs and the expected output or deliverable.
4. **Check for collisions.** If `<path>` exists, ask before overwriting it.
5. **Write the body** to a temp file (e.g. `/tmp/<name>-body.md`). Only write the workflow-specific middle section (see "Writing the body"). Leave out the header and footer.
6. **Assemble the file.** For a project workflow, run from the project root:
   ```bash
   bun run $GOGENT_DIRECTORY/skills/create-workflow/scripts/create_workflow.ts --name <name> --body-file /tmp/<name>-body.md
   ```
   For a global workflow, add `--global` (don't combine it with `--root`):
   ```bash
   bun run $GOGENT_DIRECTORY/skills/create-workflow/scripts/create_workflow.ts --name <name> --body-file /tmp/<name>-body.md --global
   ```
   Add `--force` only if the user approved an overwrite. Use `--dry-run` to preview the result. The script prints JSON: `ok`, `path` and `action`. Exit code 2 means the file already exists.
7. **Validate** (see the checklist below), then tell the user the path and show the body you wrote.

## File layout (fixed, don't change it)

```
You are a coding agent. You run inside a minimal framework: one loop that sends this conversation to you, executes the tools you call, and appends their results. <BODY…>

<footer paragraph 1: "Your editable context is stored in {transcript_path}. …">

<footer paragraph 2: "After each turn the framework appends one line …">
```

- The header is `assets/header.md`. The footer is `assets/footer.md`, which holds the last two paragraphs of the built-in `minimal` workflow byte for byte. The script inserts both, so never retype or paraphrase them.
- Prose bodies continue the header's paragraph, as in the minimal example. Bodies that start with a heading, list or code block start a new paragraph.

## Writing the body

The body is a system prompt, so address the agent as "you". Capture the user's description faithfully. Keep their requirements, constraints, names, paths and commands. Don't invent scope they didn't ask for. Cover these where they apply:

- What the agent's job is and what "done" looks like (the deliverable and where it goes).
- The steps or approach to follow, plus any rules, constraints or things to avoid.
- The tools, commands, files or conventions to use.

Keep it tight. The footer already covers context management and how to end the task, so don't repeat that. Plain paragraphs suit short workflows. Use headings and lists only when the workflow has distinct steps.

## Gotchas

- `{transcript_path}` and `{image_part}` in the footer are template placeholders that the gogent framework fills in. Leave them as they are, and don't put other `{…}` placeholders in the body unless the user asks for them.
- The minimal example's first paragraph continues past the header ("Nothing else is decided for you…"). That text is **not** part of the required header, so only add it to the body if the user's workflow calls for it.
- For project workflows, run the script from the project root (the directory containing `.gogent/`), or pass `--root`.
- `--global` needs `GOGENT_DIRECTORY` to be set. gogent sets it for you; if it is missing, the script exits with an error rather than guessing.

## Validation checklist

- [ ] The file is at `<path>` for the right scope (global only if the user asked for it) and `<name>` is the name the user gave or confirmed.
- [ ] The first line starts with the exact header sentence.
- [ ] The file ends with the footer, unchanged. Check with: `tail -n 3 <path> | diff - $GOGENT_DIRECTORY/skills/create-workflow/assets/footer.md`, using the `path` the script printed.
- [ ] The body reflects the user's description and doesn't duplicate the header or footer.
