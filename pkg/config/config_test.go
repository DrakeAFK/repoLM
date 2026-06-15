package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, DefaultConfigName)
	content := []byte(`output: ctx.md
mode: delta
max_file_bytes: 42
max_tokens: 7
include:
  - "**/*.go"
safety:
  secrets: warn
  allow:
    - fixtures/**
`)
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Output != "ctx.md" || cfg.Mode != "delta" {
		t.Fatalf("cfg = %#v", cfg)
	}
	if cfg.MaxFileBytes == nil || *cfg.MaxFileBytes != 42 {
		t.Fatalf("max_file_bytes = %#v", cfg.MaxFileBytes)
	}
	if cfg.Safety == nil || cfg.Safety.Secrets != "warn" || len(cfg.Safety.Allow) != 1 {
		t.Fatalf("safety = %#v", cfg.Safety)
	}
}
