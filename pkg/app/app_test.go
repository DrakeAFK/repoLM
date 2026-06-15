package app

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/drakeafk/repolm/pkg/config"
)

func TestApplyConfig(t *testing.T) {
	maxBytes := int64(12)
	maxTokens := int64(99)
	opts := DefaultOptions("/repo")

	ApplyConfig(&opts, &config.File{
		Output:       "ctx.md",
		Mode:         "delta",
		MaxFileBytes: &maxBytes,
		MaxTokens:    &maxTokens,
		Include:      []string{"**/*.go"},
		Exclude:      []string{"vendor/"},
		Pin:          []string{"README.md"},
		Deprioritize: []string{"docs/**"},
		Safety:       &config.SafetyConfig{Secrets: "warn", Allow: []string{"fixtures/**"}},
	})

	if opts.Output != "ctx.md" || opts.Mode != "delta" || opts.MaxFileBytes != 12 || opts.MaxTokens != 99 {
		t.Fatalf("unexpected scalar options: %#v", opts)
	}
	if opts.SafetyMode != "warn" || len(opts.AllowSecret) != 1 || opts.AllowSecret[0] != "fixtures/**" {
		t.Fatalf("unexpected safety options: %#v", opts)
	}
}

func TestBuildPlanBlocksAndAllowsSecrets(t *testing.T) {
	root := t.TempDir()
	writeAppFile(t, root, "main.go", "package main\n")
	writeAppFile(t, root, "config.txt", "api_"+"key=abcdefghijklmnopqrst\n")

	opts := DefaultOptions(root)
	result, err := BuildPlan(opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Files) != 1 || result.Files[0].Path != "main.go" {
		t.Fatalf("files = %#v", result.Files)
	}
	if len(result.SafetyFindings) != 1 || result.SafetyFindings[0].Allowed {
		t.Fatalf("findings = %#v", result.SafetyFindings)
	}
	if !hasOmission(result, "config.txt", "secret") {
		t.Fatalf("missing secret omission: %#v", result.Omitted)
	}

	opts.AllowSecret = []string{"config.txt"}
	result, err = BuildPlan(opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Files) != 2 {
		t.Fatalf("files = %#v", result.Files)
	}
	if !result.SafetyFindings[0].Allowed {
		t.Fatalf("finding was not allowed: %#v", result.SafetyFindings)
	}
}

func TestTokenBudgetKeepsPins(t *testing.T) {
	root := t.TempDir()
	writeAppFile(t, root, "README.md", "this pinned file is larger than the tiny budget\n")
	writeAppFile(t, root, "main.go", "package main\nfunc main() {}\n")

	opts := DefaultOptions(root)
	opts.MaxTokens = 1
	opts.Pin = []string{"README.md"}
	result, err := BuildPlan(opts)
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Files) != 1 || result.Files[0].Path != "README.md" {
		t.Fatalf("files = %#v", result.Files)
	}
	if !hasOmission(result, "main.go", "token_budget") {
		t.Fatalf("missing token budget omission: %#v", result.Omitted)
	}
}

func TestGenerateAutoFullThenDelta(t *testing.T) {
	root := t.TempDir()
	writeAppFile(t, root, "a.go", "package a\n")
	writeAppFile(t, root, "b.go", "package b\n")

	opts := DefaultOptions(root)
	opts.SafetyMode = "off"
	first, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if first.RenderMode != "full" || !first.Wrote {
		t.Fatalf("first result = %#v", first)
	}

	writeAppFile(t, root, "b.go", "package b\nconst X = 1\n")
	second, err := Generate(opts)
	if err != nil {
		t.Fatal(err)
	}
	if second.RenderMode != "delta" {
		t.Fatalf("render mode = %q", second.RenderMode)
	}
	if len(second.RenderedFiles) != 1 || second.RenderedFiles[0].Path != "b.go" {
		t.Fatalf("rendered files = %#v", second.RenderedFiles)
	}
}

func TestWriteAtomicRemovesPartialOnFailure(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "out.md")
	err := WriteAtomic(target, func(w io.Writer) error {
		if _, writeErr := w.Write([]byte("partial")); writeErr != nil {
			return writeErr
		}
		return errors.New("boom")
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Fatalf("target exists after failed write: %v", statErr)
	}
}

func hasOmission(result *Result, path, reason string) bool {
	for _, item := range result.Omitted {
		if item.Path == path && item.Reason == reason {
			return true
		}
	}
	return false
}

func writeAppFile(t *testing.T, root, path, content string) {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
