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
			"*.log",
			"*.tmp",
			".DS_Store",
		},
	}
}

// IsIgnored checks if a path matches any of the preset patterns.
func (r *PresetIgnoreRule) IsIgnored(path string, isDir bool) bool {
	for _, pattern := range r.Patterns {
		// Handle directory-only patterns (ending in /)
		if strings.HasSuffix(pattern, "/") {
			dirPattern := strings.TrimSuffix(pattern, "/")
			if strings.EqualFold(path, dirPattern) || strings.HasPrefix(path, dirPattern+string(filepath.Separator)) {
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
	gi, err := ignore.CompileIgnoreFile(filepath.Join(root, ".gitignore"))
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
