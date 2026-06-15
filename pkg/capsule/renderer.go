package capsule

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/drakeafk/repolm/pkg/safety"
	"github.com/drakeafk/repolm/pkg/scanner"
)

// Renderer handles generating the Markdown capsule.
type Renderer struct {
	ProjectRoot string
	ToolVersion string
}

// RenderOptions defines options for rendering a capsule.
type RenderOptions struct {
	Files          []scanner.FileInfo
	RenderedFiles  []scanner.FileInfo
	Manifest       *Manifest
	Delta          *Delta
	Mode           string
	IsFull         bool
	Omitted        []scanner.OmittedFile
	SafetyFindings []safety.DetectionResult
	Source         string
}

// RenderString generates Markdown content for tests and small callers.
func (r *Renderer) RenderString(opts RenderOptions) (string, error) {
	var buf bytes.Buffer
	if err := r.Render(&buf, opts); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Render streams the Markdown capsule to w.
func (r *Renderer) Render(w io.Writer, opts RenderOptions) error {
	files := append([]scanner.FileInfo(nil), opts.Files...)
	rendered := append([]scanner.FileInfo(nil), opts.RenderedFiles...)
	sortFiles(files)
	sortFiles(rendered)

	mode := opts.Mode
	if mode == "" {
		mode = "full"
	}

	fmt.Fprintln(w, "# LLM Context Capsule")
	fmt.Fprintln(w)
	fmt.Fprintf(w, "- **Project:** %s\n", opts.Manifest.ProjectName)
	fmt.Fprintf(w, "- **Timestamp:** %s\n", opts.Manifest.Timestamp)
	fmt.Fprintf(w, "- **Mode:** %s\n", strings.ToUpper(mode))
	fmt.Fprintf(w, "- **Scan Source:** %s\n", opts.Source)
	fmt.Fprintf(w, "- **Tool Version:** %s\n", r.ToolVersion)
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Usage Note")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Use this as repository context. Prefer the files and hashes below over assumptions, and ask for omitted files when they matter.")
	fmt.Fprintln(w)

	fmt.Fprintln(w, "## Repository Tree")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "```")
	for _, f := range files {
		fmt.Fprintln(w, f.Path)
	}
	fmt.Fprintln(w, "```")
	fmt.Fprintln(w)

	if opts.Delta != nil {
		renderDelta(w, opts.Delta, opts.IsFull)
	}

	renderOmitted(w, opts.Omitted)
	renderSafety(w, opts.SafetyFindings)

	fmt.Fprintln(w, "## File Contents")
	fmt.Fprintln(w)
	if len(rendered) == 0 {
		fmt.Fprintln(w, "_No file contents selected for this capsule._")
		fmt.Fprintln(w)
	}
	for _, f := range rendered {
		if err := r.renderFile(w, f); err != nil {
			return err
		}
	}

	fmt.Fprintln(w, "## Manifest")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "<!-- MANIFEST_START -->")
	manifestData, err := json.MarshalIndent(opts.Manifest, "", "  ")
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "```json\n%s\n```\n", string(manifestData))
	fmt.Fprintln(w, "<!-- MANIFEST_END -->")

	return nil
}

func renderDelta(w io.Writer, delta *Delta, isFull bool) {
	title := "Change Summary"
	if isFull {
		title = "Initial Snapshot"
	}
	fmt.Fprintf(w, "## %s\n\n", title)
	fmt.Fprintf(w, "- Added: %d\n", len(delta.Added))
	fmt.Fprintf(w, "- Modified: %d\n", len(delta.Modified))
	fmt.Fprintf(w, "- Deleted: %d\n\n", len(delta.Deleted))

	if !isFull {
		renderDeltaList(w, "Added", delta.Added)
		renderDeltaList(w, "Modified", delta.Modified)
		if len(delta.Deleted) > 0 {
			fmt.Fprintln(w, "### Deleted")
			for _, f := range delta.Deleted {
				fmt.Fprintf(w, "- %s\n", f.Path)
			}
			fmt.Fprintln(w)
		}
	}
}

func renderDeltaList(w io.Writer, title string, files []scanner.FileInfo) {
	if len(files) == 0 {
		return
	}
	sortFiles(files)
	fmt.Fprintf(w, "### %s\n", title)
	for _, f := range files {
		fmt.Fprintf(w, "- %s\n", f.Path)
	}
	fmt.Fprintln(w)
}

func renderOmitted(w io.Writer, omitted []scanner.OmittedFile) {
	if len(omitted) == 0 {
		return
	}
	sort.Slice(omitted, func(i, j int) bool {
		if omitted[i].Path == omitted[j].Path {
			return omitted[i].Reason < omitted[j].Reason
		}
		return omitted[i].Path < omitted[j].Path
	})
	fmt.Fprintln(w, "## Omitted Files")
	fmt.Fprintln(w)
	for _, item := range omitted {
		if item.Detail == "" {
			fmt.Fprintf(w, "- `%s` - %s\n", item.Path, item.Reason)
		} else {
			fmt.Fprintf(w, "- `%s` - %s (%s)\n", item.Path, item.Reason, item.Detail)
		}
	}
	fmt.Fprintln(w)
}

func renderSafety(w io.Writer, findings []safety.DetectionResult) {
	if len(findings) == 0 {
		return
	}
	sort.Slice(findings, func(i, j int) bool {
		return findings[i].Path < findings[j].Path
	})
	fmt.Fprintln(w, "## Safety Audit")
	fmt.Fprintln(w)
	for _, finding := range findings {
		status := "blocked"
		if finding.Allowed {
			status = "allowed"
		}
		fmt.Fprintf(w, "- `%s` - %s by `%s`\n", finding.Path, status, finding.RuleID)
	}
	fmt.Fprintln(w)
}

func (r *Renderer) renderFile(w io.Writer, f scanner.FileInfo) error {
	content, err := os.ReadFile(filepath.Join(r.ProjectRoot, filepath.FromSlash(f.Path)))
	if err != nil {
		return err
	}

	lang := f.Language
	if lang == "" {
		lang = scanner.Language(f.Path)
	}
	fence := FenceFor(content)

	fmt.Fprintf(w, "### FILE: %s\n\n", f.Path)
	fmt.Fprintf(w, "- **SHA-256:** %s\n", f.Hash)
	fmt.Fprintf(w, "- **Size:** %d bytes\n", f.Size)
	fmt.Fprintf(w, "- **Tokens:** %d\n", f.Tokens)
	fmt.Fprintln(w)
	if lang == "" {
		fmt.Fprintf(w, "%s\n%s\n%s\n\n", fence, string(content), fence)
	} else {
		fmt.Fprintf(w, "%s%s\n%s\n%s\n\n", fence, lang, string(content), fence)
	}
	return nil
}

// FenceFor returns a Markdown code fence that cannot be closed by content.
func FenceFor(content []byte) string {
	maxRun := 0
	run := 0
	for _, b := range content {
		if b == '`' {
			run++
			if run > maxRun {
				maxRun = run
			}
			continue
		}
		run = 0
	}
	if maxRun < 3 {
		maxRun = 2
	}
	return strings.Repeat("`", maxRun+1)
}

func sortFiles(files []scanner.FileInfo) {
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
}
