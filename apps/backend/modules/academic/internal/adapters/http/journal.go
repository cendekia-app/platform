package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

type JournalForm struct {
	LastHour int32  `json:"lastHour" minimum:"1" maximum:"16"`
	Outcome  string `json:"outcome" enum:"taught,assignment,cancelled" maxLength:"10" doc:"Taught, left an assignment, or did not take place."`
	Topic    string `json:"topic" minLength:"3" maxLength:"300" pattern:"^[^\\x00]*$" doc:"What was taught, or why the lesson did not take place."`
	Note     string `json:"note" maxLength:"1000" pattern:"^[^\\x00]*$" doc:"For the next lesson. It never names a pupil."`
}

type JournalEntry struct {
	JournalForm
	Version int32 `json:"version" minimum:"1" maximum:"2147483647"`
}

type JournalLesson struct {
	Task           string        `json:"task,omitempty" maxLength:"300" pattern:"^[^\\x00]*$"`
	Day            value.Date    `json:"day" format:"date" maxLength:"10"`
	FirstHour      int32         `json:"firstHour" minimum:"1" maximum:"16"`
	LastHour       int32         `json:"lastHour" minimum:"1" maximum:"16"`
	TeachingID     value.ID      `json:"teachingId" format:"uuid" maxLength:"36"`
	ClassGroupID   value.ID      `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string        `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	SubjectName    string        `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	GroupID        *value.ID     `json:"groupId,omitempty" format:"uuid" maxLength:"36" doc:"Absent for a lesson of the whole class."`
	GroupName      *string       `json:"groupName,omitempty" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	StaffID        value.ID      `json:"staffId" format:"uuid" maxLength:"36" doc:"Who wrote the journal, else who is planned."`
	StaffName      *string       `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Planned        bool          `json:"planned" doc:"Whether the timetable has this lesson."`
	Entry          *JournalEntry `json:"entry,omitempty" doc:"Absent when nothing is written yet."`
}

type JournalWeek struct {
	Items      []JournalLesson `json:"items" maxItems:"10000" doc:"By day and hour."`
	SchoolDays []value.Date    `json:"schoolDays" format:"date" maxItems:"7" doc:"The open days, when the calendar is confirmed."`
	Calendar   bool            `json:"calendarConfirmed" doc:"Whether the school confirmed its calendar."`
	Scope      string          `json:"scope" enum:"own,all" maxLength:"3" doc:"Whose journals these are."`
	StaffID    *value.ID       `json:"staffId,omitempty" format:"uuid" maxLength:"36" doc:"The caller's own staff record."`
	Today      value.Date      `json:"today" format:"date" maxLength:"10"`
	WriteFrom  value.Date      `json:"writeFrom" format:"date" maxLength:"10" doc:"The first day that can still be written about."`
}

type (
	listJournalInput struct {
		SchoolYearID value.ID   `query:"schoolYearId" required:"true" format:"uuid" maxLength:"36" doc:"School year ID."`
		From         value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"First day."`
		To           value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Last day, at most six days later."`
	}
	saveJournalInput struct {
		Teaching value.ID   `path:"teachingId" format:"uuid" maxLength:"36" doc:"Teaching ID."`
		Day      value.Date `path:"day" format:"date" maxLength:"10" doc:"The day of the lesson."`
		Hour     int32      `path:"firstHour" minimum:"1" maximum:"16" doc:"Number of the first lesson hour."`
		Group    value.ID   `query:"groupId" format:"uuid" maxLength:"36" doc:"Pupil group of the lesson. Absent for the whole class."`
		StartMatch
		Body JournalForm
	}
)

func (h Handler) journals(c app.Contracts) {
	app.Handle[listJournalInput, result[JournalWeek]](c, "unit", "academic.journal.read", huma.Operation{
		OperationID: "listJournal", Method: "GET", Path: "/journal", Summary: "List lessons with their journals",
		Description: "A teacher reads their own, a principal everybody's." + planned + ".",
	}, h.listJournal)
	app.Handle[saveJournalInput, result[JournalEntry]](c, "unit", "academic.journal.update", huma.Operation{
		OperationID: "saveJournal", Method: "PUT", Path: "/journal/{teachingId}/{day}/{firstHour}", Summary: "Write or correct the journal of a lesson", RequestBody: body("The whole journal."),
		Description: "Only for a subject the caller teaches, until 14 days after the lesson. Repeating it changes nothing." + planned + ", journal-closed, version-conflict.", Errors: []int{412, 428},
	}, h.saveJournal)
}

func entryBody(e domain.Entry) JournalEntry {
	return JournalEntry{JournalForm: JournalForm{LastHour: e.Last, Outcome: e.Outcome, Topic: e.Topic, Note: e.Note}, Version: e.Version}
}

func (h Handler) listJournal(ctx context.Context, in *listJournalInput) (*result[JournalWeek], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	j, err := h.service.Journal(ctx, in.SchoolYearID, in.From, in.To)
	if err != nil {
		return nil, problem(err)
	}
	var staff []value.ID
	who := make([]value.ID, len(j.Lessons))
	for i, l := range j.Lessons {
		who[i] = l.Staff
		staff = append(staff, who[i])
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := JournalWeek{Items: make([]JournalLesson, len(j.Lessons)), SchoolDays: append([]value.Date{}, j.Days...), Calendar: j.Known, Scope: "own", Today: j.Today, WriteFrom: j.Today.AddDays(-domain.JournalDays)}
	if j.All {
		out.Scope = "all"
	}
	if j.Staff != (value.ID{}) {
		out.StaffID = &j.Staff
	}
	for i, l := range j.Lessons {
		row := JournalLesson{Task: l.Task, Day: l.On, FirstHour: l.First, LastHour: l.Last, TeachingID: l.Teaching, ClassGroupID: l.Class, ClassGroupName: j.Classes[l.Class],
			SubjectName: j.Teaching[l.Teaching].Subject.Name, GroupID: optional(l.Group), StaffID: who[i], Planned: l.Planned}
		if name, ok := j.Groups[l.Group]; ok {
			row.GroupName = &name
		}
		if name, ok := names[who[i]]; ok {
			row.StaffName = &name
		}
		if l.Entry != nil {
			e := entryBody(*l.Entry)
			row.Entry = &e
		}
		out.Items[i] = row
	}
	return private(out), nil
}

func (h Handler) saveJournal(ctx context.Context, in *saveJournalInput) (*result[JournalEntry], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	e, err := h.service.WriteEntry(ctx, version(in.Match), domain.Entry{Teaching: in.Teaching, Group: in.Group, On: in.Day, First: in.Hour, Last: in.Body.LastHour, Outcome: in.Body.Outcome, Topic: in.Body.Topic, Note: in.Body.Note})
	if err != nil {
		return nil, problem(err)
	}
	return private(entryBody(e)), nil
}
