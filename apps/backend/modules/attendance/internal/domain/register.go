package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Mark is one pupil's attendance. Late is a modifier of presence only.
type Mark struct {
	Student value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Status  string   `json:"status" enum:"hadir,sakit,izin,alpa" maxLength:"5"`
	Late    bool     `json:"late"`
}

func (Mark) SchemaDescription() string { return "A daily mark. Late is allowed only when present." }
