# repoLM

Turn a repository into a **single LLM-ready context file**.

`repoLM` scans a project, respects `.gitignore`, lets you select files in a TUI, and generates a consolidated `project.context.md` you can drop directly into an LLM.

It also tracks a manifest so future runs only include **changed files instead of the entire repo**.

---

# Demo

<!-- TODO: replace with gif or video -->

![repoLM demo](./repolm.gif)

---

# Quick Start

Install:

```bash
go install github.com/drakeafk/repoLM/cmd/repolm@latest
```

Run inside any repo:

```bash
repolm
```

Select files in the UI and generate:

```
project.context.md
```

Paste that file into your LLM.

---

# Features

- Terminal UI for selecting files
- Respects `.gitignore`
- Generates a single **markdown context capsule**
- Delta-aware (tracks changed files)
- Skips binaries
- Local-first (no uploads or external services - crazy this is a 'feature' these days)

---

# Installation

## Option 1 — Go Install (recommended)

```bash
go install github.com/drakeafk/repoLM/cmd/repolm@latest
```

Ensure your Go bin directory is in your PATH:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
```

Then run:

```bash
repolm
```

---

## Option 2 — Build From Source

```bash
git clone https://github.com/drakeafk/repoLM
cd repoLM

go build -o repolm ./cmd/repolm
```

Run:

```bash
./repolm
```

---

# Usage

Run inside a repository:

```bash
repolm
```

Controls:

```
↑ ↓   navigate
space toggle file selection
enter generate context
```

After confirmation repoLM generates:

```
project.context.md
```

This file includes:

- project metadata
- selected file contents
- token estimates
- file hashes for change tracking

---

# Delta Updates

repoLM stores state in:

```
.llm-context/last_manifest.json
```

This allows repoLM to detect which files changed since the last run and regenerate context without resending the entire repository.

---

# Architecture

```
             ┌───────────────────┐
             │   repo directory   │
             └─────────┬─────────┘
                       │
                       ▼
              ┌────────────────┐
              │ file discovery │
              │ + .gitignore   │
              └────────┬───────┘
                       │
                       ▼
              ┌────────────────┐
              │   filter step   │
              │ binaries       │
              │ ignored files  │
              │ large files    │
              └────────┬───────┘
                       │
                       ▼
               ┌───────────────┐
               │  TUI selector  │
               │ (bubbletea)    │
               └───────┬───────┘
                       │
                       ▼
             ┌───────────────────┐
             │ context generator │
             │ markdown output   │
             └─────────┬─────────┘
                       │
                       ▼
              ┌─────────────────┐
              │ project.context │
              │       .md       │
              └─────────────────┘
                       │
                       ▼
               ┌──────────────┐
               │ manifest +   │
               │ file hashes  │
               │ delta state  │
               └──────────────┘
```

---

# VS Code Extension

There is also a VS Code extension for generating context directly inside the editor:

https://github.com/DrakeAFK/repolm-vscode

---

# Status

Work in progress.

Core workflow is functional but there are still a few rough edges and minor bugs while the tool stabilizes.