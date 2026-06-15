package capsule

import (
	"strings"
	"testing"

	"github.com/drakeafk/repolm/pkg/scanner"
)

func TestFenceForExpandsBeyondContent(t *testing.T) {
	if got, want := FenceFor([]byte("```go\nx\n```")), "````"; got != want {
		t.Fatalf("fence = %q, want %q", got, want)
	}
}

func TestCalculateDeltaUsesSchemaV2Hash(t *testing.T) {
	current := []scanner.FileInfo{
		{Path: "a.go", Hash: "new"},
		{Path: "b.go", Hash: "same"},
	}
	previous := &Manifest{Files: []FileMetadata{
		{Path: "b.go", SHA256: "same"},
		{Path: "c.go", SHA256: "old"},
	}}

	delta := CalculateDelta(current, previous)
	if len(delta.Added) != 1 || delta.Added[0].Path != "a.go" {
		t.Fatalf("added = %#v", delta.Added)
	}
	if len(delta.Modified) != 0 {
		t.Fatalf("modified = %#v", delta.Modified)
	}
	if len(delta.Deleted) != 1 || delta.Deleted[0].Path != "c.go" {
		t.Fatalf("deleted = %#v", delta.Deleted)
	}
}

func TestRenderDoesNotEmbedRootPath(t *testing.T) {
	root := t.TempDir()
	writeCapsuleFile(t, root, "a.go", "package main\n")
	file := scanner.FileInfo{Path: "a.go", Hash: "hash", Size: 13, Tokens: 3, Language: "go"}
	manifest := &Manifest{
		SchemaVersion: ManifestSchemaVersion,
		ProjectName:   "proj",
		Timestamp:     "2026-01-01T00:00:00Z",
		Mode:          "full",
		Files:         []FileMetadata{{Path: "a.go", SHA256: "hash"}},
		ToolVersion:   "test",
	}

	out, err := (&Renderer{ProjectRoot: root, ToolVersion: "test"}).RenderString(RenderOptions{
		Files:         []scanner.FileInfo{file},
		RenderedFiles: []scanner.FileInfo{file},
		Manifest:      manifest,
		Mode:          "full",
		IsFull:        true,
		Source:        "walk",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, root) {
		t.Fatalf("output embedded root path %q", root)
	}
	if !strings.Contains(out, "### FILE: a.go") {
		t.Fatalf("missing file block:\n%s", out)
	}
}
