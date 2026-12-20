package domain

import (
	"crypto/rand"
	"encoding/base32"
	"time"
)

// IssuedCard carries the printable code only on card operations.
type IssuedCard struct {
	Card
	Code      string
	IssuedAt  time.Time
	BlockedAt *time.Time
	Replayed  bool
}

// NewCardCode keeps 130 independent random bits, excluding the padding of the last byte.
func NewCardCode() string {
	var raw [17]byte
	rand.Read(raw[:])
	return base32.StdEncoding.EncodeToString(raw[:])[:26]
}

func (c Card) CanBlock(version int32, reason string) error {
	if c.Version != version {
		return ErrStaleVersion
	}
	if c.Status == "active" {
		switch reason {
		case "lost", "damaged", "misuse", "replaced":
			return nil
		}
	}
	return ErrInvalidStatus
}
