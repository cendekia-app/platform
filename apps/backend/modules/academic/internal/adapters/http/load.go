package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type LoadPart struct {
	ClassGroupName string  `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	SubjectName    string  `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	GroupName      *string `json:"groupName,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Lessons        int32   `json:"lessons" minimum:"1" maximum:"200" doc:"Lesson hours a week."`
	Minutes        int32   `json:"minutes" minimum:"0" maximum:"20000" doc:"Minutes a week."`
}

type TeacherLoad struct {
	StaffID   value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName *string    `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Lessons   int32      `json:"lessons" minimum:"1" maximum:"200" doc:"Lesson hours a week."`
	Minutes   int32      `json:"minutes" minimum:"0" maximum:"20000" doc:"Minutes a week."`
	Parts     []LoadPart `json:"parts" maxItems:"200" doc:"By class and subject."`
}

type TeachingLoad struct {
	Day   value.Date    `json:"day" format:"date" maxLength:"10"`
	Known bool          `json:"known" doc:"False when no timetable was kept for that day yet."`
	Items []TeacherLoad `json:"items" maxItems:"2000" doc:"Most lessons first."`
}

type loadInput struct {
	ID value.ID   `path:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year ID."`
	On value.Date `query:"on" format:"date" maxLength:"10" doc:"The day. Today when absent."`
}

func (h Handler) loads(c app.Contracts) {
	app.Handle[loadInput, result[TeachingLoad]](c, "unit", "academic.load.read", huma.Operation{
		OperationID: "getTeachingLoad", Method: "GET", Path: "/timetables/{schoolYearId}/load", Summary: "Add up each teacher's lessons a week",
		Description: "From the timetable of the school year in force on the day." + planned + ".",
	}, h.getLoad)
}

func (h Handler) getLoad(ctx context.Context, in *loadInput) (*result[TeachingLoad], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	l, err := h.service.Load(ctx, in.ID, in.On)
	if err != nil {
		return nil, problem(err)
	}
	staff := make([]value.ID, len(l.Loads))
	for i, x := range l.Loads {
		staff[i] = x.Staff
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := TeachingLoad{Day: l.Day, Known: l.Known, Items: make([]TeacherLoad, len(l.Loads))}
	for i, x := range l.Loads {
		row := TeacherLoad{StaffID: x.Staff, StaffName: named(names, x.Staff), Lessons: x.Lessons, Minutes: x.Minutes, Parts: make([]LoadPart, len(x.Parts))}
		for n, p := range x.Parts {
			part := LoadPart{ClassGroupName: l.Classes[p.Class], SubjectName: l.Teaching[p.Teaching].Subject.Name, Lessons: p.Lessons, Minutes: p.Minutes}
			if name, ok := l.Groups[p.Group]; ok {
				part.GroupName = &name
			}
			row.Parts[n] = part
		}
		out.Items[i] = row
	}
	return private(out), nil
}
