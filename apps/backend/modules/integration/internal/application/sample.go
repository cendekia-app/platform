package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Sample is a small made-up school for test keys (FR-005). Its answers never change, so a developer can write tests on them.
type Sample struct{}

func sampleID(text string) value.ID {
	id, err := value.ParseID("0199a000-0000-7000-8000-0000000000" + text)
	if err != nil {
		panic(err) // the constants below are fixed
	}
	return id
}

var (
	sampleSchool  = d.School{ID: sampleID("01"), Name: "SD Contoh Cendekia", Level: "sd", NPSN: "00000000", TimeZone: "Asia/Jakarta", SchoolYear: "2026/2027", Semester: 2}
	sampleClasses = []d.ClassGroup{{ID: sampleID("11"), Name: "1A", Grade: "Kelas 1"}, {ID: sampleID("12"), Name: "2A", Grade: "Kelas 2"}}
	samplePupils  = map[value.ID][]d.Student{
		sampleID("11"): {{ID: sampleID("21"), Name: "Contoh Satu", NIS: "1001", Status: "active"}, {ID: sampleID("22"), Name: "Contoh Dua", NIS: "1002", Status: "active"}},
		sampleID("12"): {{ID: sampleID("23"), Name: "Contoh Tiga", NIS: "1003", Status: "active"}},
	}
)

func (Sample) School(context.Context) (d.School, error)            { return sampleSchool, nil }
func (Sample) ClassGroups(context.Context) ([]d.ClassGroup, error) { return sampleClasses, nil }

// SchoolDays counts Monday to Friday, without holidays.
func (Sample) SchoolDays(_ context.Context, p d.Period) (d.SchoolDays, error) {
	out := d.SchoolDays{Confirmed: true, Days: []value.Date{}}
	for day := p.From; !day.After(p.To); day = day.AddDays(1) {
		if value.IsWorkingDay(day) {
			out.Days = append(out.Days, day)
		}
	}
	return out, nil
}

func (Sample) Students(_ context.Context, class value.ID) ([]d.Student, error) {
	pupils, ok := samplePupils[class]
	if !ok {
		return nil, d.ErrNotFound
	}
	return pupils, nil
}

func (s Sample) Absences(ctx context.Context, class value.ID, _ d.Period) ([]d.Absence, error) {
	pupils, err := s.Students(ctx, class)
	if err != nil {
		return nil, err
	}
	out := make([]d.Absence, len(pupils))
	for i, p := range pupils {
		out[i] = d.Absence{Student: p.ID, Complete: true}
	}
	out[0].Sick = 1
	return out, nil
}
