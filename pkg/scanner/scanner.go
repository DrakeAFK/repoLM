package scanner

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"os/exec"

	"github.com/drakeafk/repolm/pkg/patterns"
)

// FileInfo represents a file discovered during scanning.
type FileInfo struct {
	Path            string      `json:"path"`
	Size            int64       `json:"size_bytes"`
	Mode            os.FileMode `json:"-"`
	IsDir           bool        `json:"is_dir"`
	IsBinary        bool        `json:"is_binary"`
	Hash            string      `json:"sha256"`
	Tokens          int64       `json:"tokens_estimate"`
	ModTimeUnix     int64       `json:"mtime_unix"`
	Language        string      `json:"language"`
	SelectionReason string      `json:"selection_reason"`
}

// IgnoreRule interface for different ignore implementations (.gitignore, presets, etc.)
type IgnoreRule interface {
	IsIgnored(path string, isDir bool) bool
}

// Options controls scanning and first-pass file filtering.
type Options struct {
	Root         string
	Include      []string
	Exclude      []string
	MaxFileBytes int64
	UseGit       bool
}

// OmittedFile records a path that was intentionally left out.
type OmittedFile struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// Result contains the deterministic scan output.
type Result struct {
	Root    string        `json:"root"`
	Source  string        `json:"source"`
	Files   []FileInfo    `json:"files"`
	Omitted []OmittedFile `json:"omitted"`
}

// Scanner handles filesystem traversal and filtering.
type Scanner struct {
	Root        string
	IgnoreRules []IgnoreRule
	Options     Options
}

// NewScanner creates a new Scanner instance.
func NewScanner(root string) *Scanner {
	return &Scanner{
		Root: root,
		Options: Options{
			Root:   root,
			UseGit: true,
		},
	}
}

// AddIgnoreRule adds an ignore rule to the scanner.
func (s *Scanner) AddIgnoreRule(rule IgnoreRule) {
	s.IgnoreRules = append(s.IgnoreRules, rule)
}

// Scan traverses the root directory and returns a list of FileInfo.
func (s *Scanner) Scan() ([]FileInfo, error) {
	result, err := ScanWithOptions(s.Options, s.IgnoreRules...)
	if err != nil {
		return nil, err
	}
	return result.Files, nil
}

// DetectRoot returns the nearest ancestor containing .git, falling back to the
// given directory when the path is not in a git repository.
func DetectRoot(start string) (string, error) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		abs = filepath.Dir(abs)
	}

	if root, ok := gitRoot(abs); ok {
		return root, nil
	}
	return abs, nil
}

// ScanWithOptions traverses a project and returns deterministic file metadata.
func ScanWithOptions(opts Options, rules ...IgnoreRule) (*Result, error) {
	root, err := filepath.Abs(opts.Root)
	if err != nil {
		return nil, err
	}

	result := &Result{Root: root}
	if opts.UseGit && hasGitDir(root) {
		paths, err := gitCandidatePaths(root)
		if err == nil {
			result.Source = "git"
			for _, relPath := range paths {
				processPath(root, relPath, opts, result)
			}
			sortResult(result)
			return result, nil
		}
	}

	result.Source = "walk"
	if len(rules) == 0 {
		rules = defaultIgnoreRules(root)
	}

	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relPath = filepath.ToSlash(relPath)
		if relPath == "." {
			return nil
		}

		ignored := false
		for _, rule := range rules {
			if rule.IsIgnored(relPath, entry.IsDir()) {
				ignored = true
				break
			}
		}
		if ignored {
			result.Omitted = append(result.Omitted, OmittedFile{
				Path:   relPath,
				Reason: "ignored",
			})
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if entry.IsDir() {
			return nil
		}

		processPath(root, relPath, opts, result)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sortResult(result)
	return result, nil
}

func defaultIgnoreRules(root string) []IgnoreRule {
	rules := []IgnoreRule{NewPresetIgnoreRule()}
	if gi, err := NewIgnoreFileRule(filepath.Join(root, ".gitignore")); err == nil {
		rules = append(rules, gi)
	}
	if ri, err := NewIgnoreFileRule(filepath.Join(root, ".repolmignore")); err == nil {
		rules = append(rules, ri)
	}
	return rules
}

func hasGitDir(root string) bool {
	_, err := os.Stat(filepath.Join(root, ".git"))
	return err == nil
}

func gitRoot(start string) (string, bool) {
	cmd := exec.Command("git", "-C", start, "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", false
	}
	root := strings.TrimSpace(string(out))
	if root == "" {
		return "", false
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", false
	}
	return abs, true
}

func gitCandidatePaths(root string) ([]string, error) {
	cmd := exec.Command("git", "-C", root, "ls-files", "--cached", "--others", "--exclude-standard", "-z")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}

	parts := bytes.Split(out, []byte{0})
	paths := make([]string, 0, len(parts))
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		paths = append(paths, filepath.ToSlash(string(part)))
	}
	sort.Strings(paths)
	return paths, nil
}

func processPath(root, relPath string, opts Options, result *Result) {
	relPath = filepath.ToSlash(relPath)

	if len(opts.Include) > 0 && !patterns.MatchAny(opts.Include, relPath) {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "not_included",
		})
		return
	}

	if patterns.MatchAny(opts.Exclude, relPath) {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "excluded",
		})
		return
	}

	fullPath := filepath.Join(root, filepath.FromSlash(relPath))
	info, err := os.Lstat(fullPath)
	if err != nil {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "unreadable",
			Detail: err.Error(),
		})
		return
	}

	if info.IsDir() {
		return
	}

	if info.Mode()&os.ModeSymlink != 0 {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "symlink",
		})
		return
	}

	if opts.MaxFileBytes > 0 && info.Size() > opts.MaxFileBytes {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "too_large",
			Detail: "file exceeds max_file_bytes",
		})
		return
	}

	isBinary, err := IsBinary(fullPath)
	if err != nil {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "unreadable",
			Detail: err.Error(),
		})
		return
	}

	if isBinary {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "binary",
		})
		return
	}

	hash, err := CalculateHash(fullPath)
	if err != nil {
		result.Omitted = append(result.Omitted, OmittedFile{
			Path:   relPath,
			Reason: "unreadable",
			Detail: err.Error(),
		})
		return
	}

	result.Files = append(result.Files, FileInfo{
		Path:            relPath,
		Size:            info.Size(),
		Mode:            info.Mode(),
		IsDir:           false,
		IsBinary:        false,
		Hash:            hash,
		Tokens:          EstimateTokens(info.Size()),
		ModTimeUnix:     info.ModTime().Unix(),
		Language:        Language(relPath),
		SelectionReason: "default",
	})
}

func sortResult(result *Result) {
	sort.Slice(result.Files, func(i, j int) bool {
		return result.Files[i].Path < result.Files[j].Path
	})
	sort.Slice(result.Omitted, func(i, j int) bool {
		if result.Omitted[i].Path == result.Omitted[j].Path {
			return result.Omitted[i].Reason < result.Omitted[j].Reason
		}
		return result.Omitted[i].Path < result.Omitted[j].Path
	})
}

// Language returns the Markdown code-fence language for path.
func Language(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".go":
		return "go"
	case ".js":
		return "javascript"
	case ".jsx":
		return "jsx"
	case ".ts":
		return "typescript"
	case ".tsx":
		return "tsx"
	case ".py":
		return "python"
	case ".md":
		return "markdown"
	case ".json":
		return "json"
	case ".yaml", ".yml":
		return "yaml"
	case ".html":
		return "html"
	case ".css":
		return "css"
	case ".sh":
		return "bash"
	case ".rs":
		return "rust"
	case ".java":
		return "java"
	case ".c":
		return "c"
	case ".cc", ".cpp", ".cxx":
		return "cpp"
	default:
		return ""
	}
}
