// Package value holds small value types shared by every module: identifiers,
// money and a replaceable clock.
package value

import (
	"fmt"

	"github.com/google/uuid"
)

// ID is a time-ordered UUIDv7. Every primary key in Cendekia uses it.
type ID = uuid.UUID

// SystemActor is the nil UUID, the RecordedBy of jobs and migrations.
var SystemActor ID

// NewID returns a new UUIDv7. It panics only if the system random source fails.
func NewID() ID { return uuid.Must(uuid.NewV7()) }

// ParseID parses the canonical text form of an ID.
func ParseID(s string) (ID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return ID{}, fmt.Errorf("value: parse id: %w", err)
	}
	return id, nil
}
