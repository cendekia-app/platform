package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

type CoverSlot struct {
	TeachingID value.ID   `json:"teachingId" format:"uuid" maxLength:"36"`
	GroupID    *value.ID  `json:"groupId,omitempty" format:"uuid" maxLength:"36"`
	FirstHour  int32      `json:"firstHour" minimum:"1" maximum:"16"`
	LastHour   int32      `json:"lastHour" minimum:"1" maximum:"16"`
	Day        value.Date `json:"day" format:"date" maxLength:"10"`
	StaffID    value.ID   `json:"staffId" format:"uuid" maxLength:"36" doc:"Regular teacher."`
}
type CoverTeacher struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}
type CoverBlock struct {
	Slot        CoverSlot      `json:"slot"`
	Status      string         `json:"status" enum:"regular,vacant,substitute,swap" maxLength:"10"`
	Replacement *value.ID      `json:"replacement,omitempty" format:"uuid" maxLength:"36"`
	Task        string         `json:"task" maxLength:"300" pattern:"^[^\\x00]*$"`
	Version     int32          `json:"version" minimum:"0" maximum:"2147483647"`
	Free        []CoverTeacher `json:"free" maxItems:"10000"`
	CanUndo     bool           `json:"canUndo"`
	Written     bool           `json:"written"`
}
type CoverDay struct {
	Items []CoverBlock `json:"items" maxItems:"10000"`
}
type CoverForm struct {
	Slot        CoverSlot  `json:"slot"`
	Status      string     `json:"status" enum:"regular,vacant,substitute,swap" maxLength:"10"`
	Replacement *value.ID  `json:"replacement,omitempty" format:"uuid" maxLength:"36"`
	Partner     *CoverSlot `json:"partner,omitempty"`
	Task        string     `json:"task" maxLength:"300" pattern:"^[^\\x00]*$"`
}
type CoverPath struct {
	ID  value.ID   `path:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year ID."`
	Day value.Date `path:"day" format:"date" maxLength:"10" doc:"Day of the lesson."`
}
type saveCoverInput struct {
	CoverPath
	StartMatch
	Body CoverForm
}

func (h Handler) cover(c app.Contracts) {
	const path = "/timetables/{schoolYearId}/cover/{day}"
	app.Handle[CoverPath, result[CoverDay]](c, "unit", "academic.timetable.update", huma.Operation{
		OperationID: "getLessonCover", Method: "GET", Path: path, Summary: "Lihat jadwal dan guru pengganti yang tersedia",
		Description: "One day of the school timetable." + planned + ".",
	}, h.getCover)
	app.Handle[saveCoverInput, result[CoverDay]](c, "unit", "academic.timetable.update", huma.Operation{
		OperationID: "saveLessonCover", Method: "PUT", Path: path, Summary: "Atur pengajar untuk satu pelajaran pada tanggal tertentu", RequestBody: body("The lesson and its replacement or swap partner."),
		Description: "Check availability for every hour of the block." + planned + ", version-conflict.", Errors: []int{412, 428},
	}, h.saveCover)
}
func (h Handler) getCover(ctx context.Context, in *CoverPath) (*result[CoverDay], error) {
	return h.coverDay(ctx, *in, nil)
}

func slotOf(s CoverSlot) domain.Cover {
	c := domain.Cover{Day: s.Day, Block: domain.Block{Teaching: s.TeachingID, First: s.FirstHour, Last: s.LastHour, Staff: s.StaffID}}
	if s.GroupID != nil {
		c.Group = *s.GroupID
	}
	return c
}

func (h Handler) saveCover(ctx context.Context, in *saveCoverInput) (*result[CoverDay], error) {
	f := in.Body
	change := application.Arrangement{Cover: slotOf(f.Slot)}
	change.Version, change.Task, change.Status = version(in.Match), f.Task, f.Status
	if f.Replacement != nil {
		change.Replacement = *f.Replacement
	}
	if f.Partner != nil {
		p := slotOf(*f.Partner)
		change.Partner = &p
	}
	return h.coverDay(ctx, in.CoverPath, &change)
}

func (h Handler) coverDay(ctx context.Context, path CoverPath, change *application.Arrangement) (*result[CoverDay], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.CoverDay(ctx, path.ID, path.Day, change)
	if err != nil {
		return nil, problem(err)
	}
	day := CoverDay{Items: make([]CoverBlock, len(rows))}
	for i, r := range rows {
		slot := CoverSlot{TeachingID: r.Teaching, GroupID: optional(r.Group), Day: r.Day, FirstHour: r.First, LastHour: r.Last, StaffID: r.Staff}
		row := CoverBlock{Slot: slot, Status: r.Status, Version: r.Version, Replacement: optional(r.Replacement), Task: r.Task, Written: r.Written, CanUndo: r.UndoPartner != nil, Free: make([]CoverTeacher, len(r.Free))}
		for j, t := range r.Free {
			row.Free[j] = CoverTeacher{ID: t.ID, Name: t.Name}
		}
		day.Items[i] = row
	}
	return private(day), nil
}
