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
