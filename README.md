# repoLM - CLI 

> "It's not about the code you have, it's about the context you send."

**repoLM** is a fast, local-first TUI tool designed to package your project into a single, LLM-ready "Context Capsule". No fluff, no cloud, just your code in a format LLMs actually understand.

## Why?

Loading a whole repo into a browser chat is a pain. `repoLM` makes it a one-command operation. It handles the `node_modules`, it respects your `.gitignore`, and it even tells you when you're about to leak a secret.

- **Fast.** Written in Go.
- **Selective.** TUI for picking exactly what matters.
- **Delta-aware.** Only send what changed since the last capsule.
- **Safe.** Built-in regex heuristics for secrets.

## Install

```bash
git clone https://github.com/drake/repolm.git
cd repolm
go build -o repolm ./cmd/repolm
```

## Use

Just run it in your project root:

```bash
./repolm
```

### Keybindings
- `j/k` or `up/down`: Navigate
- `space`: Toggle file selection
- `enter`: Generate capsule (`project.context.md`)
- `q` or `ctrl+c`: Quit

## The Capsule

The output is a single Markdown file containing:
1. **Metadata**: Project hash, timestamp, and tool version.
2. **Project Tree**: A nested view of your included files.
3. **Change Summary**: Simple diff stats (Added/Modified/Deleted).
4. **File Content**: Clean, fenced code blocks with language tags.
5. **Embedded Manifest**: A JSON block at the bottom for state tracking.

## Development

Requires Go 1.21+. 

Built with:
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) for the TUI.
- [Cobra](https://github.com/spf13/cobra) for the CLI.
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) for the styling.

## License

MIT. See [LICENSE](LICENSE).
