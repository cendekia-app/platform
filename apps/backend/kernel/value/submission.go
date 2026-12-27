package value

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// Submission binds a non-monetary create key to the full request before any edits or assigned IDs.
type Submission struct {
	Key  string
	Hash [sha256.Size]byte
}

func NewSubmission(key string, body any) (Submission, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return Submission{}, fmt.Errorf("encode submission: %w", err)
	}
	return Submission{Key: key, Hash: sha256.Sum256(data)}, nil
}

func (s Submission) Matches(hash []byte) bool {
	return bytes.Equal(s.Hash[:], hash)
}

// ExpireThrough is inclusive. Retrying does not extend the seven-day window.
func (s Submission) ExpireThrough(now time.Time) time.Time {
	return now.Add(-7 * 24 * time.Hour)
}
