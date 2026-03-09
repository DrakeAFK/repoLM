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
