package scanner

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

func TestScanWithOptionsWalkFiltersAndSorts(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "b.go", "package main\n")
	writeFile(t, root, "a.txt", "hello world\n")
	writeFile(t, root, "large.txt", "this file is too large")
	writeFileBytes(t, root, "binary.dat", []byte{'a', 0, 'b'})
	writeFile(t, root, "debug.log", "ignored\n")
	writeFile(t, root, "skip.txt", "ignored\n")
	writeFile(t, root, ".repolmignore", "skip.txt\n")
	writeFile(t, root, "project.context.md", "generated\n")

	result, err := ScanWithOptions(Options{
		Root:         root,
		MaxFileBytes: 20,
		UseGit:       false,
	})
	if err != nil {
		t.Fatal(err)
	}

	var paths []string
	for _, f := range result.Files {
		paths = append(paths, f.Path)
	}
	wantPaths := []string{".repolmignore", "a.txt", "b.go"}
	if !reflect.DeepEqual(paths, wantPaths) {
		t.Fatalf("paths = %#v, want %#v", paths, wantPaths)
	}

	reasons := omittedReasons(result.Omitted)
	for _, want := range []string{
		"binary.dat:binary",
		"debug.log:ignored",
		"large.txt:too_large",
		"project.context.md:ignored",
		"skip.txt:ignored",
	} {
		if !reasons[want] {
			t.Fatalf("missing omission %q in %#v", want, reasons)
		}
	}
}

func TestScanWithOptionsIncludeExclude(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "cmd/main.go", "package main\n")
	writeFile(t, root, "pkg/lib.go", "package pkg\n")
	writeFile(t, root, "README.md", "# readme\n")

	result, err := ScanWithOptions(Options{
		Root:    root,
		Include: []string{"**/*.go"},
		Exclude: []string{"pkg/*"},
		UseGit:  false,
	})
	if err != nil {
		t.Fatal(err)
	}

	if got, want := len(result.Files), 1; got != want {
		t.Fatalf("files = %d, want %d: %#v", got, want, result.Files)
	}
	if result.Files[0].Path != "cmd/main.go" {
		t.Fatalf("included path = %q", result.Files[0].Path)
	}
}

func TestDetectRootFindsGitAncestor(t *testing.T) {
	root := t.TempDir()
	if err := exec.Command("git", "-C", root, "init").Run(); err != nil {
		t.Skipf("git init unavailable: %v", err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}

	got, err := DetectRoot(nested)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("root = %q, want %q", got, root)
	}
}

func omittedReasons(omitted []OmittedFile) map[string]bool {
	reasons := map[string]bool{}
	for _, item := range omitted {
		reasons[item.Path+":"+item.Reason] = true
	}
	return reasons
}

func writeFile(t *testing.T, root, path, content string) {
	t.Helper()
	writeFileBytes(t, root, path, []byte(content))
}

func writeFileBytes(t *testing.T, root, path string, content []byte) {
	t.Helper()
	fullPath := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, content, 0644); err != nil {
		t.Fatal(err)
	}
}
