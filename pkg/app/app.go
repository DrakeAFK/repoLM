package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/drakeafk/repolm/pkg/capsule"
	"github.com/drakeafk/repolm/pkg/config"
	"github.com/drakeafk/repolm/pkg/patterns"
	"github.com/drakeafk/repolm/pkg/safety"
	"github.com/drakeafk/repolm/pkg/scanner"
)

const ToolVersion = "v0.2.0"

type Options struct {
	Root                  string   `json:"root"`
	Output                string   `json:"output"`
	Mode                  string   `json:"mode"`
	ConfigPath            string   `json:"config_path,omitempty"`
	Include               []string `json:"include"`
	Exclude               []string `json:"exclude"`
	Pin                   []string `json:"pin"`
	Deprioritize          []string `json:"deprioritize"`
	MaxFileBytes          int64    `json:"max_file_bytes"`
	MaxTokens             int64    `json:"max_tokens"`
	Interactive           bool     `json:"interactive"`
	DryRun                bool     `json:"dry_run"`
	JSON                  bool     `json:"json"`
	AllowSecret           []string `json:"allow_secret"`
	UnsafeAllowAllSecrets bool     `json:"unsafe_allow_all_secrets"`
	SafetyMode            string   `json:"safety_mode"`
}

type Result struct {
	Root           string                   `json:"root"`
	Source         string                   `json:"source"`
	Output         string                   `json:"output,omitempty"`
	Mode           string                   `json:"mode"`
	RenderMode     string                   `json:"render_mode,omitempty"`
	Files          []scanner.FileInfo       `json:"files"`
	RenderedFiles  []scanner.FileInfo       `json:"rendered_files,omitempty"`
	Omitted        []scanner.OmittedFile    `json:"omitted"`
	SafetyFindings []safety.DetectionResult `json:"safety_findings"`
	Delta          *capsule.Delta           `json:"delta,omitempty"`
	Manifest       *capsule.Manifest        `json:"manifest,omitempty"`
	SelectedFiles  int                      `json:"selected_files"`
	RenderedCount  int                      `json:"rendered_count"`
	TotalTokens    int64                    `json:"total_tokens"`
	Wrote          bool                     `json:"wrote"`
}

func DefaultOptions(root string) Options {
	return Options{
		Root:         root,
		Output:       config.DefaultOutput,
		Mode:         config.DefaultMode,
		MaxFileBytes: config.DefaultMaxFileBytes,
		MaxTokens:    0,
		SafetyMode:   config.DefaultSafetyMode,
	}
}

func ApplyConfig(opts *Options, cfg *config.File) {
	if cfg == nil {
		return
	}
	if cfg.Output != "" {
		opts.Output = cfg.Output
	}
	if cfg.Mode != "" {
		opts.Mode = cfg.Mode
	}
	if cfg.MaxFileBytes != nil {
		opts.MaxFileBytes = *cfg.MaxFileBytes
	}
	if cfg.MaxTokens != nil {
		opts.MaxTokens = *cfg.MaxTokens
	}
	if len(cfg.Include) > 0 {
		opts.Include = append([]string(nil), cfg.Include...)
	}
	if len(cfg.Exclude) > 0 {
		opts.Exclude = append([]string(nil), cfg.Exclude...)
	}
	if len(cfg.Pin) > 0 {
		opts.Pin = append([]string(nil), cfg.Pin...)
	}
	if len(cfg.Deprioritize) > 0 {
		opts.Deprioritize = append([]string(nil), cfg.Deprioritize...)
	}
	if cfg.Safety != nil {
		if cfg.Safety.Secrets != "" {
			opts.SafetyMode = cfg.Safety.Secrets
		}
		if len(cfg.Safety.Allow) > 0 {
			opts.AllowSecret = append([]string(nil), cfg.Safety.Allow...)
		}
	}
}

func ValidateOptions(opts Options) error {
	switch opts.Mode {
	case "auto", "full", "delta":
	default:
		return fmt.Errorf("invalid mode %q: expected auto, full, or delta", opts.Mode)
	}

	switch opts.SafetyMode {
	case "block", "warn", "off":
	default:
		return fmt.Errorf("invalid safety.secrets %q: expected block, warn, or off", opts.SafetyMode)
	}

	if opts.MaxFileBytes < 0 {
		return errors.New("max_file_bytes must be >= 0")
	}
	if opts.MaxTokens < 0 {
		return errors.New("max_tokens must be >= 0")
	}
	return nil
}

func BuildPlan(opts Options) (*Result, error) {
	if err := ValidateOptions(opts); err != nil {
		return nil, err
	}

	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}
	opts.Root = root

	scan, err := scanner.ScanWithOptions(scanner.Options{
		Root:         root,
		Include:      opts.Include,
		Exclude:      opts.Exclude,
		MaxFileBytes: opts.MaxFileBytes,
		UseGit:       true,
	})
	if err != nil {
		return nil, err
	}

	result := &Result{
		Root:    root,
		Source:  scan.Source,
		Output:  resolveOutput(root, opts.Output),
		Mode:    opts.Mode,
		Omitted: append([]scanner.OmittedFile(nil), scan.Omitted...),
	}

	files, findings, omitted := applySafety(root, scan.Files, opts)
	result.SafetyFindings = findings
	result.Omitted = append(result.Omitted, omitted...)

	files = applySelectionReasons(files, opts)
	files, budgetOmitted := applyTokenBudget(files, opts.MaxTokens)
	result.Omitted = append(result.Omitted, budgetOmitted...)
	sortFiles(files)
	sortOmitted(result.Omitted)
	sortFindings(result.SafetyFindings)

	result.Files = files
	result.SelectedFiles = len(files)
	for _, f := range files {
		result.TotalTokens += f.Tokens
	}

	return result, nil
}

func Generate(opts Options) (*Result, error) {
	result, err := BuildPlan(opts)
	if err != nil {
		return nil, err
	}
	if err := Finalize(opts, result); err != nil {
		return nil, err
	}
	if opts.DryRun {
		return result, nil
	}
	if err := WriteResult(opts, result); err != nil {
		return nil, err
	}
	if err := SaveState(result); err != nil {
		return nil, err
	}
	result.Wrote = true
	return result, nil
}

func SaveState(result *Result) error {
	return capsule.NewStateManager(result.Root).SaveManifest(result.Manifest)
}

func Finalize(opts Options, result *Result) error {
	if err := ValidateOptions(opts); err != nil {
		return err
	}
	result.Output = resolveOutput(result.Root, opts.Output)

	state := capsule.NewStateManager(result.Root)
	lastManifest, err := state.LoadLastManifest()
	if err != nil {
		return err
	}

	renderMode := opts.Mode
	if renderMode == "auto" {
		if lastManifest == nil {
			renderMode = "full"
		} else {
			renderMode = "delta"
		}
	}

	manifest := buildManifest(result.Root, renderMode, result.Files)
	delta := capsule.CalculateDelta(result.Files, lastManifest)

	rendered := result.Files
	isFull := renderMode == "full"
	if renderMode == "delta" {
		rendered = append([]scanner.FileInfo(nil), delta.Added...)
		rendered = append(rendered, delta.Modified...)
	}
	sortFiles(rendered)

	result.RenderMode = renderMode
	result.RenderedFiles = rendered
	result.RenderedCount = len(rendered)
	result.Manifest = manifest
	result.Delta = delta
	result.Mode = opts.Mode

	_ = isFull
	return nil
}

func WriteResult(opts Options, result *Result) error {
	output := resolveOutput(result.Root, opts.Output)
	renderer := &capsule.Renderer{
		ProjectRoot: result.Root,
		ToolVersion: ToolVersion,
	}

	return WriteAtomic(output, func(w io.Writer) error {
		return renderer.Render(w, capsule.RenderOptions{
			Files:          result.Files,
			RenderedFiles:  result.RenderedFiles,
			Manifest:       result.Manifest,
			Delta:          result.Delta,
			Mode:           result.RenderMode,
			IsFull:         result.RenderMode == "full",
			Omitted:        result.Omitted,
			SafetyFindings: result.SafetyFindings,
			Source:         result.Source,
		})
	})
}

func WriteAtomic(path string, render func(io.Writer) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	closed := false
	defer func() {
		if !closed {
			_ = tmp.Close()
		}
		_ = os.Remove(tmpPath)
	}()

	if err := render(tmp); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	closed = true

	return os.Rename(tmpPath, path)
}

func (r *Result) ApplySelection(selected map[string]bool) {
	if selected == nil {
		return
	}
	files := make([]scanner.FileInfo, 0, len(r.Files))
	var tokens int64
	for _, f := range r.Files {
		if selected[f.Path] {
			files = append(files, f)
			tokens += f.Tokens
		}
	}
	sortFiles(files)
	r.Files = files
	r.SelectedFiles = len(files)
	r.TotalTokens = tokens
}

func (r *Result) JSONBytes() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}

func Summary(result *Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "repoLM %s\n", result.RenderMode)
	fmt.Fprintf(&b, "root: %s\n", result.Root)
	if result.Output != "" {
		fmt.Fprintf(&b, "output: %s\n", result.Output)
	}
	fmt.Fprintf(&b, "scan: %s\n", result.Source)
	fmt.Fprintf(&b, "selected: %d files, %d estimated tokens\n", result.SelectedFiles, result.TotalTokens)
	fmt.Fprintf(&b, "rendered: %d files\n", result.RenderedCount)
	if len(result.Omitted) > 0 {
		fmt.Fprintf(&b, "omitted: %d files\n", len(result.Omitted))
	}
	if len(result.SafetyFindings) > 0 {
		fmt.Fprintf(&b, "safety findings: %d\n", len(result.SafetyFindings))
	}
	if result.Wrote {
		fmt.Fprintf(&b, "wrote: %s\n", result.Output)
	}
	return b.String()
}

func buildManifest(root, mode string, files []scanner.FileInfo) *capsule.Manifest {
	metadata := make([]capsule.FileMetadata, 0, len(files))
	for _, f := range files {
		metadata = append(metadata, capsule.FileMetadata{
			Path:            f.Path,
			SHA256:          f.Hash,
			SizeBytes:       f.Size,
			MTimeUnix:       f.ModTimeUnix,
			TokensEstimate:  f.Tokens,
			Language:        f.Language,
			SelectionReason: f.SelectionReason,
		})
	}

	sort.Slice(metadata, func(i, j int) bool {
		return metadata[i].Path < metadata[j].Path
	})

	return &capsule.Manifest{
		SchemaVersion: capsule.ManifestSchemaVersion,
		ProjectName:   filepath.Base(root),
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		Mode:          mode,
		Files:         metadata,
		ToolVersion:   ToolVersion,
	}
}

func applySafety(root string, files []scanner.FileInfo, opts Options) ([]scanner.FileInfo, []safety.DetectionResult, []scanner.OmittedFile) {
	if opts.SafetyMode == "off" {
		return files, nil, nil
	}

	detector := safety.NewSecretDetector()
	kept := make([]scanner.FileInfo, 0, len(files))
	findings := []safety.DetectionResult{}
	omitted := []scanner.OmittedFile{}

	for _, f := range files {
		fullPath := filepath.Join(root, filepath.FromSlash(f.Path))
		finding, err := detector.ScanFile(fullPath)
		if err != nil {
			omitted = append(omitted, scanner.OmittedFile{
				Path:   f.Path,
				Reason: "safety_scan_failed",
				Detail: err.Error(),
			})
			continue
		}
		if !finding.IsSuspected {
			kept = append(kept, f)
			continue
		}

		allowed := opts.UnsafeAllowAllSecrets || patterns.MatchAny(opts.AllowSecret, f.Path)
		finding.Path = f.Path
		finding.Allowed = allowed
		findings = append(findings, finding)
		if opts.SafetyMode == "block" && !allowed {
			omitted = append(omitted, scanner.OmittedFile{
				Path:   f.Path,
				Reason: "secret",
				Detail: finding.RuleID,
			})
			continue
		}
		if allowed {
			f.SelectionReason = "allowed_secret"
		}
		kept = append(kept, f)
	}

	return kept, findings, omitted
}

func applySelectionReasons(files []scanner.FileInfo, opts Options) []scanner.FileInfo {
	for i := range files {
		switch {
		case patterns.MatchAny(opts.Pin, files[i].Path):
			files[i].SelectionReason = "pinned"
		case len(opts.Include) > 0 && patterns.MatchAny(opts.Include, files[i].Path):
			files[i].SelectionReason = "included"
		case patterns.MatchAny(opts.Deprioritize, files[i].Path):
			files[i].SelectionReason = "deprioritized"
		case files[i].SelectionReason == "":
			files[i].SelectionReason = "default"
		}
	}
	return files
}

func applyTokenBudget(files []scanner.FileInfo, maxTokens int64) ([]scanner.FileInfo, []scanner.OmittedFile) {
	if maxTokens == 0 {
		return files, nil
	}

	ordered := append([]scanner.FileInfo(nil), files...)
	sort.SliceStable(ordered, func(i, j int) bool {
		ip := priority(ordered[i])
		jp := priority(ordered[j])
		if ip == jp {
			return ordered[i].Path < ordered[j].Path
		}
		return ip < jp
	})

	kept := make([]scanner.FileInfo, 0, len(files))
	omitted := []scanner.OmittedFile{}
	var tokens int64
	for _, f := range ordered {
		if f.SelectionReason != "pinned" && tokens+f.Tokens > maxTokens {
			omitted = append(omitted, scanner.OmittedFile{
				Path:   f.Path,
				Reason: "token_budget",
				Detail: "file would exceed max_tokens",
			})
			continue
		}
		kept = append(kept, f)
		tokens += f.Tokens
	}
	return kept, omitted
}

func priority(f scanner.FileInfo) int {
	switch f.SelectionReason {
	case "pinned":
		return 0
	case "deprioritized":
		return 2
	default:
		return 1
	}
}

func resolveOutput(root, output string) string {
	if output == "" {
		output = config.DefaultOutput
	}
	if filepath.IsAbs(output) {
		return output
	}
	return filepath.Join(root, output)
}

func sortFiles(files []scanner.FileInfo) {
	sort.Slice(files, func(i, j int) bool {
		return files[i].Path < files[j].Path
	})
}

func sortOmitted(omitted []scanner.OmittedFile) {
	sort.Slice(omitted, func(i, j int) bool {
		if omitted[i].Path == omitted[j].Path {
			return omitted[i].Reason < omitted[j].Reason
		}
		return omitted[i].Path < omitted[j].Path
	})
}

func sortFindings(findings []safety.DetectionResult) {
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].Path == findings[j].Path {
			return findings[i].RuleID < findings[j].RuleID
		}
		return findings[i].Path < findings[j].Path
	})
}
