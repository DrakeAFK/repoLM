package scanner

import (
	"path/filepath"
	"strings"

	ignore "github.com/sabhiram/go-gitignore"
)

// PresetIgnoreRule implements built-in ignore presets.
type PresetIgnoreRule struct {
	Patterns []string
}

// NewPresetIgnoreRule creates a new PresetIgnoreRule with default presets.
func NewPresetIgnoreRule() *PresetIgnoreRule {
	return &PresetIgnoreRule{
		Patterns: []string{
			".git/",
			".llm-context/",
			"node_modules/",
			".env",
			".env.*",
			"vendor/",
			"bin/",
			"obj/",
			"target/",
			".next/",
			".cache/",
			"dist/",
			"build/",
			"coverage/",
			"project.context.md",
			"*.context.*.md",
			"*.log",
			"*.tmp",
			".DS_Store",
		},
	}
}

// IsIgnored checks if a path matches any of the preset patterns.
func (r *PresetIgnoreRule) IsIgnored(path string, isDir bool) bool {
	path = filepath.ToSlash(path)
	for _, pattern := range r.Patterns {
		// Handle directory-only patterns (ending in /)
		if strings.HasSuffix(pattern, "/") {
			dirPattern := strings.TrimSuffix(pattern, "/")
			if strings.EqualFold(path, dirPattern) || strings.HasPrefix(path, dirPattern+"/") {
				return true
			}
			continue
		}

		// Handle exact matches and simple globs
		matched, _ := filepath.Match(pattern, filepath.Base(path))
		if matched {
			return true
		}

		// Handle full path matches for things like .env
		if strings.EqualFold(path, pattern) {
			return true
		}
	}
	return false
}

// GitIgnoreRule implements parsing and checking against .gitignore files.
type GitIgnoreRule struct {
	ignore *ignore.GitIgnore
}

// NewGitIgnoreRule creates a new GitIgnoreRule by parsing the given paths.
func NewGitIgnoreRule(root string) (*GitIgnoreRule, error) {
	return NewIgnoreFileRule(filepath.Join(root, ".gitignore"))
}

// NewIgnoreFileRule creates a GitIgnoreRule from a specific ignore file path.
func NewIgnoreFileRule(path string) (*GitIgnoreRule, error) {
	gi, err := ignore.CompileIgnoreFile(path)
	if err != nil {
		return nil, err
	}
	return &GitIgnoreRule{ignore: gi}, nil
}

func (r *GitIgnoreRule) IsIgnored(path string, isDir bool) bool {
	if r.ignore == nil {
		return false
	}
	return r.ignore.MatchesPath(path)
}
