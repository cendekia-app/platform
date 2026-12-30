package domain

import (
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Cover identifies a whole dated block, including its original teacher.
type Cover struct {
	Block
	Day          value.Date
	Status, Task string
	Replacement  value.ID
	Swap         value.ID // shared by the two halves of an exchange
	Version      int32
}

func (c Cover) Teacher() value.ID {
	if c.Status == "regular" {
		return c.Staff
	}
	return c.Replacement
}

func (c Cover) Matches(other Cover) bool {
	return c.Day == other.Day && c.Teaching == other.Teaching && c.Group == other.Group && c.First == other.First && c.Last == other.Last && c.Staff == other.Staff
}

func DayBlocks(blocks []Block, changes []Cover, day value.Date) []Cover {
	out := []Cover{}
	for _, b := range blocks {
		if b.Weekday != Weekday(day) {
			continue
		}
		c := Cover{Block: b, Day: day, Status: "regular"}
		if i := slices.IndexFunc(changes, c.Matches); i >= 0 {
			c = changes[i]
		}
		out = append(out, c)
	}
	return out
}

func (c Cover) Available(day []Cover, staff value.ID) bool {
	if staff == c.Staff || staff == (value.ID{}) {
		return false
	}
	return !slices.ContainsFunc(day, func(other Cover) bool {
		return !c.Matches(other) && (other.Staff == staff || other.Teacher() == staff) && c.First <= other.Last && other.First <= c.Last
	})
}

// CheckCover keeps a subsequent timetable edit from moving a replacement to a different block.
func CheckCover(lessons []Lesson, changes []Cover) error {
	blocks := Blocks(lessons)
	for _, c := range changes {
		if c.Status == "regular" {
			continue
		}
		day := DayBlocks(blocks, changes, c.Day)
		if !slices.ContainsFunc(day, c.Matches) || (c.Status != "vacant" && !c.Available(day, c.Replacement)) {
			return &FieldError{Field: "body.lessons", Message: "Periksa guru pengganti pada " + c.Day.String()}
		}
	}
	return nil
}
