package domain

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// ErrGroup means a division, group or pupil of the request does not belong to the class.
var ErrGroup = errors.New("academic: pupil group is not of this class")

const (
	maxDivisions = 10
	maxGroups    = 10
)

// Group is one group of a class's division, taught a subject by its own teacher.
type Group struct {
	ID, Class, Division, Teaching, Staff value.ID
	// DivisionName is what splits the class, such as religion.
	DivisionName, Name string
	// Standing means neither the group nor its subject left the class.
	Standing bool
	Pupils   []value.ID
}

// Division splits a class for a lesson. A pupil is in at most one of its groups.
type Division struct {
	ID     value.ID
	Name   string
	Groups []Group
}

// CleanDivisions trims the names and refuses a pupil in two groups of a division, or one who is not of the class.
func CleanDivisions(in []Division, pupils []value.ID) ([]Division, error) {
	if len(in) > maxDivisions {
		return nil, &FieldError{"body.divisions", "Satu kelas paling banyak 10 pembagian"}
	}
	out := slices.Clone(in)
	names := map[string]bool{}
	for i := range out {
		v := &out[i]
		v.Name = strings.TrimSpace(v.Name)
		if n := utf8.RuneCountInString(v.Name); n < 2 || n > 40 || names[strings.ToLower(v.Name)] {
			return nil, &FieldError{"body.divisions", "Nama pembagian berisi 2 sampai 40 karakter dan tidak boleh sama"}
		}
		names[strings.ToLower(v.Name)] = true
		if len(v.Groups) < 2 || len(v.Groups) > maxGroups {
			return nil, &FieldError{"body.divisions", "Satu pembagian berisi 2 sampai 10 kelompok"}
		}
		v.Groups = slices.Clone(v.Groups)
		taken, groups := map[value.ID]bool{}, map[string]bool{}
		for n := range v.Groups {
			g := &v.Groups[n]
			g.Name = strings.TrimSpace(g.Name)
			if l := utf8.RuneCountInString(g.Name); l < 1 || l > 40 || groups[strings.ToLower(g.Name)] {
				return nil, &FieldError{"body.divisions", "Nama kelompok berisi 1 sampai 40 karakter dan tidak boleh sama"}
			}
			groups[strings.ToLower(g.Name)] = true
			for _, p := range g.Pupils {
				if !slices.Contains(pupils, p) {
					return nil, ErrGroup
				}
				if taken[p] {
					return nil, &FieldError{"body.divisions", "Seorang siswa hanya boleh ada di satu kelompok dalam satu pembagian"}
				}
				taken[p] = true
			}
		}
	}
	return out, nil
}

// Without lists the pupils of a class who are in none of a division's groups, in the order given.
func (v Division) Without(pupils []value.ID) []value.ID {
	var out []value.ID
	for _, p := range pupils {
		if !slices.ContainsFunc(v.Groups, func(g Group) bool { return slices.Contains(g.Pupils, p) }) {
			out = append(out, p)
		}
	}
	return out
}

// Part is what one teacher teaches of one subject in a class or group, a week.
type Part struct {
	Staff    value.ID `json:"staff"`
	Class    value.ID `json:"class"`
	Teaching value.ID `json:"teaching"`
	// Group is zero for the whole class.
	Group   value.ID `json:"group"`
	Lessons int32    `json:"lessons"`
	Minutes int32    `json:"minutes"`
}

// Load is a teacher's week.
type Load struct {
	Staff            value.ID
	Lessons, Minutes int32
	Parts            []Part
}

// Loads adds the parts up per teacher, the busiest first.
func Loads(parts []Part) []Load {
	at := map[value.ID]int{}
	var out []Load
	for _, p := range parts {
		i, ok := at[p.Staff]
		if !ok {
			i, at[p.Staff] = len(out), len(out)
			out = append(out, Load{Staff: p.Staff})
		}
		out[i].Lessons += p.Lessons
		out[i].Minutes += p.Minutes
		out[i].Parts = append(out[i].Parts, p)
	}
	slices.SortStableFunc(out, func(a, b Load) int {
		return cmp.Or(cmp.Compare(b.Lessons, a.Lessons), cmp.Compare(b.Minutes, a.Minutes))
	})
	return out
}
