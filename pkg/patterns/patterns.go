package patterns

import (
	"path/filepath"
	"regexp"
	"strings"
)

// MatchAny reports whether path matches at least one git-style glob pattern.
func MatchAny(patterns []string, path string) bool {
	for _, pattern := range patterns {
		if Match(pattern, path) {
			return true
		}
	}
	return false
}

// Match reports whether path matches pattern. It supports the common glob
// forms developers expect in config files, including ** across directories.
func Match(pattern, path string) bool {
	pattern = normalize(pattern)
	path = normalize(path)
	if pattern == "" {
		return false
	}

	if strings.HasSuffix(pattern, "/") {
		prefix := strings.TrimSuffix(pattern, "/")
		return path == prefix || strings.HasPrefix(path, prefix+"/")
	}

	candidates := []string{path}
	if !strings.Contains(pattern, "/") {
		candidates = append(candidates, filepath.Base(path))
	}

	for _, candidate := range candidates {
		if ok, _ := filepath.Match(pattern, candidate); ok {
			return true
		}

		if strings.Contains(pattern, "**") {
			re, err := globRegexp(pattern)
			if err == nil && re.MatchString(candidate) {
				return true
			}
		}
	}

	return false
}

func normalize(s string) string {
	s = filepath.ToSlash(strings.TrimSpace(s))
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimPrefix(s, "/")
	return s
}

func globRegexp(pattern string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		ch := pattern[i]
		switch ch {
		case '*':
			if i+1 < len(pattern) && pattern[i+1] == '*' {
				b.WriteString(".*")
				i++
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		default:
			b.WriteString(regexp.QuoteMeta(string(ch)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}
