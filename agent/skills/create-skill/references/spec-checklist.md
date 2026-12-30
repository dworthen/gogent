# Agent Skills Spec Checklist

> Canonical checklist distilled from the [agentskills.io specification](https://agentskills.io/specification) and description best practices. Referenced by `create-skill` during validation (Step 7) and vendored into `skill-auditor` for audit checks.

## Frontmatter

- [ ] **F01**: `name` field present and non-empty
- [ ] **F02**: `name` is max 64 characters
- [ ] **F03**: `name` uses only lowercase letters, numbers, and hyphens
- [ ] **F04**: `name` has no leading, trailing, or consecutive hyphens
- [ ] **F05**: `name` matches the parent directory name exactly
- [ ] **F06**: `description` field present and non-empty
- [ ] **F07**: `description` is max 1024 characters

## Description Quality

- [ ] **D01**: Uses imperative phrasing ("Use this skill when..." or "Analyze X and produce Y")
- [ ] **D02**: Focuses on user intent, not skill internals
- [ ] **D03**: Explicitly lists contexts where the skill applies, including non-obvious ones
- [ ] **D04**: Includes trigger keywords or a `USE FOR:` block for discoverability
- [ ] **D05**: Does not exceed ~100 discovery tokens (name + description combined)

## Structure

- [ ] **S01**: SKILL.md exists in the skill directory
- [ ] **S02**: SKILL.md is under 500 lines (activation budget < 5000 tokens)
- [ ] **S03**: All file references use relative paths from the skill root
- [ ] **S04**: No deeply nested reference chains (A → B → C)
- [ ] **S05**: Reference files in `references/` are actually referenced from SKILL.md or other references
- [ ] **S06**: No orphaned files in `references/`, `scripts/`, or `assets/`

## Body Content

- [ ] **B01**: Clear goal statement present (1-2 sentences near the top)
- [ ] **B02**: Process/workflow section with ordered steps
- [ ] **B03**: Gotchas section present (environment-specific facts that defy assumptions)
- [ ] **B04**: Validation or completion checklist present
- [ ] **B05**: Output format template present (if the skill produces structured output)
- [ ] **B06**: Does not restate things the agent already knows (HTTP basics, git commands, etc.)
- [ ] **B07**: Matches specificity to fragility — prescriptive for fragile ops, flexible for creative ones
- [ ] **B08**: Provides defaults, not menus — picks a recommended approach

## Scripts (if present)

- [ ] **X01**: Scripts accept input via flags, env vars, or stdin — no interactive prompts
- [ ] **X02**: Scripts include `--help` with description, flags, and usage examples
- [ ] **X03**: Scripts produce structured output (JSON/CSV) over free-form text
- [ ] **X04**: Scripts are idempotent (safe to retry)
- [ ] **X05**: Destructive scripts support `--dry-run`
- [ ] **X06**: Scripts use self-contained dependency declarations (PEP 723, npm:, etc.)
