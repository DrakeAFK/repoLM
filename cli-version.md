# LLM Context Capsule

- **Project:** Project Context
- **Timestamp:** 2026-03-06T20:40:44-05:00
- **Mode:** FULL
- **Tool Version:** v0.1.0

## Project Overview

```
.gitignore
LICENSE
README.md
cmd/repolm/main.go
go.mod
go.sum
pkg/capsule/delta.go
pkg/capsule/manifest.go
pkg/capsule/renderer.go
pkg/safety/secrets.go
pkg/scanner/ignore.go
pkg/scanner/metadata.go
pkg/scanner/scanner.go
pkg/tui/tui.go
```

## File Contents

### FILE: .gitignore
- **Hash:** 59338bab3e1f48b18c02e4689a33476c93cea48600a3a556527af9164c56e756
- **Size:** 145 bytes

```
# Binaries
/repolm
repolm.exe

# Local State
.llm-context/

# Capsules
project.context.md
*.context.*.md

# Go
vendor/

# OS
.DS_Store
Thumbs.db

```

### FILE: LICENSE
- **Hash:** 9de1068b1f54ac983ca9ebd5bd4b241fe97815b46ca6b3904bb2af13a36b440f
- **Size:** 1062 bytes

```
MIT License

Copyright (c) 2026 Drake

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

```

### FILE: README.md
- **Hash:** 476c16964a7b987f2c27df55867b04efb8a6056a06795485e8111a9e83126a18
- **Size:** 1726 bytes

```markdown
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

```

### FILE: cmd/repolm/main.go
- **Hash:** 6e2d51d215cfabc29c8be82ea6a6f5bcf5c7eb41863f7a3101291359e1582b8b
- **Size:** 3203 bytes

```go
package main

import (
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/drakeafk/repolm/pkg/capsule"
	"github.com/drakeafk/repolm/pkg/scanner"
	"github.com/drakeafk/repolm/pkg/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "repolm",
	Short: "RepoLM is a tool to generate LLM Context Capsules",
	Long:  `A cross-platform, local-first TUI tool that generates a single LLM Context Capsule file representing a curated snapshot of a project directory.`,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Printf("Error: could not get current directory: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Scanning project...")
		s := scanner.NewScanner(cwd)
		s.AddIgnoreRule(scanner.NewPresetIgnoreRule())
		if gi, err := scanner.NewGitIgnoreRule(cwd); err == nil {
			s.AddIgnoreRule(gi)
		}

		files, err := s.Scan()
		if err != nil {
			fmt.Printf("Error: scan failed: %v\n", err)
			os.Exit(1)
		}

		sm := capsule.NewStateManager(cwd)
		lastManifest, err := sm.LoadLastManifest()
		if err != nil {
			fmt.Printf("Error: load manifest failed: %v\n", err)
		}

		m := tui.NewModel("Project Context", files)
		p := tea.NewProgram(m)
		finalModel, err := p.Run()
		if err != nil {
			fmt.Printf("Alas, there's been an error: %v", err)
			os.Exit(1)
		}

		// Handle export if model indicates it (not implemented yet in model return)
		m = finalModel.(tui.Model)
		// For now, always try to export on quit if we want to demonstrate

		fmt.Println("Generating capsule...")
		renderer := &capsule.Renderer{
			ProjectRoot: cwd,
			ToolVersion: "v0.1.0",
		}

		// Filter files by selection
		var selectedFiles []scanner.FileInfo
		for _, f := range files {
			if m.Selected[f.Path] {
				selectedFiles = append(selectedFiles, f)
			}
		}

		// Build manifest
		var fileMetadata []capsule.FileMetadata
		for _, f := range selectedFiles {
			fileMetadata = append(fileMetadata, capsule.FileMetadata{
				Path:     f.Path,
				Hash:     f.Hash,
				Size:     f.Size,
				Tokens:   f.Tokens,
				Modified: time.Now().UTC().Format(time.RFC3339),
			})
		}

		manifest := &capsule.Manifest{
			SchemaVersion: capsule.ManifestSchemaVersion,
			ProjectName:   "Project Context",
			RootPath:      cwd,
			Timestamp:     time.Now().Local().Format(time.RFC3339),
			Files:         fileMetadata,
			ToolVersion:   "v0.1.0",
		}

		delta := capsule.CalculateDelta(selectedFiles, lastManifest)

		opts := capsule.RenderOptions{
			Files:    selectedFiles,
			Manifest: manifest,
			Delta:    delta,
			IsFull:   lastManifest == nil,
		}

		output, err := renderer.Render(opts)
		if err != nil {
			fmt.Printf("Error: render failed: %v\n", err)
			os.Exit(1)
		}

		outputPath := "project.context.md"
		err = os.WriteFile(outputPath, []byte(output), 0644)
		if err != nil {
			fmt.Printf("Error: write file failed: %v\n", err)
			os.Exit(1)
		}

		err = sm.SaveManifest(manifest)
		if err != nil {
			fmt.Printf("Error: save manifest failed: %v\n", err)
		}

		fmt.Printf("Done! Capsule saved to: %s\n", outputPath)
	},
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

```

### FILE: go.mod
- **Hash:** b9fdfc7b63886087df68b8f9907ac747d50b20c4c9cf1e976bf515b65408b757
- **Size:** 1373 bytes

```
module github.com/drakeafk/repolm

go 1.25.0

require (
	github.com/aymanbagabas/go-osc52/v2 v2.0.1 // indirect
	github.com/charmbracelet/bubbletea v1.3.10 // indirect
	github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc // indirect
	github.com/charmbracelet/lipgloss v1.1.0 // indirect
	github.com/charmbracelet/x/ansi v0.10.1 // indirect
	github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd // indirect
	github.com/charmbracelet/x/term v0.2.1 // indirect
	github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/lucasb-eyer/go-colorful v1.2.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/mattn/go-localereader v0.0.1 // indirect
	github.com/mattn/go-runewidth v0.0.16 // indirect
	github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 // indirect
	github.com/muesli/cancelreader v0.2.2 // indirect
	github.com/muesli/termenv v0.16.0 // indirect
	github.com/rivo/uniseg v0.4.7 // indirect
	github.com/sabhiram/go-gitignore v0.0.0-20210923224102-525f6e181f06 // indirect
	github.com/spf13/cobra v1.10.2 // indirect
	github.com/spf13/pflag v1.0.9 // indirect
	github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e // indirect
	golang.org/x/sys v0.36.0 // indirect
	golang.org/x/text v0.3.8 // indirect
)

```

### FILE: go.sum
- **Hash:** a7f91b6dcac67df38d9a364697eb649afca7c8b5845d36d0f519a4e7684f58f9
- **Size:** 5518 bytes

```
github.com/aymanbagabas/go-osc52/v2 v2.0.1 h1:HwpRHbFMcZLEVr42D4p7XBqjyuxQH5SMiErDT4WkJ2k=
github.com/aymanbagabas/go-osc52/v2 v2.0.1/go.mod h1:uYgXzlJ7ZpABp8OJ+exZzJJhRNQ2ASbcXHWsFqH8hp8=
github.com/charmbracelet/bubbletea v1.3.10 h1:otUDHWMMzQSB0Pkc87rm691KZ3SWa4KUlvF9nRvCICw=
github.com/charmbracelet/bubbletea v1.3.10/go.mod h1:ORQfo0fk8U+po9VaNvnV95UPWA1BitP1E0N6xJPlHr4=
github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc h1:4pZI35227imm7yK2bGPcfpFEmuY1gc2YSTShr4iJBfs=
github.com/charmbracelet/colorprofile v0.2.3-0.20250311203215-f60798e515dc/go.mod h1:X4/0JoqgTIPSFcRA/P6INZzIuyqdFY5rm8tb41s9okk=
github.com/charmbracelet/lipgloss v1.1.0 h1:vYXsiLHVkK7fp74RkV7b2kq9+zDLoEU4MZoFqR/noCY=
github.com/charmbracelet/lipgloss v1.1.0/go.mod h1:/6Q8FR2o+kj8rz4Dq0zQc3vYf7X+B0binUUBwA0aL30=
github.com/charmbracelet/x/ansi v0.10.1 h1:rL3Koar5XvX0pHGfovN03f5cxLbCF2YvLeyz7D2jVDQ=
github.com/charmbracelet/x/ansi v0.10.1/go.mod h1:3RQDQ6lDnROptfpWuUVIUG64bD2g2BgntdxH0Ya5TeE=
github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd h1:vy0GVL4jeHEwG5YOXDmi86oYw2yuYUGqz6a8sLwg0X8=
github.com/charmbracelet/x/cellbuf v0.0.13-0.20250311204145-2c3ea96c31dd/go.mod h1:xe0nKWGd3eJgtqZRaN9RjMtK7xUYchjzPr7q6kcvCCs=
github.com/charmbracelet/x/term v0.2.1 h1:AQeHeLZ1OqSXhrAWpYUtZyX1T3zVxfpZuEQMIQaGIAQ=
github.com/charmbracelet/x/term v0.2.1/go.mod h1:oQ4enTYFV7QN4m0i9mzHrViD7TQKvNEEkHUMCmsxdUg=
github.com/cpuguy83/go-md2man/v2 v2.0.6/go.mod h1:oOW0eioCTA6cOiMLiUPZOpcVxMig6NIQQ7OS05n1F4g=
github.com/davecgh/go-spew v1.1.0/go.mod h1:J7Y8YcW2NihsgmVo/mv3lAwl/skON4iLHjSsI+c5H38=
github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f h1:Y/CXytFA4m6baUTXGLOoWe4PQhGxaX0KpnayAqC48p4=
github.com/erikgeiser/coninput v0.0.0-20211004153227-1c3628e74d0f/go.mod h1:vw97MGsxSvLiUE2X8qFplwetxpGLQrlU1Q9AUEIzCaM=
github.com/inconshreveable/mousetrap v1.1.0 h1:wN+x4NVGpMsO7ErUn/mUI3vEoE6Jt13X2s0bqwp9tc8=
github.com/inconshreveable/mousetrap v1.1.0/go.mod h1:vpF70FUmC8bwa3OWnCshd2FqLfsEA9PFc4w1p2J65bw=
github.com/lucasb-eyer/go-colorful v1.2.0 h1:1nnpGOrhyZZuNyfu1QjKiUICQ74+3FNCN69Aj6K7nkY=
github.com/lucasb-eyer/go-colorful v1.2.0/go.mod h1:R4dSotOR9KMtayYi1e77YzuveK+i7ruzyGqttikkLy0=
github.com/mattn/go-isatty v0.0.20 h1:xfD0iDuEKnDkl03q4limB+vH+GxLEtL/jb4xVJSWWEY=
github.com/mattn/go-isatty v0.0.20/go.mod h1:W+V8PltTTMOvKvAeJH7IuucS94S2C6jfK/D7dTCTo3Y=
github.com/mattn/go-localereader v0.0.1 h1:ygSAOl7ZXTx4RdPYinUpg6W99U8jWvWi9Ye2JC/oIi4=
github.com/mattn/go-localereader v0.0.1/go.mod h1:8fBrzywKY7BI3czFoHkuzRoWE9C+EiG4R1k4Cjx5p88=
github.com/mattn/go-runewidth v0.0.16 h1:E5ScNMtiwvlvB5paMFdw9p4kSQzbXFikJ5SQO6TULQc=
github.com/mattn/go-runewidth v0.0.16/go.mod h1:Jdepj2loyihRzMpdS35Xk/zdY8IAYHsh153qUoGf23w=
github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6 h1:ZK8zHtRHOkbHy6Mmr5D264iyp3TiX5OmNcI5cIARiQI=
github.com/muesli/ansi v0.0.0-20230316100256-276c6243b2f6/go.mod h1:CJlz5H+gyd6CUWT45Oy4q24RdLyn7Md9Vj2/ldJBSIo=
github.com/muesli/cancelreader v0.2.2 h1:3I4Kt4BQjOR54NavqnDogx/MIoWBFa0StPA8ELUXHmA=
github.com/muesli/cancelreader v0.2.2/go.mod h1:3XuTXfFS2VjM+HTLZY9Ak0l6eUKfijIfMUZ4EgX0QYo=
github.com/muesli/termenv v0.16.0 h1:S5AlUN9dENB57rsbnkPyfdGuWIlkmzJjbFf0Tf5FWUc=
github.com/muesli/termenv v0.16.0/go.mod h1:ZRfOIKPFDYQoDFF4Olj7/QJbW60Ol/kL1pU3VfY/Cnk=
github.com/pmezard/go-difflib v1.0.0/go.mod h1:iKH77koFhYxTK1pcRnkKkqfTogsbg7gZNVY4sRDYZ/4=
github.com/rivo/uniseg v0.2.0/go.mod h1:J6wj4VEh+S6ZtnVlnTBMWIodfgj8LQOQFoIToxlJtxc=
github.com/rivo/uniseg v0.4.7 h1:WUdvkW8uEhrYfLC4ZzdpI2ztxP1I582+49Oc5Mq64VQ=
github.com/rivo/uniseg v0.4.7/go.mod h1:FN3SvrM+Zdj16jyLfmOkMNblXMcoc8DfTHruCPUcx88=
github.com/russross/blackfriday/v2 v2.1.0/go.mod h1:+Rmxgy9KzJVeS9/2gXHxylqXiyQDYRxCVz55jmeOWTM=
github.com/sabhiram/go-gitignore v0.0.0-20210923224102-525f6e181f06 h1:OkMGxebDjyw0ULyrTYWeN0UNCCkmCWfjPnIA2W6oviI=
github.com/sabhiram/go-gitignore v0.0.0-20210923224102-525f6e181f06/go.mod h1:+ePHsJ1keEjQtpvf9HHw0f4ZeJ0TLRsxhunSI2hYJSs=
github.com/spf13/cobra v1.10.2 h1:DMTTonx5m65Ic0GOoRY2c16WCbHxOOw6xxezuLaBpcU=
github.com/spf13/cobra v1.10.2/go.mod h1:7C1pvHqHw5A4vrJfjNwvOdzYu0Gml16OCs2GRiTUUS4=
github.com/spf13/pflag v1.0.9 h1:9exaQaMOCwffKiiiYk6/BndUBv+iRViNW+4lEMi0PvY=
github.com/spf13/pflag v1.0.9/go.mod h1:McXfInJRrz4CZXVZOBLb0bTZqETkiAhM9Iw0y3An2Bg=
github.com/stretchr/objx v0.1.0/go.mod h1:HFkY916IF+rwdDfMAkV7OtwuqBVzrE8GR6GFx+wExME=
github.com/stretchr/testify v1.6.1/go.mod h1:6Fq8oRcR53rry900zMqJjRRixrwX3KX962/h/Wwjteg=
github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e h1:JVG44RsyaB9T2KIHavMF/ppJZNG9ZpyihvCd0w101no=
github.com/xo/terminfo v0.0.0-20220910002029-abceb7e1c41e/go.mod h1:RbqR21r5mrJuqunuUZ/Dhy/avygyECGrLceyNeo4LiM=
go.yaml.in/yaml/v3 v3.0.4/go.mod h1:DhzuOOF2ATzADvBadXxruRBLzYTpT36CKvDb3+aBEFg=
golang.org/x/sys v0.0.0-20210809222454-d867a43fc93e/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
golang.org/x/sys v0.6.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
golang.org/x/sys v0.36.0 h1:KVRy2GtZBrk1cBYA7MKu5bEZFxQk4NIDV6RLVcC8o0k=
golang.org/x/sys v0.36.0/go.mod h1:OgkHotnGiDImocRcuBABYBEXf8A9a87e/uXjp9XT3ks=
golang.org/x/text v0.3.8 h1:nAL+RVCQ9uMn3vJZbV+MRnydTJFPf8qqY42YiA6MrqY=
golang.org/x/text v0.3.8/go.mod h1:E6s5w1FMmriuDzIBO73fBruAKo1PCIq6d2Q6DHfQ8WQ=
gopkg.in/check.v1 v0.0.0-20161208181325-20d25e280405/go.mod h1:Co6ibVJAznAaIkqp8huTwlJQCZ016jof/cbN4VW5Yz0=
gopkg.in/yaml.v3 v3.0.0-20200313102051-9f266ea9e77c/go.mod h1:K4uyk7z7BCEPqu6E+C64Yfv1cQ7kz7rIZviUmN+EgEM=

```

### FILE: pkg/capsule/delta.go
- **Hash:** 77d4655a49713b2724c362f87c5d09526df4f7dcd55dada24a1f2e78c9032aaa
- **Size:** 1036 bytes

```go
package capsule

import (
	"github.com/drakeafk/repolm/pkg/scanner"
)

// Delta represents the difference between a new scan and a previous manifest.
type Delta struct {
	Added    []scanner.FileInfo
	Modified []scanner.FileInfo
	Deleted  []FileMetadata
}

// CalculateDelta compares the current scan results with a previous manifest.
func CalculateDelta(current []scanner.FileInfo, previous *Manifest) *Delta {
	delta := &Delta{}

	if previous == nil {
		delta.Added = current
		return delta
	}

	previousMap := make(map[string]FileMetadata)
	for _, f := range previous.Files {
		previousMap[f.Path] = f
	}

	currentMap := make(map[string]scanner.FileInfo)
	for _, f := range current {
		currentMap[f.Path] = f

		if prev, ok := previousMap[f.Path]; ok {
			if f.Hash != prev.Hash {
				delta.Modified = append(delta.Modified, f)
			}
		} else {
			delta.Added = append(delta.Added, f)
		}
	}

	for path, f := range previousMap {
		if _, ok := currentMap[path]; !ok {
			delta.Deleted = append(delta.Deleted, f)
		}
	}

	return delta
}

```

### FILE: pkg/capsule/manifest.go
- **Hash:** d0cb302b1f83418484178fed199f3b0959451395a00568b25594330c9f28b572
- **Size:** 1923 bytes

```go
package capsule

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ManifestSchemaVersion is the current version of the manifest format.
const ManifestSchemaVersion = 1

// FileMetadata represents metadata for a single file in the manifest.
type FileMetadata struct {
	Path     string `json:"path"`
	Hash     string `json:"hash"`
	Size     int64  `json:"size"`
	Tokens   int64  `json:"tokens"`
	Modified string `json:"modified"`
}

// Manifest represents the state of a project at export time.
type Manifest struct {
	SchemaVersion int            `json:"schema_version"`
	ProjectName   string         `json:"project_name"`
	RootPath      string         `json:"root_path"`
	Timestamp     string         `json:"timestamp"`
	Files         []FileMetadata `json:"files"`
	ToolVersion   string         `json:"tool_version"`
}

// StateManager handles persisting and loading manifests.
type StateManager struct {
	StateDir string
}

// NewStateManager creates a new StateManager for the given project root.
func NewStateManager(projectRoot string) *StateManager {
	return &StateManager{
		StateDir: filepath.Join(projectRoot, ".llm-context"),
	}
}

// SaveManifest persists a manifest to the state directory.
func (s *StateManager) SaveManifest(m *Manifest) error {
	if err := os.MkdirAll(s.StateDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(s.StateDir, "last_manifest.json"), data, 0644)
}

// LoadLastManifest loads the most recent manifest from the state directory.
func (s *StateManager) LoadLastManifest() (*Manifest, error) {
	path := filepath.Join(s.StateDir, "last_manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	return &m, nil
}

```

### FILE: pkg/capsule/renderer.go
- **Hash:** b687c62664ee3e91ef3da47479e19e6ad94d5eb7c3f0887a0b2cba1d9059d82a
- **Size:** 3221 bytes

```go
package capsule

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/drakeafk/repolm/pkg/scanner"
)

// Renderer handles generating the Markdown capsule.
type Renderer struct {
	ProjectRoot string
	ToolVersion string
}

// RenderOptions defines options for rendering a capsule.
type RenderOptions struct {
	Files    []scanner.FileInfo
	Manifest *Manifest
	Delta    *Delta
	IsFull   bool
}

// Render generates the full Markdown content for the capsule.
func (r *Renderer) Render(opts RenderOptions) (string, error) {
	var buf bytes.Buffer

	// 1. Header
	fmt.Fprintf(&buf, "# LLM Context Capsule\n\n")
	fmt.Fprintf(&buf, "- **Project:** %s\n", opts.Manifest.ProjectName)
	fmt.Fprintf(&buf, "- **Timestamp:** %s\n", opts.Manifest.Timestamp)
	mode := "FULL"
	if !opts.IsFull {
		mode = "DELTA"
	}
	fmt.Fprintf(&buf, "- **Mode:** %s\n", mode)
	fmt.Fprintf(&buf, "- **Tool Version:** %s\n\n", r.ToolVersion)

	// 2. Overview / Tree
	fmt.Fprintf(&buf, "## Project Overview\n\n")
	fmt.Fprintf(&buf, "```\n")
	for _, f := range opts.Files {
		fmt.Fprintf(&buf, "%s\n", f.Path)
	}
	fmt.Fprintf(&buf, "```\n\n")

	// 3. Change Summary (if Delta)
	if !opts.IsFull && opts.Delta != nil {
		fmt.Fprintf(&buf, "## Change Summary\n\n")
		if len(opts.Delta.Added) > 0 {
			fmt.Fprintf(&buf, "### Added\n")
			for _, f := range opts.Delta.Added {
				fmt.Fprintf(&buf, "- %s\n", f.Path)
			}
		}
		if len(opts.Delta.Modified) > 0 {
			fmt.Fprintf(&buf, "### Modified\n")
			for _, f := range opts.Delta.Modified {
				fmt.Fprintf(&buf, "- %s\n", f.Path)
			}
		}
		if len(opts.Delta.Deleted) > 0 {
			fmt.Fprintf(&buf, "### Deleted\n")
			for _, f := range opts.Delta.Deleted {
				fmt.Fprintf(&buf, "- %s\n", f.Path)
			}
		}
		fmt.Fprintf(&buf, "\n")
	}

	// 4. File Blocks
	fmt.Fprintf(&buf, "## File Contents\n\n")

	// Sort files by path for determinism
	sort.Slice(opts.Files, func(i, j int) bool {
		return opts.Files[i].Path < opts.Files[j].Path
	})

	for _, f := range opts.Files {
		if f.IsBinary {
			continue
		}

		fmt.Fprintf(&buf, "### FILE: %s\n", f.Path)
		fmt.Fprintf(&buf, "- **Hash:** %s\n", f.Hash)
		fmt.Fprintf(&buf, "- **Size:** %d bytes\n", f.Size)

		content, err := os.ReadFile(filepath.Join(r.ProjectRoot, f.Path))
		if err != nil {
			fmt.Fprintf(&buf, "\n> [!ERROR]\n> Could not read file content: %v\n\n", err)
			continue
		}

		lang := getLanguage(f.Path)
		fmt.Fprintf(&buf, "\n```%s\n%s\n```\n\n", lang, string(content))
	}

	// 5. Manifest
	fmt.Fprintf(&buf, "## Manifest\n\n")
	fmt.Fprintf(&buf, "<!-- MANIFEST_START -->\n")
	manifestData, err := json.MarshalIndent(opts.Manifest, "", "  ")
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&buf, "```json\n%s\n```\n", string(manifestData))
	fmt.Fprintf(&buf, "<!-- MANIFEST_END -->\n")

	return buf.String(), nil
}

func getLanguage(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".go":
		return "go"
	case ".js":
		return "javascript"
	case ".ts":
		return "typescript"
	case ".py":
		return "python"
	case ".md":
		return "markdown"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".html":
		return "html"
	case ".css":
		return "css"
	default:
		return ""
	}
}

```

### FILE: pkg/safety/secrets.go
- **Hash:** 5d7ae8cec72a56ed1cb8799811a2e69e7476fad31316189cc00f0db2133b812b
- **Size:** 2616 bytes

```go
package safety

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SecretType indicates the type of secret detected.
type SecretType int

const (
	SecretNone SecretType = iota
	SecretFilename
	SecretContent
)

// DetectionResult holds information about a detected secret.
type DetectionResult struct {
	Path        string
	Type        SecretType
	Evidence    string
	IsSuspected bool
}

// SecretDetector handles scanning for sensitive information.
type SecretDetector struct {
	FilenamePatterns []string
	ContentPatterns  []*regexp.Regexp
}

// NewSecretDetector creates a new SecretDetector with default patterns.
func NewSecretDetector() *SecretDetector {
	return &SecretDetector{
		FilenamePatterns: []string{
			".env", ".env.*", "*.pem", "*.key", "id_rsa*", "credentials*", "secret*", "*.p12", "*.pfx",
		},
		ContentPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)api[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`),
			regexp.MustCompile(`(?i)secret[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`),
			regexp.MustCompile(`(?i)passwd[:=]\s*['"]?[a-z0-9]{8,}['"]?`),
			regexp.MustCompile(`(?i)password[:=]\s*['"]?[a-z0-9]{8,}['"]?`),
			regexp.MustCompile(`(?m)^-----BEGIN [A-Z ]+ PRIVATE KEY-----`),
			regexp.MustCompile(`(?i)aws[_-]?access[_-]?key[_-]?id[:=]\s*['"]?[A-Z0-9]{20}['"]?`),
			regexp.MustCompile(`(?i)aws[_-]?secret[_-]?access[_-]?key[:=]\s*['"]?[A-Z0-9/+=]{40}['"]?`),
		},
	}
}

// ScanFile checks a file for potential secrets.
func (d *SecretDetector) ScanFile(path string) (DetectionResult, error) {
	filename := filepath.Base(path)

	// 1. Filename heuristics
	for _, pattern := range d.FilenamePatterns {
		matched, _ := filepath.Match(pattern, filename)
		if matched || strings.Contains(strings.ToLower(filename), "secret") {
			return DetectionResult{
				Path:        path,
				Type:        SecretFilename,
				Evidence:    "Filename matches sensitive pattern: " + pattern,
				IsSuspected: true,
			}, nil
		}
	}

	// 2. Content heuristics
	f, err := os.Open(path)
	if err != nil {
		return DetectionResult{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Limit scan to first 1000 lines or so for performance
	lineNum := 0
	for scanner.Scan() && lineNum < 1000 {
		lineNum++
		line := scanner.Text()
		for _, re := range d.ContentPatterns {
			if re.MatchString(line) {
				return DetectionResult{
					Path:        path,
					Type:        SecretContent,
					Evidence:    "Content matches regex on line " + string(rune(lineNum)),
					IsSuspected: true,
				}, nil
			}
		}
	}

	return DetectionResult{Path: path, Type: SecretNone, IsSuspected: false}, nil
}

```

### FILE: pkg/scanner/ignore.go
- **Hash:** b91343fb0692784d41d701dd51657b3a563fc34a8cfaeba6a065bea1a0e08ae1
- **Size:** 1901 bytes

```go
package scanner

import (
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// PresetIgnoreRule implements built-in ignore presets.
type PresetIgnoreRule struct {
	Patterns []string
}

// NewPresetIgnoreRule creates a new PresetIgnoreRule with default presets.
func NewPresetIgnoreRule() *PresetIgnoreRule {
	return &PresetIgnoreRule{
		Patterns: []string{
			".git/",
			"node_modules/",
			".env",
			".env.*",
			"vendor/",
			"bin/",
			"obj/",
			"target/",
			".next/",
			".cache/",
			"dist/",
			"build/",
			"coverage/",
			"*.log",
			"*.tmp",
			".DS_Store",
		},
	}
}

// IsIgnored checks if a path matches any of the preset patterns.
func (r *PresetIgnoreRule) IsIgnored(path string, isDir bool) bool {
	for _, pattern := range r.Patterns {
		// Handle directory-only patterns (ending in /)
		if strings.HasSuffix(pattern, "/") {
			dirPattern := strings.TrimSuffix(pattern, "/")
			if strings.EqualFold(path, dirPattern) || strings.HasPrefix(path, dirPattern+string(filepath.Separator)) {
				return true
			}
			continue
		}

		// Handle exact matches and simple globs
		matched, _ := filepath.Match(pattern, filepath.Base(path))
		if matched {
			return true
		}

		// Handle full path matches for things like .env
		if strings.EqualFold(path, pattern) {
			return true
		}
	}
	return false
}

// GitIgnoreRule implements parsing and checking against .gitignore files.
type GitIgnoreRule struct {
	ignore *ignore.GitIgnore
}

// NewGitIgnoreRule creates a new GitIgnoreRule by parsing the given paths.
func NewGitIgnoreRule(root string) (*GitIgnoreRule, error) {
	gi, err := ignore.CompileIgnoreFile(filepath.Join(root, ".gitignore"))
	if err != nil {
		return nil, err
	}
	return &GitIgnoreRule{ignore: gi}, nil
}

func (r *GitIgnoreRule) IsIgnored(path string, isDir bool) bool {
	if r.ignore == nil {
		return false
	}
	return r.ignore.MatchesPath(path)
}

```

### FILE: pkg/scanner/metadata.go
- **Hash:** 5b9c7cdc3717067d20e97cb75ad3ba3cc5c7703752b9f26a8f223b6a7e961697
- **Size:** 954 bytes

```go
package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// CalculateHash computes the SHA-256 hash of a file.
func CalculateHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// EstimateTokens provides a simple heuristic for token counts (bytes / 4).
func EstimateTokens(bytes int64) int64 {
	return bytes / 4
}

// IsBinary detects if a file is binary by checking for null bytes in the first 1024 bytes.
func IsBinary(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buffer := make([]byte, 1024)
	n, err := f.Read(buffer)
	if err != nil && err != io.EOF {
		return false, err
	}

	for i := 0; i < n; i++ {
		if buffer[i] == 0 {
			return true, nil
		}
	}

	return false, nil
}

```

### FILE: pkg/scanner/scanner.go
- **Hash:** f5185a4930a80091cd5591ad0310eac25099e1d3fffdac71b006dff8f2d26782
- **Size:** 2011 bytes

```go
package scanner

import (
	"os"
	"path/filepath"
)

// FileInfo represents a file discovered during scanning.
type FileInfo struct {
	Path     string
	Size     int64
	Mode     os.FileMode
	IsDir    bool
	IsBinary bool
	Hash     string
	Tokens   int64
}

// IgnoreRule interface for different ignore implementations (.gitignore, presets, etc.)
type IgnoreRule interface {
	IsIgnored(path string, isDir bool) bool
}

// Scanner handles filesystem traversal and filtering.
type Scanner struct {
	Root        string
	IgnoreRules []IgnoreRule
}

// NewScanner creates a new Scanner instance.
func NewScanner(root string) *Scanner {
	return &Scanner{
		Root: root,
	}
}

// AddIgnoreRule adds an ignore rule to the scanner.
func (s *Scanner) AddIgnoreRule(rule IgnoreRule) {
	s.IgnoreRules = append(s.IgnoreRules, rule)
}

// Scan traverses the root directory and returns a list of FileInfo.
func (s *Scanner) Scan() ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(s.Root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(s.Root, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		ignored := false
		for _, rule := range s.IgnoreRules {
			if rule.IsIgnored(relPath, info.IsDir()) {
				ignored = true
				break
			}
		}

		if ignored {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !info.IsDir() {
			fullPath := filepath.Join(s.Root, relPath)

			isBinary, err := IsBinary(fullPath)
			if err != nil {
				return err
			}

			hash := ""
			tokens := int64(0)
			if !isBinary {
				hash, err = CalculateHash(fullPath)
				if err != nil {
					return err
				}
				tokens = EstimateTokens(info.Size())
			}

			files = append(files, FileInfo{
				Path:     relPath,
				Size:     info.Size(),
				Mode:     info.Mode(),
				IsDir:    false,
				IsBinary: isBinary,
				Hash:     hash,
				Tokens:   tokens,
			})
		}

		return nil
	})

	return files, err
}

```

### FILE: pkg/tui/tui.go
- **Hash:** 20aa0f004a5a2da3ab780bac2c40438c8b57ef03bb83445558003f58be53ae48
- **Size:** 2416 bytes

```go
package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/drakeafk/repolm/pkg/scanner"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	itemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Foreground(lipgloss.Color("#7D56F4"))

	statsStyle = lipgloss.NewStyle().
			MarginTop(1).
			Border(lipgloss.NormalBorder()).
			Padding(0, 1)
)

type Model struct {
	Files       []scanner.FileInfo
	Cursor      int
	Selected    map[string]bool
	ProjectName string
}

func NewModel(projectName string, files []scanner.FileInfo) Model {
	selected := make(map[string]bool)
	for _, f := range files {
		selected[f.Path] = true // Default all to selected
	}
	return Model{
		Files:       files,
		Selected:    selected,
		ProjectName: projectName,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit

		case "up", "k":
			if m.Cursor > 0 {
				m.Cursor--
			}

		case "down", "j":
			if m.Cursor < len(m.Files)-1 {
				m.Cursor++
			}

		case " ":
			path := m.Files[m.Cursor].Path
			m.Selected[path] = !m.Selected[path]

		case "enter":
			// TODO: Trigger export
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m Model) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render(fmt.Sprintf(" RepoLM: %s ", m.ProjectName)) + "\n\n")

	for i, file := range m.Files {
		cursor := " "
		if m.Cursor == i {
			cursor = ">"
		}

		checked := "[ ]"
		if m.Selected[file.Path] {
			checked = "[x]"
		}

		line := fmt.Sprintf("%s %s %s", cursor, checked, file.Path)
		if m.Cursor == i {
			s.WriteString(selectedItemStyle.Render(line) + "\n")
		} else {
			s.WriteString(itemStyle.Render(line) + "\n")
		}
	}

	// Stats
	totalSelected := 0
	totalTokens := int64(0)
	for _, f := range m.Files {
		if m.Selected[f.Path] {
			totalSelected++
			totalTokens += f.Tokens
		}
	}

	stats := fmt.Sprintf("Files: %d/%d | Tokens: %d | Press 'q' to quit, 'space' to toggle, 'enter' to export",
		totalSelected, len(m.Files), totalTokens)
	s.WriteString(statsStyle.Render(stats))

	return s.String()
}

```

## Manifest

<!-- MANIFEST_START -->
```json
{
  "schema_version": 1,
  "project_name": "Project Context",
  "root_path": "/Users/drake/code/repolm/repolm-cli",
  "timestamp": "2026-03-06T20:40:44-05:00",
  "files": [
    {
      "path": ".gitignore",
      "hash": "59338bab3e1f48b18c02e4689a33476c93cea48600a3a556527af9164c56e756",
      "size": 145,
      "tokens": 36,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "LICENSE",
      "hash": "9de1068b1f54ac983ca9ebd5bd4b241fe97815b46ca6b3904bb2af13a36b440f",
      "size": 1062,
      "tokens": 265,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "README.md",
      "hash": "476c16964a7b987f2c27df55867b04efb8a6056a06795485e8111a9e83126a18",
      "size": 1726,
      "tokens": 431,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "cmd/repolm/main.go",
      "hash": "6e2d51d215cfabc29c8be82ea6a6f5bcf5c7eb41863f7a3101291359e1582b8b",
      "size": 3203,
      "tokens": 800,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "go.mod",
      "hash": "b9fdfc7b63886087df68b8f9907ac747d50b20c4c9cf1e976bf515b65408b757",
      "size": 1373,
      "tokens": 343,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "go.sum",
      "hash": "a7f91b6dcac67df38d9a364697eb649afca7c8b5845d36d0f519a4e7684f58f9",
      "size": 5518,
      "tokens": 1379,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/capsule/delta.go",
      "hash": "77d4655a49713b2724c362f87c5d09526df4f7dcd55dada24a1f2e78c9032aaa",
      "size": 1036,
      "tokens": 259,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/capsule/manifest.go",
      "hash": "d0cb302b1f83418484178fed199f3b0959451395a00568b25594330c9f28b572",
      "size": 1923,
      "tokens": 480,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/capsule/renderer.go",
      "hash": "b687c62664ee3e91ef3da47479e19e6ad94d5eb7c3f0887a0b2cba1d9059d82a",
      "size": 3221,
      "tokens": 805,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/safety/secrets.go",
      "hash": "5d7ae8cec72a56ed1cb8799811a2e69e7476fad31316189cc00f0db2133b812b",
      "size": 2616,
      "tokens": 654,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/scanner/ignore.go",
      "hash": "b91343fb0692784d41d701dd51657b3a563fc34a8cfaeba6a065bea1a0e08ae1",
      "size": 1901,
      "tokens": 475,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/scanner/metadata.go",
      "hash": "5b9c7cdc3717067d20e97cb75ad3ba3cc5c7703752b9f26a8f223b6a7e961697",
      "size": 954,
      "tokens": 238,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/scanner/scanner.go",
      "hash": "f5185a4930a80091cd5591ad0310eac25099e1d3fffdac71b006dff8f2d26782",
      "size": 2011,
      "tokens": 502,
      "modified": "2026-03-07T01:40:44Z"
    },
    {
      "path": "pkg/tui/tui.go",
      "hash": "20aa0f004a5a2da3ab780bac2c40438c8b57ef03bb83445558003f58be53ae48",
      "size": 2416,
      "tokens": 604,
      "modified": "2026-03-07T01:40:44Z"
    }
  ],
  "tool_version": "v0.1.0"
}
```
<!-- MANIFEST_END -->
