package safety

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// SecretType indicates the type of secret detected.
type SecretType int

const (
	SecretNone SecretType = iota
	SecretFilename
	SecretContent
)

// DetectionResult holds information about a detected secret.
type DetectionResult struct {
	Path        string
	Type        SecretType
	Evidence    string
	IsSuspected bool
}

// SecretDetector handles scanning for sensitive information.
type SecretDetector struct {
	FilenamePatterns []string
	ContentPatterns  []*regexp.Regexp
}

// NewSecretDetector creates a new SecretDetector with default patterns.
func NewSecretDetector() *SecretDetector {
	return &SecretDetector{
		FilenamePatterns: []string{
			".env", ".env.*", "*.pem", "*.key", "id_rsa*", "credentials*", "secret*", "*.p12", "*.pfx",
		},
		ContentPatterns: []*regexp.Regexp{
			regexp.MustCompile(`(?i)api[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`),
			regexp.MustCompile(`(?i)secret[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`),
			regexp.MustCompile(`(?i)passwd[:=]\s*['"]?[a-z0-9]{8,}['"]?`),
			regexp.MustCompile(`(?i)password[:=]\s*['"]?[a-z0-9]{8,}['"]?`),
			regexp.MustCompile(`(?m)^-----BEGIN [A-Z ]+ PRIVATE KEY-----`),
			regexp.MustCompile(`(?i)aws[_-]?access[_-]?key[_-]?id[:=]\s*['"]?[A-Z0-9]{20}['"]?`),
			regexp.MustCompile(`(?i)aws[_-]?secret[_-]?access[_-]?key[:=]\s*['"]?[A-Z0-9/+=]{40}['"]?`),
		},
	}
}

// ScanFile checks a file for potential secrets.
func (d *SecretDetector) ScanFile(path string) (DetectionResult, error) {
	filename := filepath.Base(path)

	// 1. Filename heuristics
	for _, pattern := range d.FilenamePatterns {
		matched, _ := filepath.Match(pattern, filename)
		if matched || strings.Contains(strings.ToLower(filename), "secret") {
			return DetectionResult{
				Path:        path,
				Type:        SecretFilename,
				Evidence:    "Filename matches sensitive pattern: " + pattern,
				IsSuspected: true,
			}, nil
		}
	}

	// 2. Content heuristics
	f, err := os.Open(path)
	if err != nil {
		return DetectionResult{}, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	// Limit scan to first 1000 lines or so for performance
	lineNum := 0
	for scanner.Scan() && lineNum < 1000 {
		lineNum++
		line := scanner.Text()
		for _, re := range d.ContentPatterns {
			if re.MatchString(line) {
				return DetectionResult{
					Path:        path,
					Type:        SecretContent,
					Evidence:    "Content matches regex on line " + string(rune(lineNum)),
					IsSuspected: true,
				}, nil
			}
		}
	}

	return DetectionResult{Path: path, Type: SecretNone, IsSuspected: false}, nil
}
