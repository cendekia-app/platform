package http

import (
	"context"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/danielgtaylor/huma/v2"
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
		OperationID: "getLessonCover", Method: "GET", Path: path, Summary: "List lessons and available substitutes",
		Description: "One day of the school timetable." + planned + ".",
	}, h.getCover)
	app.Handle[saveCoverInput, result[CoverDay]](c, "unit", "academic.timetable.update", huma.Operation{
		OperationID: "saveLessonCover", Method: "PUT", Path: path, Summary: "Arrange cover for a dated lesson", RequestBody: body("The lesson and its replacement or swap partner."),
		Description: "Check availability for every hour of the block." + planned + ", version-conflict.", Errors: []int{412, 428},
	}, h.saveCover)
}
func (h Handler) getCover(context.Context, *CoverPath) (*result[CoverDay], error) {
	return nil, errNoDatabase
}
func (h Handler) saveCover(context.Context, *saveCoverInput) (*result[CoverDay], error) {
	return nil, errNoDatabase
}
