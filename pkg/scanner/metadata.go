package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// CalculateHash computes the SHA-256 hash of a file.
func CalculateHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

// EstimateTokens provides a simple heuristic for token counts (bytes / 4).
func EstimateTokens(bytes int64) int64 {
	return bytes / 4
}

// IsBinary detects if a file is binary by checking for null bytes in the first 1024 bytes.
func IsBinary(path string) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	buffer := make([]byte, 1024)
	n, err := f.Read(buffer)
	if err != nil && err != io.EOF {
		return false, err
	}

	for i := 0; i < n; i++ {
		if buffer[i] == 0 {
			return true, nil
		}
	}

	return false, nil
}
