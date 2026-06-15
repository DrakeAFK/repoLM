package capsule

import (
	"github.com/drakeafk/repolm/pkg/scanner"
)

// Delta represents the difference between a new scan and a previous manifest.
type Delta struct {
	Added    []scanner.FileInfo `json:"added"`
	Modified []scanner.FileInfo `json:"modified"`
	Deleted  []FileMetadata     `json:"deleted"`
}

// CalculateDelta compares the current scan results with a previous manifest.
func CalculateDelta(current []scanner.FileInfo, previous *Manifest) *Delta {
	delta := &Delta{}

	if previous == nil {
		delta.Added = current
		return delta
	}

	previousMap := make(map[string]FileMetadata)
	for _, f := range previous.Files {
		previousMap[f.Path] = f
	}

	currentMap := make(map[string]scanner.FileInfo)
	for _, f := range current {
		currentMap[f.Path] = f

		if prev, ok := previousMap[f.Path]; ok {
			if f.Hash != metadataHash(prev) {
				delta.Modified = append(delta.Modified, f)
			}
		} else {
			delta.Added = append(delta.Added, f)
		}
	}

	for path, f := range previousMap {
		if _, ok := currentMap[path]; !ok {
			delta.Deleted = append(delta.Deleted, f)
		}
	}

	return delta
}

func metadataHash(f FileMetadata) string {
	if f.SHA256 != "" {
		return f.SHA256
	}
	return f.Hash
}
