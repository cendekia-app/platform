package domain

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var ErrRetry = errors.New("upload request conflict")

type Lease struct {
	ID        value.ID
	URL       string
	ExpiresAt time.Time
}
