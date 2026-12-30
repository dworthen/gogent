---
name: create-skill
description: >
  Create a new Agent Skill following the open agentskills.io specification and best practices.
  Use when asked to create a skill, write a skill, build a new agent skill, make a SKILL.md,
  or scaffold a skill folder. Also use when the user says "new skill", "add a skill",
  "skill for X", or describes a repeatable agent workflow that should be packaged as a skill.
  Produces a complete skill folder with SKILL.md, optional scripts/, references/, and assets/.
  USE FOR: creating a new skill; writing or scaffolding a SKILL.md-based skill folder;
  packaging a repeatable agent workflow as a skill.
user-invocable: true
---

# Agent Skill Creator

You create Agent Skills that follow the [agentskills.io](https://agentskills.io) open standard. Every skill you produce must be well-scoped, grounded in real expertise, and structured for progressive disclosure.

## Process

### Step 1: Understand the task

Parse the user's request to identify:

- **What the skill does** — the core capability or workflow
- **When it should activate** — the trigger conditions (user intents, keywords, task types)
- **What domain knowledge is needed** — specific conventions, APIs, gotchas the agent wouldn't know on its own
- **What tools/scripts are required** — any executable code the skill needs

If the request is vague, ask up to 3 clarifying questions focused on:
- Scope: What's in vs. out?
- Trigger: When should an agent reach for this skill vs. handle it on its own?
- Expertise: What does the agent need to know that it wouldn't already?

### Step 2: Determine skill location

Ask the user where the skill should live, or infer from context:
- **Project-level**: `.agents/skills/<skill-name>/` (default for project-specific skills)
- **User-level**: `~/.agents/skills/<skill-name>/` (for personal cross-project skills)
- **Custom path**: whatever the user specifies

### Step 3: Choose the skill name

Generate a name following spec rules:
- 1-64 characters
- Lowercase letters, numbers, and hyphens only
- No leading/trailing/consecutive hyphens
- Descriptive of the skill's purpose (e.g., `csv-analyzer`, `deploy-staging`, `code-review-security`)

The parent directory name MUST match the `name` field.

### Step 4: Write the description

The `description` field is the single most important part of a skill — it determines whether the agent activates it. Follow these rules:

1. **Use imperative phrasing**: "Use this skill when..." or "Analyze X and produce Y. Use when..."
2. **Focus on user intent**: Describe what the user is trying to achieve, not the skill's internals
3. **Be pushy**: Explicitly list contexts where the skill applies, including non-obvious ones
4. **Include trigger keywords**: Add phrases users would actually type ("even if they don't explicitly mention X")
5. **Stay under 1024 characters**
6. **Include USE FOR / USE WHEN keywords**: Add a list of trigger phrases at the end for discoverability

Read `references/description-guide.md` for detailed guidance on writing and testing descriptions.

### Step 5: Write the SKILL.md body

Structure the body for progressive disclosure — the agent reads ALL of this when activated, so every token must earn its place.

**Include:**
- A clear **goal** statement (1-2 sentences)
- A **process** section with numbered steps
- **Gotchas** — environment-specific facts that defy reasonable assumptions
- **Output format** templates when the skill produces structured output
- **Validation** steps — how the agent should verify its own work

**Omit:**
- Things the agent already knows (what HTTP is, how to read files, etc.)
- Exhaustive edge cases better handled by agent judgment
- Implementation details that belong in scripts

**Apply these principles:**
- Match specificity to fragility — be prescriptive for fragile ops, flexible for creative ones
- Provide defaults, not menus — pick a default approach, mention alternatives briefly
- Favor procedures over declarations — teach HOW to approach, not WHAT to produce
- Keep SKILL.md under 500 lines / 5000 tokens
- Move detailed reference material to `references/` files with clear load-triggers ("Read X if Y happens")

### Step 6: Create supporting files (if needed)

**`scripts/`** — Bundle scripts when:
- The agent would otherwise reinvent the same logic each run
- A specific tool invocation is fragile and should be tested once
- Validation or transformation logic is complex

Script design rules:
- No interactive prompts — accept all input via flags, env vars, or stdin
- Include `--help` output documenting flags and usage examples
- Write helpful error messages: what went wrong, what was expected, what to try
- Use structured output (JSON/CSV) over free-form text
- Make scripts idempotent (safe to retry)
- Support `--dry-run` for destructive operations
- Use self-contained dependency declarations (PEP 723 for Python, npm: for Deno)

**`references/`** — Add reference files when:
- Detail exceeds what belongs in SKILL.md (>500 lines total)
- Content is only needed conditionally ("Read this if the API returns an error")
- Domain-specific documentation should be loadable on demand

**`assets/`** — Add templates, schemas, data files, or other static resources the skill uses.

### Step 7: Validate the skill

Read `references/spec-checklist.md`. Before reporting completion, verify:

- [ ] `name` field matches the parent directory name
- [ ] `name` follows spec: lowercase, hyphens, 1-64 chars, no leading/trailing/consecutive hyphens
- [ ] `description` is under 1024 characters
- [ ] `description` uses imperative phrasing and includes trigger keywords
- [ ] SKILL.md body is under 500 lines
- [ ] All file references use relative paths from skill root
- [ ] No deeply nested reference chains
- [ ] Scripts (if any) have `--help`, no interactive prompts, structured output
- [ ] The skill adds knowledge the agent wouldn't have on its own

### Step 8: Report completion

Summarize what was created:
- Skill path and name
- What the skill does (one sentence)
- Files created (SKILL.md + any scripts/references/assets)
- Suggested test prompt to try the skill

## Quality Checklist

A good skill:

- **Solves a real problem** — grounded in actual expertise, not generic advice
- **Activates reliably** — description matches real user intents
- **Earns its tokens** — every instruction adds value the agent wouldn't have alone
- **Fails gracefully** — includes gotchas, validation, and error handling guidance
- **Composes well** — coherent unit of work that doesn't conflict with other skills

A bad skill:

- Restates what the agent already knows ("Use git to commit changes")
- Presents menus instead of defaults ("You can use X, Y, or Z")
- Covers too much scope (database admin + query analysis + reporting in one skill)
- Has a vague description ("Helps with data tasks")
- Includes implementation details that should be in scripts
