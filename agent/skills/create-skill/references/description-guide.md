# Writing Effective Skill Descriptions

> Condensed from the [agentskills.io](https://agentskills.io) official documentation on optimizing descriptions.

## How Triggering Works

Agents use progressive disclosure. At startup, they load only `name` and `description` of each skill. When a user's task matches a description, the agent reads the full SKILL.md into context.

The description carries the entire burden of triggering. Agents typically only consult skills for tasks requiring knowledge beyond what they can handle alone.

## Principles

1. **Imperative phrasing**: "Use this skill when..." rather than "This skill does..."
2. **User intent focus**: Describe what the user is trying to achieve, not internals
3. **Be pushy**: Explicitly list contexts, including non-obvious ones — "even if they don't explicitly mention 'CSV' or 'analysis'"
4. **Concise**: A few sentences to a short paragraph. Hard limit: 1024 characters.

## Before and After Example

```yaml
# Bad — too vague
description: Process CSV files.

# Good — specific about what + when
description: >
  Analyze CSV and tabular data files — compute summary statistics,
  add derived columns, generate charts, and clean messy data. Use this
  skill when the user has a CSV, TSV, or Excel file and wants to
  explore, transform, or visualize the data, even if they don't
  explicitly mention "CSV" or "analysis."
```

## Testing Descriptions

### Design eval queries (~20 total)

**Should-trigger (8-10):** Vary phrasing, explicitness, detail, and complexity. The most valuable are non-obvious matches where description wording makes the difference.

**Should-not-trigger (8-10):** Use near-misses — queries that share keywords but need something different. "Write a python script to upload CSV rows to postgres" shares "CSV" but is ETL, not analysis.

### Run and measure

Run each query multiple times (3+). Compute trigger rate per query. Use train/validation splits (60/40) to avoid overfitting.

### Optimization loop

1. Evaluate on train + validation sets
2. Identify train set failures
3. Revise description — generalize from failures, don't add specific keywords
4. Repeat until train set passes or improvement plateaus
5. Select iteration with highest validation pass rate

Five iterations is usually enough.

## Common Patterns

**Skill-specific trigger phrases at end of description:**
```
USE FOR: extract links, collect links, link inventory, harvest links, bookmarks page
```

**Explicit negative scope:**
```
Does NOT handle database administration or schema migration — only analytical queries.
```

**Non-obvious trigger contexts:**
```
Use even when the user doesn't mention "analysis" — if they have a data file and want answers, this skill applies.
```
