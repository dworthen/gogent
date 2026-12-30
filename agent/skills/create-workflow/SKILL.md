---
name: create-workflow
description: >
  Create a new gogent workflow: a WORKFLOW.md system prompt at
  .gogent/workflows/<name>/WORKFLOW.md built from the user's description of what the agent
  should do. Use when the user asks to create, add, scaffold or write a gogent workflow,
  a new agent mode, or a WORKFLOW.md, even if they only describe the agent's behavior.
  USE FOR: new workflow; create workflow <name>; add a WORKFLOW.md; workflow system prompt.
user-invocable: true
---

# Create a gogent workflow

Goal: write `.gogent/workflows/<WORKFLOW_NAME>/WORKFLOW.md`, a system prompt for the gogent agent loop. The file has a fixed header, a body you write from the user's description, and a fixed footer copied verbatim.

## Process

1. **Get the workflow name.** Use the name given when the skill was called. If none was given, **ask the user for it and stop until they answer**. Do not make one up. It must be lowercase letters, digits and single hyphens (e.g. `code-review`). If the user's name doesn't fit, suggest the normalized form (`Code Review` → `code-review`) and confirm it with them.
2. **Get the workflow description.** Use the user's description of what the workflow's agent should do. If there is none, or it is too vague to act on, ask for it. Ask at most 2 short questions about what is missing, such as the goal, the inputs and the expected output or deliverable.
3. **Check for collisions.** If `.gogent/workflows/<name>/WORKFLOW.md` exists, ask before overwriting it.
4. **Write the body** to a temp file (e.g. `/tmp/<name>-body.md`). Only write the workflow-specific middle section (see "Writing the body"). Leave out the header and footer.
5. **Assemble the file** from the project root:
   ```bash
   bun run $GOGENT_DIRECTORY/skills/create-workflow/scripts/create_workflow.ts --name <name> --body-file /tmp/<name>-body.md
   ```
   Add `--force` only if the user approved an overwrite. Use `--dry-run` to preview the result. The script prints JSON: `ok`, `path` and `action`. Exit code 2 means the file already exists.
6. **Validate** (see the checklist below), then tell the user the path and show the body you wrote.

## File layout (fixed, don't change it)

```
You are a coding agent. You run inside a minimal framework: one loop that sends this conversation to you, executes the tools you call, and appends their results. <BODY…>

<footer paragraph 1: "Your editable context is stored in {transcript_path}. …">

<footer paragraph 2: "After each turn the framework appends one line …">
```

- The header is `assets/header.md`. The footer is `assets/footer.md`, which holds the last two paragraphs of `.gogent/workflows/minimal/WORKFLOW.md` byte for byte. The script inserts both, so never retype or paraphrase them.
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
- Run the script from the project root (the directory containing `.gogent/`), or pass `--root`.

## Validation checklist

- [ ] The file is at `.gogent/workflows/<name>/WORKFLOW.md` and `<name>` is the name the user gave or confirmed.
- [ ] The first line starts with the exact header sentence.
- [ ] The file ends with the footer, unchanged. Check with: `tail -n 3 .gogent/workflows/<name>/WORKFLOW.md | diff - .agents/skills/create-workflow/assets/footer.md`
- [ ] The body reflects the user's description and doesn't duplicate the header or footer.
