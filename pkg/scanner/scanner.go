package scanner

import (
	"os"
	"path/filepath"
)

// FileInfo represents a file discovered during scanning.
type FileInfo struct {
	Path     string
	Size     int64
	Mode     os.FileMode
	IsDir    bool
	IsBinary bool
	Hash     string
	Tokens   int64
}

// IgnoreRule interface for different ignore implementations (.gitignore, presets, etc.)
type IgnoreRule interface {
	IsIgnored(path string, isDir bool) bool
}

// Scanner handles filesystem traversal and filtering.
type Scanner struct {
	Root        string
	IgnoreRules []IgnoreRule
}

// NewScanner creates a new Scanner instance.
func NewScanner(root string) *Scanner {
	return &Scanner{
		Root: root,
	}
}

// AddIgnoreRule adds an ignore rule to the scanner.
func (s *Scanner) AddIgnoreRule(rule IgnoreRule) {
	s.IgnoreRules = append(s.IgnoreRules, rule)
}

// Scan traverses the root directory and returns a list of FileInfo.
func (s *Scanner) Scan() ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(s.Root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(s.Root, path)
		if err != nil {
			return err
		}

		if relPath == "." {
			return nil
		}

		ignored := false
		for _, rule := range s.IgnoreRules {
			if rule.IsIgnored(relPath, info.IsDir()) {
				ignored = true
				break
			}
		}

		if ignored {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if !info.IsDir() {
			fullPath := filepath.Join(s.Root, relPath)

			isBinary, err := IsBinary(fullPath)
			if err != nil {
				return err
			}

			hash := ""
			tokens := int64(0)
			if !isBinary {
				hash, err = CalculateHash(fullPath)
				if err != nil {
					return err
				}
				tokens = EstimateTokens(info.Size())
			}

			files = append(files, FileInfo{
				Path:     relPath,
				Size:     info.Size(),
				Mode:     info.Mode(),
				IsDir:    false,
				IsBinary: isBinary,
				Hash:     hash,
				Tokens:   tokens,
			})
		}

		return nil
	})

	return files, err
}
