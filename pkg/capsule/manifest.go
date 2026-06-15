package capsule

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// ManifestSchemaVersion is the current version of the manifest format.
const ManifestSchemaVersion = 2

// FileMetadata represents metadata for a single file in the manifest.
type FileMetadata struct {
	Path            string `json:"path"`
	SHA256          string `json:"sha256"`
	Hash            string `json:"hash,omitempty"` // legacy v1 field, read-only
	SizeBytes       int64  `json:"size_bytes"`
	MTimeUnix       int64  `json:"mtime_unix"`
	TokensEstimate  int64  `json:"tokens_estimate"`
	Language        string `json:"language,omitempty"`
	SelectionReason string `json:"selection_reason,omitempty"`
}

// Manifest represents the state of a project at export time.
type Manifest struct {
	SchemaVersion int            `json:"schema_version"`
	ProjectName   string         `json:"project_name"`
	Timestamp     string         `json:"timestamp"`
	Mode          string         `json:"mode"`
	Files         []FileMetadata `json:"files"`
	ToolVersion   string         `json:"tool_version"`
}

// StateManager handles persisting and loading manifests.
type StateManager struct {
	StateDir string
}

// NewStateManager creates a new StateManager for the given project root.
func NewStateManager(projectRoot string) *StateManager {
	return &StateManager{
		StateDir: filepath.Join(projectRoot, ".llm-context"),
	}
}

// SaveManifest persists a manifest to the state directory.
func (s *StateManager) SaveManifest(m *Manifest) error {
	if err := os.MkdirAll(s.StateDir, 0755); err != nil {
		return err
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(s.StateDir, "last_manifest.json"), data, 0644)
}

// LoadLastManifest loads the most recent manifest from the state directory.
func (s *StateManager) LoadLastManifest() (*Manifest, error) {
	path := filepath.Join(s.StateDir, "last_manifest.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}

	return &m, nil
}
