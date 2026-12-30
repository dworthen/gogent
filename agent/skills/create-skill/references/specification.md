# Agent Skills Specification Reference

> Condensed from the [agentskills.io specification](https://agentskills.io/specification) and best practices guides.

## SKILL.md Frontmatter

| Field | Required | Constraints |
|-------|----------|-------------|
| `name` | Yes | Max 64 chars. Lowercase `a-z`, numbers, hyphens. No leading/trailing/consecutive hyphens. Must match directory name. |
| `description` | Yes | Max 1024 chars. Non-empty. What it does + when to use it. |
| `license` | No | License name or bundled license file reference. |
| `compatibility` | No | Max 500 chars. Environment requirements. |
| `metadata` | No | Arbitrary string key-value pairs. |
| `allowed-tools` | No | Space-separated pre-approved tools. Experimental. |

## Directory Structure

```
skill-name/
├── SKILL.md          # Required: metadata + instructions
├── scripts/          # Optional: executable code
├── references/       # Optional: additional documentation
├── assets/           # Optional: templates, data files
└── evals/            # Optional: test cases and eval results
    ├── evals.json    # Test case definitions
    └── files/        # Input files for test cases
```

## Progressive Disclosure Budget

| Stage | Token Budget | What loads |
|-------|-------------|------------|
| Discovery | ~100 tokens | `name` + `description` only |
| Activation | < 5000 tokens | Full SKILL.md body |
| Execution | As needed | scripts/, references/, assets/ |

Keep SKILL.md under 500 lines. Move detail to references/.

## Body Content Patterns

### Gotchas
Environment-specific facts that defy assumptions. Highest-value content in many skills.

```markdown
## Gotchas
- The `users` table uses soft deletes. Include `WHERE deleted_at IS NULL`.
- User ID is `user_id` in DB, `uid` in auth service, `accountId` in billing.
```

### Output templates
Concrete structures agents pattern-match against.

### Checklists
Help agent track progress in multi-step workflows.

### Validation loops
Do work → run validator → fix issues → repeat until passing.

### Plan-validate-execute
Create intermediate plan → validate against source of truth → execute.

## Script Design Rules

1. No interactive prompts — flags, env vars, stdin only
2. Document with `--help` (brief description, flags, examples)
3. Helpful error messages (what went wrong, what expected, what to try)
4. Structured output (JSON/CSV over free-form text)
5. Data to stdout, diagnostics to stderr
6. Idempotent — safe to retry
7. Meaningful exit codes (documented in --help)
8. `--dry-run` for destructive operations
9. Predictable output size — support pagination for large output

## Self-Contained Script Dependencies

- **Python**: PEP 723 inline metadata + `uv run`
- **Deno**: `npm:` / `jsr:` import specifiers
- **Bun**: Version-pinned imports, auto-install
- **Ruby**: `bundler/inline`
- **Go**: `go run` with module path

## Evaluation Structure

```
skill-workspace/
└── iteration-N/
    ├── eval-test-name/
    │   ├── with_skill/
    │   │   ├── outputs/
    │   │   ├── timing.json
    │   │   └── grading.json
    │   └── without_skill/
    │       └── ...
    └── benchmark.json
```

Test cases in `evals/evals.json`: prompt + expected_output + optional files + assertions.
Grade assertions as PASS/FAIL with specific evidence.
