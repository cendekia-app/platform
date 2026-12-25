package application

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

// Leaver is a student with one guardian, for the form of another school (0057).
type Leaver struct {
	Active                         bool
	Name, Gender, BirthPlace, NISN string
	BornOn                         value.Date
	Guardian, Relationship, Phone  string
}
