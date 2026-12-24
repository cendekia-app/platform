package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrNotFound means unknown, or not readable in the caller's scope.
var ErrNotFound = errors.New("org: not found")

// FoundationNames are the names of a foundation and of every unit in it.
type FoundationNames struct {
	Name  string
	Units map[value.ID]string
}
