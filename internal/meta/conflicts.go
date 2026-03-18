package meta

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/faisalahmedsifat/mgit/internal/errors"
)

type ConflictTier int

const (
	Tier1 ConflictTier = 1 // Auto
	Tier2 ConflictTier = 2 // Structured
	Tier3 ConflictTier = 3 // Escalate
)

type ConflictStatus string

const (
	StatusUnresolved ConflictStatus = "unresolved"
	StatusResolved   ConflictStatus = "resolved"
)

type ConflictMetadata struct {
	ID         string         `json:"id"`
	File       string         `json:"file"`
	HunkStart  int            `json:"hunk_start"`
	HunkEnd    int            `json:"hunk_end"`
	Agents     []string       `json:"agents"`
	Tier       ConflictTier   `json:"tier"`
	Status     ConflictStatus `json:"status"`
	CreatedAt  time.Time      `json:"created_at"`
	ResolvedAt *time.Time     `json:"resolved_at"`
}

// GenerateConflictID generates a short unique ID for a conflict.
func GenerateConflictID(file string, agents []string) string {
	h := sha1.New()
	h.Write([]byte(file))
	h.Write([]byte(time.Now().String()))
	for _, a := range agents {
		h.Write([]byte(a))
	}
	return "cfl_" + hex.EncodeToString(h.Sum(nil))[:4]
}

// SaveConflict saves a conflict record to .mgit/conflicts/<id>.json.
func SaveConflict(metaDir string, c ConflictMetadata) error {
	path := filepath.Join(metaDir, "conflicts", c.ID+".json")
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return &errors.InternalError{Message: "failed to serialize conflict json", Cause: err}
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return &errors.InternalError{Message: "failed to write conflict json", Cause: err}
	}

	return nil
}

// LoadConflict loads a conflict record from .mgit/conflicts/<id>.json.
func LoadConflict(metaDir, id string) (*ConflictMetadata, error) {
	path := filepath.Join(metaDir, "conflicts", id+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &errors.InternalError{Message: "failed to read conflict json", Cause: err}
	}

	var c ConflictMetadata
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, &errors.InternalError{Message: "failed to parse conflict json", Cause: err}
	}

	return &c, nil
}
