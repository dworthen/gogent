#!/usr/bin/env bun
/**
 * Assemble <root>/.gogent/workflows/<name>/WORKFLOW.md (project-local) or, with
 * --global, $GOGENT_DIRECTORY/workflows/<name>/WORKFLOW.md from the fixed
 * header, a user-specific body, and the fixed footer (copied verbatim from assets/).
 * No dependencies beyond the Bun runtime.
 */
import { parseArgs } from 'node:util'
import {
  existsSync,
  mkdirSync,
  readFileSync,
  writeFileSync,
  statSync,
} from 'node:fs'
import { dirname, join } from 'node:path'

const HELP = `Usage: bun run scripts/create_workflow.ts --name NAME [--body-file PATH] [--root DIR | --global] [--force] [--dry-run]

Assemble <root>/.gogent/workflows/<name>/WORKFLOW.md (project-local, the default)
or, with --global, $GOGENT_DIRECTORY/workflows/<name>/WORKFLOW.md from the fixed
header, a user-specific body, and the fixed footer (copied verbatim from assets/).

Options:
  --name NAME       workflow name (lowercase, digits, hyphens), e.g. code-review  [required]
  --body-file PATH  file with the workflow-specific body; reads stdin if omitted
  --root DIR        project root containing .gogent/ (default: cwd)
  --global          write to $GOGENT_DIRECTORY/workflows/ instead (requires
                    GOGENT_DIRECTORY; cannot be combined with --root)
  --force           overwrite an existing WORKFLOW.md
  --dry-run         print the assembled content in JSON, write nothing
  -h, --help        show this help

Examples:
  bun run scripts/create_workflow.ts --name code-review --body-file /tmp/body.md
  cat body.md | bun run scripts/create_workflow.ts --name code-review
  bun run scripts/create_workflow.ts --name code-review --body-file b.md --dry-run
  bun run scripts/create_workflow.ts --name code-review --body-file b.md --force
  bun run scripts/create_workflow.ts --name code-review --body-file b.md --global

Output: one JSON object on stdout: {"ok", "path", "action", ...}.
Exit codes: 0 ok, 1 usage/validation error, 2 target exists (use --force).`

const ASSETS = join(import.meta.dir, '..', 'assets')
const NAME_RE = /^[a-z0-9]+(-[a-z0-9]+)*$/

function out(obj: Record<string, unknown>): void {
  console.log(JSON.stringify(obj))
}

function fail(
  msg: string,
  code = 1,
  extra: Record<string, unknown> = {},
): never {
  out({ ok: false, error: msg, ...extra })
  process.exit(code)
}

async function main(): Promise<void> {
  let values: Record<string, string | boolean | undefined>
  try {
    ;({ values } = parseArgs({
      args: Bun.argv.slice(2),
      options: {
        name: { type: 'string' },
        'body-file': { type: 'string' },
        root: { type: 'string' },
        global: { type: 'boolean', default: false },
        force: { type: 'boolean', default: false },
        'dry-run': { type: 'boolean', default: false },
        help: { type: 'boolean', short: 'h', default: false },
      },
      strict: true,
    }))
  } catch (e) {
    fail(`${(e as Error).message}. Run with --help for usage.`)
  }

  if (values.help) {
    console.log(HELP)
    return
  }

  if (values.global && values.root !== undefined)
    fail('--global and --root cannot be used together')
  let workflowsDir: string
  if (values.global) {
    const appDir = (process.env.GOGENT_DIRECTORY ?? '').trim()
    if (!appDir)
      fail(
        'GOGENT_DIRECTORY is not set; it is required with --global to locate the global workflows directory',
      )
    workflowsDir = join(appDir, 'workflows')
  } else {
    workflowsDir = join((values.root as string | undefined) ?? '.', '.gogent', 'workflows')
  }

  const name = values.name as string | undefined
  if (!name)
    fail('missing --name; pass the workflow name, e.g. --name code-review')
  if (!NAME_RE.test(name) || name.length > 64) {
    fail(
      `invalid name '${name}': use lowercase letters, digits and single hyphens, e.g. 'code-review'`,
    )
  }

  let body: string
  const bodyFile = values['body-file'] as string | undefined
  if (bodyFile) {
    if (!existsSync(bodyFile) || !statSync(bodyFile).isFile())
      fail(`body file not found: ${bodyFile}`)
    body = readFileSync(bodyFile, 'utf8')
  } else {
    if (process.stdin.isTTY)
      fail('no body given: pass --body-file PATH or pipe the body on stdin')
    body = await Bun.stdin.text()
  }
  body = body.trim()
  if (!body) fail("body is empty: describe what the workflow's agent should do")

  const header = readFileSync(join(ASSETS, 'header.md'), 'utf8').trim()
  const footer = readFileSync(join(ASSETS, 'footer.md'), 'utf8').replace(
    /\n+$/,
    '',
  )
  if (body.startsWith(header.slice(0, 40))) {
    fail(
      'body already starts with the fixed header; pass only the workflow-specific middle section',
    )
  }
  if (body.includes('Your editable context is stored in')) {
    fail(
      'body already contains the fixed footer; pass only the workflow-specific middle section',
    )
  }

  // Header and body share the first paragraph (as in the minimal example);
  // if the body starts with a heading, list, quote, code block or table, put it in its own paragraph.
  const sep = /^([#\-*>`|]|\d+[.)])/.test(body) ? '\n\n' : ' '
  const content = `${header}${sep}${body}\n\n${footer}\n`

  const path = join(workflowsDir, name, 'WORKFLOW.md')
  const exists = existsSync(path)
  if (values['dry-run']) {
    out({ ok: true, action: 'dry-run', path, exists, content })
    return
  }
  if (exists && !values.force) {
    fail(
      `${path} already exists; ask the user, then rerun with --force to overwrite`,
      2,
      { path },
    )
  }
  mkdirSync(dirname(path), { recursive: true })
  writeFileSync(path, content, 'utf8')
  out({
    ok: true,
    action: exists ? 'overwritten' : 'created',
    path,
    bytes: Buffer.byteLength(content),
  })
}

await main()
