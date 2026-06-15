package config

import (
	"errors"
	"os"

	"go.yaml.in/yaml/v3"
)

const (
	DefaultOutput       = "project.context.md"
	DefaultMode         = "auto"
	DefaultMaxFileBytes = int64(1048576)
	DefaultSafetyMode   = "block"
	DefaultConfigName   = ".repolm.yaml"
)

// SafetyConfig contains local-only safety settings.
type SafetyConfig struct {
	Secrets string   `yaml:"secrets" json:"secrets"`
	Allow   []string `yaml:"allow" json:"allow"`
}

// File is the on-disk .repolm.yaml shape. Pointer numeric fields allow zero to
// be an intentional value.
type File struct {
	Output       string        `yaml:"output" json:"output"`
	Mode         string        `yaml:"mode" json:"mode"`
	MaxFileBytes *int64        `yaml:"max_file_bytes" json:"max_file_bytes"`
	MaxTokens    *int64        `yaml:"max_tokens" json:"max_tokens"`
	Include      []string      `yaml:"include" json:"include"`
	Exclude      []string      `yaml:"exclude" json:"exclude"`
	Pin          []string      `yaml:"pin" json:"pin"`
	Deprioritize []string      `yaml:"deprioritize" json:"deprioritize"`
	Safety       *SafetyConfig `yaml:"safety" json:"safety"`
}

// Load reads a config file. Missing files are reported as os.ErrNotExist so the
// caller can distinguish implicit defaults from a bad explicit path.
func Load(path string) (*File, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg File
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func IsNotExist(err error) bool {
	return errors.Is(err, os.ErrNotExist)
}

func DefaultYAML() string {
	return `# repoLM configuration
output: project.context.md
mode: auto
max_file_bytes: 1048576
max_tokens: 0

include: []
exclude: []
pin: []
deprioritize: []

safety:
  secrets: block
  allow: []
`
}
