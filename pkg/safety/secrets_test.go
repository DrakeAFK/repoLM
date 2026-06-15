package safety

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSecretDetectorContentLineNumber(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.txt")
	content := "name=value\n" + "pass" + "word=supersecret1\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := NewSecretDetector().ScanFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsSuspected {
		t.Fatal("expected suspected secret")
	}
	if result.RuleID != "password" {
		t.Fatalf("rule = %q", result.RuleID)
	}
	if !strings.Contains(result.Evidence, "line 2") {
		t.Fatalf("evidence = %q, want line 2", result.Evidence)
	}
}

func TestSecretDetectorFilename(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, ".env")
	if err := os.WriteFile(path, []byte("DEBUG=true\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := NewSecretDetector().ScanFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsSuspected || result.Type != SecretFilename {
		t.Fatalf("result = %#v", result)
	}
}

func TestSecretDetectorDoesNotFlagSecretNamedCode(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "secrets.go")
	if err := os.WriteFile(path, []byte("package safety\n"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := NewSecretDetector().ScanFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if result.IsSuspected {
		t.Fatalf("code file should not be flagged by filename: %#v", result)
	}
}
