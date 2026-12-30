package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
)

type ChildLesson struct {
	Room        string  `json:"room,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Change      string  `json:"change,omitempty" enum:"vacant,substitute,swap" maxLength:"10"`
	Hour        int32   `json:"hour" minimum:"1" maximum:"16" doc:"Number of the lesson that day."`
	StartsAt    string  `json:"startsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" maxLength:"5"`
	EndsAt      string  `json:"endsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" maxLength:"5"`
	SubjectName string  `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	GroupName   *string `json:"groupName,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"The child's own group. Absent for a lesson of the whole class."`
}

type ChildTimetableDay struct {
	Weekday int32         `json:"weekday" minimum:"1" maximum:"7" doc:"1 is Monday."`
	Lessons []ChildLesson `json:"lessons" maxItems:"16"`
}

type ChildTimetable struct {
	Days []ChildTimetableDay `json:"days" maxItems:"7" doc:"Days with lessons, Monday first."`
}

func (h Handler) families(c app.Contracts) {
	app.Handle[struct{}, app.PrivateBody[ChildTimetable]](c, app.ChildScope, "academic.child_week.read", huma.Operation{
		OperationID: "getChildTimetable", Method: "GET", Path: "/family/timetable", Summary: "Read the week of one's own child",
		Description: "The lessons of the child's class today, with only the child's own groups. The read is audited. Problems: child-not-found, timetable-off, academic-unavailable.",
	}, h.childTimetable)
}

func (h Handler) childTimetable(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildTimetable], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	lessons, err := h.family.Week(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := ChildTimetable{Days: []ChildTimetableDay{}}
	for _, l := range lessons {
		if n := len(out.Days); n == 0 || out.Days[n-1].Weekday != l.Weekday {
			out.Days = append(out.Days, ChildTimetableDay{Weekday: l.Weekday, Lessons: []ChildLesson{}})
		}
		row := ChildLesson{Room: l.Room, Change: l.Change, Hour: l.Number, StartsAt: clock(l.From), EndsAt: clock(l.To), SubjectName: l.Subject}
		if l.Group != "" {
			row.GroupName = &l.Group
		}
		out.Days[len(out.Days)-1].Lessons = append(out.Days[len(out.Days)-1].Lessons, row)
	}
	return app.Private(out), nil
}
