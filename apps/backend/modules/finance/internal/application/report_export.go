package application

import (
	"errors"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrExportLimit      = errors.New("terlalu banyak ekspor")
	ErrExportParameters = errors.New("parameter ekspor tidak valid")
	ErrExportConflict   = errors.New("kunci ekspor sudah digunakan")
)

type Export struct {
	ID           value.ID
	Created      time.Time
	Finished     *time.Time
	Status       string
	Params, File []byte
	Available    bool
}

func (e Export) AvailableUntil(now time.Time) *time.Time {
	if e.Finished == nil || !e.Available || e.Status != "succeeded" {
		return nil
	}
	expiry := e.Finished.Add(15 * time.Minute)
	if !now.Before(expiry) {
		return nil
	}
	return &expiry
}
