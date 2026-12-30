package http

import (
	"bytes"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

type HourForm struct {
	Label    *string `json:"label,omitempty" minLength:"2" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$" doc:"Name of a break or activity. Absent for a lesson."`
	StartsAt string  `json:"startsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" maxLength:"5"`
	EndsAt   string  `json:"endsAt" pattern:"^([01][0-9]|2[0-3]):[0-5][0-9]$" maxLength:"5"`
}

type LessonHour struct {
	Number *int32 `json:"number,omitempty" minimum:"1" maximum:"16" doc:"Number of the lesson that day. Absent for a break."`
	HourForm
}

type SchoolDay struct {
	Weekday int32        `json:"weekday" minimum:"1" maximum:"7" doc:"1 is Monday."`
	Hours   []LessonHour `json:"hours" maxItems:"24"`
}

type LessonHours struct {
	Days    []SchoolDay `json:"days" maxItems:"7"`
	Version int32       `json:"version" minimum:"0" maximum:"2147483647"`
}

type SchoolDayForm struct {
	Weekday int32      `json:"weekday" minimum:"1" maximum:"7" doc:"1 is Monday."`
	Hours   []HourForm `json:"hours" maxItems:"24"`
}

type LessonHoursForm struct {
	Days []SchoolDayForm `json:"days" maxItems:"7" doc:"Days without hours are left out."`
}

type LessonPost struct {
	Room       string    `json:"room,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Weekday    int32     `json:"weekday" minimum:"1" maximum:"7" doc:"1 is Monday."`
	Hour       int32     `json:"hour" minimum:"1" maximum:"16" doc:"Number of the lesson that day."`
	TeachingID value.ID  `json:"teachingId" format:"uuid" maxLength:"36"`
	GroupID    *value.ID `json:"groupId,omitempty" format:"uuid" maxLength:"36" doc:"Pupil group the lesson is for. Absent for the whole class."`
}

type ClassTimetable struct {
	ClassGroupID   value.ID     `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string       `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	GradeLevelName string       `json:"gradeLevelName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Lessons        []LessonPost `json:"lessons" maxItems:"500"`
	Version        int32        `json:"version" minimum:"0" maximum:"2147483647"`
}

type TimetableForm struct {
	SchoolYearID value.ID     `json:"schoolYearId" format:"uuid" maxLength:"36"`
	Lessons      []LessonPost `json:"lessons" maxItems:"500" doc:"Every lesson of the class's week."`
}

type TaughtSubject struct {
	TeachingRow
	ClassGroupID value.ID `json:"classGroupId" format:"uuid" maxLength:"36"`
}

// LessonGroup is a pupil group as a timetable names it, without its pupils.
type LessonGroup struct {
	ID           value.ID `json:"id" format:"uuid" maxLength:"36"`
	ClassGroupID value.ID `json:"classGroupId" format:"uuid" maxLength:"36"`
	DivisionID   value.ID `json:"divisionId" format:"uuid" maxLength:"36" doc:"Groups of one division can share an hour."`
	Division     string   `json:"division" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	Name         string   `json:"name" maxLength:"40" pattern:"^[^\\x00-\\x1f]*$"`
	TeachingID   value.ID `json:"teachingId" format:"uuid" maxLength:"36"`
	StaffID      value.ID `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName    *string  `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
}

type Timetable struct {
	Hours    LessonHours      `json:"hours"`
	Classes  []ClassTimetable `json:"classes" maxItems:"500"`
	Teaching []TaughtSubject  `json:"teaching" maxItems:"5000" doc:"The subjects and teachers that the lessons name."`
	Groups   []LessonGroup    `json:"groups" maxItems:"5000" doc:"The pupil groups of the year's classes."`
	StaffID  *value.ID        `json:"staffId,omitempty" format:"uuid" maxLength:"36" doc:"The caller's own staff record."`
}

type (
	yearInput struct {
		ID value.ID `path:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year ID."`
	}
	saveHoursInput struct {
		ID value.ID `path:"schoolYearId" format:"uuid" maxLength:"36" doc:"School year ID."`
		StartMatch
		Body LessonHoursForm
	}
	saveTimetableInput struct {
		ID value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID."`
		StartMatch
		Body TimetableForm
	}
)

const planned = " Problems: grading-off, timetable-off, academic-unavailable"

func (h Handler) timetables(c app.Contracts) {
	app.Handle[yearInput, result[Timetable]](c, "unit", "academic.timetable.read", huma.Operation{
		OperationID: "getTimetable", Method: "GET", Path: "/timetables/{schoolYearId}", Summary: "Read the timetable of a school year",
		Description: "Lesson hours, and the lessons of every class." + planned + ".",
	}, h.getTimetable)
	app.Handle[saveHoursInput, result[LessonHours]](c, "unit", "academic.timetable.update", huma.Operation{
		OperationID: "saveLessonHours", Method: "PUT", Path: "/timetables/{schoolYearId}/hours", Summary: "Save the lesson hours of a school year", RequestBody: body("The whole week."),
		Description: "Lessons are numbered in the order given." + planned + ", lesson-hours-in-use, version-conflict.", Errors: []int{409, 412, 428},
	}, h.saveHours)
	app.Handle[saveTimetableInput, result[ClassTimetable]](c, "unit", "academic.timetable.update", huma.Operation{
		OperationID: "saveClassTimetable", Method: "PUT", Path: "/classes/{classGroupId}/timetable", Summary: "Save the timetable of a class", RequestBody: body("Every lesson of the week."),
		Description: "Refuses a teacher who would be in two classes at once." + planned + ", teacher-clash, lesson-hour-missing, lesson-group-mixed, teaching-invalid, version-conflict.", Errors: []int{409, 412, 428},
	}, h.saveTimetable)
	h.cover(c)
	h.journals(c)
	h.groups(c)
	h.loads(c)
	h.families(c)
}

var weekdays = [...]string{"", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu", "Minggu"}

func clashProblem(rows []domain.Clash) error {
	p := fault(409, "teacher-clash", "Seorang guru dijadwalkan di dua kelas pada jam yang sama")
	for _, c := range rows {
		p.Errors = append(p.Errors, app.ProblemDetail{Location: fmt.Sprintf("body.lessons.%d.%d", c.Weekday, c.Number), Message: fmt.Sprintf("%s jam ke-%d", weekdays[c.Weekday], c.Number)})
	}
	return p
}

func clock(minutes int32) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

func minutes(text string) int32 {
	var hour, minute int32
	if _, err := fmt.Sscanf(text, "%d:%d", &hour, &minute); err != nil {
		return -1
	}
	return hour*60 + minute
}

func hoursBody(w domain.Week, version int32) LessonHours {
	out := LessonHours{Days: make([]SchoolDay, len(w)), Version: version}
	for i, day := range w {
		out.Days[i] = SchoolDay{Weekday: day.Weekday, Hours: make([]LessonHour, len(day.Hours))}
		for n, x := range day.Hours {
			row := LessonHour{HourForm: HourForm{StartsAt: clock(x.From), EndsAt: clock(x.To)}}
			if x.Number > 0 {
				row.Number = &x.Number
			} else {
				row.Label = &x.Label
			}
			out.Days[i].Hours[n] = row
		}
	}
	return out
}

func classBody(c application.ClassLessons) ClassTimetable {
	out := ClassTimetable{ClassGroupID: c.Class.ID, ClassGroupName: c.Class.Name, GradeLevelName: c.Class.Grade, Version: c.Version, Lessons: make([]LessonPost, len(c.Lessons))}
	for i, l := range c.Lessons {
		out.Lessons[i] = LessonPost{Room: l.Room, Weekday: l.Weekday, Hour: l.Number, TeachingID: l.Teaching, GroupID: optional(l.Group)}
	}
	return out
}

// optional is absent for the zero ID, which means the whole class.
func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

func named(names map[value.ID]string, id value.ID) *string {
	if name, ok := names[id]; ok {
		return &name
	}
	return nil
}

// named lists teaching rows with their teachers' names.
func (h Handler) named(ctx context.Context, rows map[value.ID]domain.Teaching) ([]TaughtSubject, error) {
	staff := make([]value.ID, 0, len(rows))
	for _, t := range rows {
		if !slices.Contains(staff, t.Staff) {
			staff = append(staff, t.Staff)
		}
	}
	names, err := h.service.School.StaffNames(ctx, staff)
	if err != nil {
		return nil, problem(err)
	}
	out := make([]TaughtSubject, 0, len(rows))
	for _, t := range rows {
		row := TaughtSubject{TeachingRow: TeachingRow{ID: t.ID, SubjectID: t.Subject.ID, SubjectName: t.Subject.Name, StaffID: t.Staff}, ClassGroupID: t.Class}
		if name, ok := names[t.Staff]; ok {
			row.StaffName = &name
		}
		out = append(out, row)
	}
	slices.SortFunc(out, func(a, b TaughtSubject) int { return bytes.Compare(a.ID[:], b.ID[:]) })
	return out, nil
}

func (h Handler) getTimetable(ctx context.Context, in *yearInput) (*result[Timetable], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	t, err := h.service.Timetable(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	_, staff, err := h.service.School.Reader(ctx)
	if err != nil {
		return nil, problem(err)
	}
	out := Timetable{Hours: hoursBody(t.Week, t.Version), Classes: make([]ClassTimetable, len(t.Classes)), Groups: []LessonGroup{}}
	for i, c := range t.Classes {
		out.Classes[i] = classBody(c)
	}
	if staff != (value.ID{}) {
		out.StaffID = &staff
	}
	if out.Teaching, err = h.named(ctx, t.Teaching); err != nil {
		return nil, err
	}
	staffs := make([]value.ID, len(t.Groups))
	for i, g := range t.Groups {
		staffs[i] = g.Staff
	}
	names, err := h.service.School.StaffNames(ctx, staffs)
	if err != nil {
		return nil, problem(err)
	}
	for _, g := range t.Groups {
		out.Groups = append(out.Groups, LessonGroup{ID: g.ID, ClassGroupID: g.Class, DivisionID: g.Division, Division: g.DivisionName, Name: g.Name,
			TeachingID: g.Teaching, StaffID: g.Staff, StaffName: named(names, g.Staff)})
	}
	return private(out), nil
}

func (h Handler) saveHours(ctx context.Context, in *saveHoursInput) (*result[LessonHours], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	week := make(domain.Week, len(in.Body.Days))
	for i, day := range in.Body.Days {
		week[i] = domain.Day{Weekday: day.Weekday, Hours: make([]domain.Hour, len(day.Hours))}
		for n, x := range day.Hours {
			week[i].Hours[n] = domain.Hour{From: minutes(x.StartsAt), To: minutes(x.EndsAt)}
			if x.Label != nil {
				week[i].Hours[n].Label = *x.Label
			}
		}
	}
	week, next, err := h.service.SaveHours(ctx, in.ID, version(in.Match), week)
	if err != nil {
		return nil, problem(err)
	}
	return private(hoursBody(week, next)), nil
}

func (h Handler) saveTimetable(ctx context.Context, in *saveTimetableInput) (*result[ClassTimetable], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	lessons := make([]domain.Lesson, len(in.Body.Lessons))
	for i, l := range in.Body.Lessons {
		lessons[i] = domain.Lesson{Room: strings.TrimSpace(l.Room), Slot: domain.Slot{Weekday: l.Weekday, Number: l.Hour}, Class: in.ID, Teaching: l.TeachingID}
		if l.GroupID != nil {
			lessons[i].Group = *l.GroupID
		}
	}
	out, err := h.service.SaveLessons(ctx, in.Body.SchoolYearID, in.ID, version(in.Match), lessons)
	if err != nil {
		return nil, problem(err)
	}
	return private(classBody(out)), nil
}
