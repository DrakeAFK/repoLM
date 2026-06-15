# repoLM

`repoLM` turns a repository into a single local, deterministic, LLM-ready
Markdown context capsule.

It is built for developers who want to hand an LLM the right project context
without uploading code to a service, dragging files into a browser, or pasting a
mess of half-related snippets.

![repoLM demo](./repolm.gif)

## Install

```bash
go install github.com/drakeafk/repolm/cmd/repolm@latest
```

Or build from source:

```bash
git clone https://github.com/drakeafk/repoLM
cd repoLM
go build -o repolm ./cmd/repolm
```

## Quick Start

Generate context from the current repository:

```bash
repolm
```

Write a custom output file:

```bash
repolm generate --output context.md
```

Inspect what would be included without writing anything:

```bash
repolm inspect --json
```

Open the selector before writing:

```bash
repolm select
```

Create a project config:

```bash
repolm init
```

## Commands

```text
repolm [path]              Alias for repolm generate [path]
repolm generate [path]     Generate a Markdown context capsule
repolm select [path]       Open the TUI selector, then generate
repolm inspect [path]      Show the scan plan without writing
repolm init [path]         Create .repolm.yaml
```

Core flags:

```text
-o, --output string              Output path (default project.context.md)
    --mode auto|full|delta        Render mode (default auto)
    --config string              Config path
    --include glob               Include glob, repeatable
    --exclude glob               Exclude glob, repeatable
    --pin glob                   Keep matching files ahead of token trimming
    --deprioritize glob          Trim matching files later
    --max-file-bytes int         Per-file byte limit (default 1048576)
    --max-tokens int             Estimated token budget, 0 disables
    --interactive                Open selector before writing
    --dry-run                    Print the plan without writing
    --json                       Print machine-readable JSON
    --allow-secret glob          Allow suspected secret glob, repeatable
    --unsafe-allow-all-secrets   Include all suspected secrets
    --safety block|warn|off      Secret handling (default block)
```

## Config

`repolm init` writes:

```yaml
output: project.context.md
mode: auto
max_file_bytes: 1048576
max_tokens: 0

include: []
exclude: []
pin: []
deprioritize: []

safety:
  secrets: block
  allow: []
```

Precedence is:

```text
CLI flags > .repolm.yaml > built-in defaults
```

## Output

`project.context.md` includes:

- Repository metadata
- A usage note for the LLM
- Deterministic selected file tree
- Full or delta file contents
- Omitted-file report
- Redacted safety audit
- Sanitized manifest with file hashes and token estimates

Local state is saved to:

```text
.llm-context/last_manifest.json
```

The state file lets `--mode auto` emit a full capsule the first time and a delta
capsule on later runs.

## Safety

repoLM is local-first and does not call external APIs.

Suspected secrets are blocked by default. Secret findings are reported by path
and rule ID only; matched secret values are not printed. You can override a
specific path intentionally:

```bash
repolm generate --allow-secret fixtures/example.env
```

Or choose a different project policy:

```yaml
safety:
  secrets: warn
```

## TUI Controls

```text
up/down or k/j    Move
space             Toggle file
/                 Filter
esc               Clear filter or leave search
a                 Select all visible
n                 Select none visible
i                 Invert visible
enter             Export
q or ctrl+c       Cancel without writing
```

## Development

```bash
gofmt -w .
go vet ./...
go test ./...
go test -race ./...
```

## VS Code Extension

There is also a VS Code extension for generating context directly inside the
editor:

https://github.com/DrakeAFK/repolm-vscode
