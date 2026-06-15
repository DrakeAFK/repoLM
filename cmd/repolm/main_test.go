package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateDryRunWritesNothing(t *testing.T) {
	root := t.TempDir()
	writeCmdFile(t, root, "main.go", "package main\n")

	cmd := newRootCmd()
	cmd.SetArgs([]string{"generate", root, "--dry-run"})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, "project.context.md")); !os.IsNotExist(err) {
		t.Fatalf("context file exists after dry-run: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".llm-context")); !os.IsNotExist(err) {
		t.Fatalf("state dir exists after dry-run: %v", err)
	}
}

func TestInitCreatesConfig(t *testing.T) {
	root := t.TempDir()

	cmd := newRootCmd()
	cmd.SetArgs([]string{"init", root})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(root, ".repolm.yaml")); err != nil {
		t.Fatal(err)
	}

	cmd = newRootCmd()
	cmd.SetArgs([]string{"init", root})
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	if err := cmd.Execute(); err == nil {
		t.Fatal("expected second init to fail")
	}
}

func writeCmdFile(t *testing.T, root, path, content string) {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
