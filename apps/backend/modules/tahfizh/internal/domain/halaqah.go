package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MaxPupils limits a circle to what one teacher can hear.
const MaxPupils = 60

// Halaqah is a circle of pupils with the teacher who hears them.
type Halaqah struct {
	ID       value.ID
	Name     string
	Staff    value.ID
	Archived bool
	Version  int32
	Pupils   []value.ID
}

// Clean trims the name and keeps each pupil once.
func (h Halaqah) Clean() (Halaqah, error) {
	h.Name = strings.Join(strings.Fields(h.Name), " ")
	seen, pupils := map[value.ID]bool{}, []value.ID{}
	for _, id := range h.Pupils {
		if !seen[id] {
			seen[id], pupils = true, append(pupils, id)
		}
	}
	h.Pupils = pupils
	switch {
	case h.Name == "":
		return h, &FieldError{"body.name", "Isi nama halaqah"}
	case h.Archived:
		h.Pupils = []value.ID{}
	case len(pupils) > MaxPupils:
		return h, &FieldError{"body.studentIds", "Satu halaqah paling banyak 60 murid"}
	}
	return h, nil
}
