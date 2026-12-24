// Package domain holds the rules of life in a dormitory: beds, leave and the health post (spec 0063).
package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type (
	Room struct {
		ID   value.ID
		Name string
		Beds int32
		New  bool // not kept before
	}
	// Dormitory is for boys (male) or for girls (female). Staff is its caretaker.
	Dormitory struct {
		ID       value.ID
		Name     string
		Gender   string
		Staff    value.ID
		Archived bool
		Version  int32
		Rooms    []Room
	}
	// Stay is a pupil's bed since a moment.
	Stay struct {
		Student, Room, Dormitory value.ID
		Since                    time.Time
	}
)

// Clean trims the names and gives every new room an ID.
func (d Dormitory) Clean() (Dormitory, error) {
	d.Name = strings.Join(strings.Fields(d.Name), " ")
	if d.Name == "" {
		return d, &FieldError{"body.name", "Isi nama asrama"}
	}
	if len(d.Rooms) == 0 && !d.Archived {
		return d, &FieldError{"body.rooms", "Tambahkan minimal satu kamar"}
	}
	rooms, seen := make([]Room, len(d.Rooms)), map[string]bool{}
	for i, r := range d.Rooms {
		r.Name = strings.Join(strings.Fields(r.Name), " ")
		if r.Name == "" {
			return d, &FieldError{fmt.Sprintf("body.rooms[%d].name", i), "Isi nama kamar"}
		}
		if key := strings.ToLower(r.Name); seen[key] {
			return d, &FieldError{fmt.Sprintf("body.rooms[%d].name", i), "Nama kamar ini sudah ada"}
		} else {
			seen[key] = true
		}
		if r.ID == (value.ID{}) {
			r.ID, r.New = value.NewID(), true
		}
		rooms[i] = r
	}
	d.Rooms = rooms
	return d, nil
}

// Room answers ErrNotFound for a room of another dormitory.
func (d Dormitory) Room(id value.ID) (Room, error) {
	for _, r := range d.Rooms {
		if r.ID == id && !d.Archived {
			return r, nil
		}
	}
	return Room{}, ErrNotFound
}

// Replaces refuses a change of before that would leave a resident without a bed, or in a dormitory for the other gender
// (FR-003). taken counts the residents of each room.
func (d Dormitory) Replaces(before Dormitory, taken map[value.ID]int32) error {
	if len(taken) > 0 && d.Gender != before.Gender {
		return ErrOccupied
	}
	beds := map[value.ID]int32{}
	if !d.Archived {
		for _, r := range d.Rooms {
			beds[r.ID] = r.Beds
		}
	}
	for room, residents := range taken {
		if residents > beds[room] {
			return ErrOccupied
		}
	}
	return nil
}

// Accept decides whether a pupil of this gender may have one more bed in the room (FR-002).
func (d Dormitory) Accept(room value.ID, gender string, taken int32) error {
	r, err := d.Room(room)
	switch {
	case err != nil:
		return err
	case gender != d.Gender:
		return ErrOtherGender
	case taken >= r.Beds:
		return ErrFull
	}
	return nil
}
