// Package domain holds the rules of programmes, groups, sessions and certificates.
package domain

import (
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	Skill     = "skill"
	Tutoring  = "tutoring"
	LifeSkill = "life_skill"
	PaketA    = "paket_a"
	PaketB    = "paket_b"
	PaketC    = "paket_c"
)

// lessonMinutes is an hour of lessons in each equivalency programme (Permendikdasmen 13/2025, annex II).
var lessonMinutes = map[string]int32{PaketA: 35, PaketB: 40, PaketC: 45}

// Material is one part of a programme that gets a final score.
type Material struct {
	ID   value.ID `json:"id"`
	Name string   `json:"name"`
}

// Programme is what a school teaches. Pass is the lowest passing score and Share the lowest percentage of sessions attended.
// Credits is the load of Paket A, B or C in SKK, as the school's own curriculum has it; nil when nobody wrote it down.
type Programme struct {
	ID          value.ID
	Name, Kind  string
	Materials   []Material
	Pass, Share int32
	Credits     *int32
	Archived    bool
	Version     int32
}

// Equivalency tells whether the ministry, not the school, issues the result (BR-003).
func (p Programme) Equivalency() bool { return lessonMinutes[p.Kind] > 0 }

// Clean tidies the text and gives new materials an ID. before holds the materials as they are, so a score keeps its material.
func (p Programme) Clean(before []Material) (Programme, error) {
	if p.Name = oneLine(p.Name); p.Name == "" {
		return p, &FieldError{"body.name", "Isi nama program"}
	}
	if p.Credits != nil && !p.Equivalency() {
		return p, &FieldError{"body.credits", "Hanya Paket A, B, dan C yang memakai SKK"}
	}
	known, names := map[value.ID]bool{}, map[string]bool{}
	for _, m := range before {
		known[m.ID] = true
	}
	materials := make([]Material, len(p.Materials))
	for i, m := range p.Materials {
		m.Name = oneLine(m.Name)
		key := strings.ToLower(m.Name)
		switch {
		case m.Name == "":
			return p, &FieldError{"body.materials", "Isi nama setiap materi"}
		case names[key]:
			return p, &FieldError{"body.materials", "Ada dua materi dengan nama yang sama"}
		case m.ID == value.ID{}:
			m.ID = value.NewID()
		case !known[m.ID]:
			return p, &FieldError{"body.materials", "Materi ini tidak ada di program"}
		}
		names[key], known[m.ID] = true, false
		materials[i] = m
	}
	if len(materials) == 0 {
		return p, &FieldError{"body.materials", "Isi paling sedikit satu materi"}
	}
	p.Materials = materials
	return p, nil
}

// Accreditation lets a school issue competency certificates until its last day.
type Accreditation struct {
	Number  string
	Until   value.Date
	Version int32
}

func (a Accreditation) holds(on value.Date) bool { return a.Number != "" && !on.After(a.Until) }

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Teaches tells whether every score is for a material of the programme.
func (p Programme) Teaches(scores map[value.ID]*int32) bool {
	known := map[value.ID]bool{}
	for _, m := range p.Materials {
		known[m.ID] = true
	}
	for id := range scores {
		if !known[id] {
			return false
		}
	}
	return true
}
