package domain

import (
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Aspects are the six aspects of a child's development, in the order of Permendikdasmen 10/2025, article 5.
var Aspects = []string{"religion", "pancasila", "motor", "cognitive", "language", "social"}

const observationDaysBack = 366

// Observation is something a teacher saw a child do. It never holds a score or a level (BR-008).
type Observation struct {
	ID, Student, Author value.ID
	On                  value.Date
	Aspects             []string
	Text                string
	CreatedAt           time.Time
	Version             int32
}

// Clean trims the text and puts each aspect once, in the official order.
func (o Observation) Clean(today value.Date) (Observation, error) {
	o.Text = strings.TrimSpace(o.Text)
	var aspects []string
	for _, a := range Aspects {
		if slices.Contains(o.Aspects, a) {
			aspects = append(aspects, a)
		}
	}
	o.Aspects = aspects
	switch {
	case len(aspects) == 0:
		return o, &FieldError{"body.aspects", "Pilih minimal satu aspek"}
	case o.Text == "":
		return o, &FieldError{"body.text", "Isi apa yang terlihat"}
	case today.Before(o.On):
		return o, &FieldError{"body.observedOn", "Tanggal tidak boleh setelah hari ini"}
	case o.On.Before(today.AddDays(-observationDaysBack)):
		return o, &FieldError{"body.observedOn", "Tanggal paling lama satu tahun lalu"}
	}
	return o, nil
}

// SameAs reports whether a repeated request records the same observation.
func (o Observation) SameAs(p Observation) bool {
	return o.Student == p.Student && o.On == p.On && o.Text == p.Text && slices.Equal(o.Aspects, p.Aspects)
}
