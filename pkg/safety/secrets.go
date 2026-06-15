package safety

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
	Path        string     `json:"path"`
	Type        SecretType `json:"type"`
	RuleID      string     `json:"rule_id,omitempty"`
	Evidence    string     `json:"evidence,omitempty"`
	IsSuspected bool       `json:"is_suspected"`
	Allowed     bool       `json:"allowed"`
}

// SecretDetector handles scanning for sensitive information.
type SecretDetector struct {
	FilenamePatterns []string
	ContentPatterns  []ContentPattern
}

// ContentPattern names a secret regex without leaking the matched value.
type ContentPattern struct {
	RuleID string
	Regex  *regexp.Regexp
}

// NewSecretDetector creates a new SecretDetector with default patterns.
func NewSecretDetector() *SecretDetector {
	return &SecretDetector{
		FilenamePatterns: []string{
			".env", ".env.*", "*.pem", "*.key", "id_rsa*", "*.p12", "*.pfx",
		},
		ContentPatterns: []ContentPattern{
			{RuleID: "api-key", Regex: regexp.MustCompile(`(?i)api[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`)},
			{RuleID: "secret-key", Regex: regexp.MustCompile(`(?i)secret[_-]?key[:=]\s*['"]?[a-z0-9]{20,}['"]?`)},
			{RuleID: "passwd", Regex: regexp.MustCompile(`(?i)passwd[:=]\s*['"]?[a-z0-9]{8,}['"]?`)},
			{RuleID: "password", Regex: regexp.MustCompile(`(?i)password[:=]\s*['"]?[a-z0-9]{8,}['"]?`)},
			{RuleID: "private-key", Regex: regexp.MustCompile(`(?m)^-----BEGIN [A-Z ]+ PRIVATE KEY-----`)},
			{RuleID: "aws-access-key-id", Regex: regexp.MustCompile(`(?i)aws[_-]?access[_-]?key[_-]?id[:=]\s*['"]?[A-Z0-9]{20}['"]?`)},
			{RuleID: "aws-secret-access-key", Regex: regexp.MustCompile(`(?i)aws[_-]?secret[_-]?access[_-]?key[:=]\s*['"]?[A-Z0-9/+=]{40}['"]?`)},
		},
	}
}

// ScanFile checks a file for potential secrets.
func (d *SecretDetector) ScanFile(path string) (DetectionResult, error) {
	filename := filepath.Base(path)

	// 1. Filename heuristics
	for _, pattern := range d.FilenamePatterns {
		matched, _ := filepath.Match(pattern, filename)
		if matched || isSensitiveConfigFilename(filename) {
			return DetectionResult{
				Path:        path,
				Type:        SecretFilename,
				RuleID:      "sensitive-filename",
				Evidence:    "filename matched " + pattern,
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
		for _, pattern := range d.ContentPatterns {
			if pattern.Regex.MatchString(line) {
				return DetectionResult{
					Path:        path,
					Type:        SecretContent,
					RuleID:      pattern.RuleID,
					Evidence:    "content matched on line " + strconv.Itoa(lineNum),
					IsSuspected: true,
				}, nil
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return DetectionResult{}, err
	}

	return DetectionResult{Path: path, Type: SecretNone, IsSuspected: false}, nil
}

func isSensitiveConfigFilename(filename string) bool {
	lower := strings.ToLower(filename)
	ext := filepath.Ext(lower)
	switch ext {
	case "", ".txt", ".json", ".yaml", ".yml", ".toml", ".ini", ".conf", ".cfg":
	default:
		return false
	}

	name := strings.TrimSuffix(lower, ext)
	return name == "secret" ||
		name == "secrets" ||
		strings.Contains(name, "secret-") ||
		strings.Contains(name, "secret_") ||
		strings.Contains(name, "credential")
}
