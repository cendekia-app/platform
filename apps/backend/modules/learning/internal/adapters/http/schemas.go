package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/learning/internal/domain"
)

type LessonMaterial struct {
	Title string `json:"title" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Text  string `json:"text" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"A text that prints as a handout."`
	Link  string `json:"link" maxLength:"500" pattern:"^[^\\x00-\\x20]*$" doc:"An https address. A material has a text, a link or both."`
}

type LessonPlanForm struct {
	SubjectID  value.ID         `json:"subjectId" format:"uuid" maxLength:"36"`
	Grade      string           `json:"grade" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Grade level name."`
	Title      string           `json:"title" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"What the lessons are about."`
	Meetings   int32            `json:"meetings" minimum:"1" maximum:"40" doc:"How many meetings the plan takes."`
	Goals      string           `json:"goals" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What pupils can do afterwards."`
	Steps      string           `json:"steps" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"What happens in the lessons."`
	Assessment string           `json:"assessment" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"How the teacher sees whether the goals are reached."`
	Materials  []LessonMaterial `json:"materials" maxItems:"20"`
	Shared     bool             `json:"shared" doc:"Other teachers of the subject may read and use it."`
}

type LessonPlanUpdate struct {
	LessonPlanForm
	Archived bool `json:"archived"`
}

type LessonPlan struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	LessonPlanForm
	Complete   bool    `json:"complete" doc:"Goals, steps and assessment are all written."`
	Archived   bool    `json:"archived"`
	Mine       bool    `json:"mine" doc:"The caller wrote it and may change it."`
	AuthorName *string `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Version    int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

type LessonPlanPage struct {
	Items      []LessonPlan `json:"items" maxItems:"100"`
	NextCursor *string      `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type LessonMeeting struct {
	TeachingID value.ID   `json:"teachingId" format:"uuid" maxLength:"36" doc:"A class in which the caller teaches the subject."`
	Day        value.Date `json:"day" format:"date" maxLength:"10"`
}

type LessonScheduleForm struct {
	PlanID   *value.ID       `json:"planId,omitempty" format:"uuid" maxLength:"36" doc:"Absent to take the plan off the meetings."`
	Meetings []LessonMeeting `json:"meetings" minItems:"1" maxItems:"40"`
}

type PlannedMeeting struct {
	LessonMeeting
	PlanID    value.ID `json:"planId" format:"uuid" maxLength:"36"`
	PlanTitle string   `json:"planTitle" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Complete  bool     `json:"complete" doc:"The plan has goals, steps and assessment."`
}

type LessonSchedule struct {
	Items []PlannedMeeting `json:"items" maxItems:"10000" doc:"Meetings that have a plan, by day."`
}

type AssignmentText struct {
	Title        string     `json:"title" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Also the name in the grade book."`
	Topic        string     `json:"topic" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What it assesses, in words that fit a description."`
	Instructions string     `json:"instructions" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	GivenOn      value.Date `json:"givenOn" format:"date" maxLength:"10"`
	DueOn        value.Date `json:"dueOn" format:"date" maxLength:"10"`
	Scored       bool       `json:"scored" doc:"Without it the teacher only records who handed it in."`
	OnScreen     bool       `json:"onScreen" required:"false" doc:"Pupils with an account may hand in a text on screen."`
}

type AssignmentForm struct {
	AssignmentText
	SemesterID  value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	TeachingIDs []value.ID `json:"teachingIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"20" uniqueItems:"true" doc:"The classes that get it; the caller teaches each."`
}

type AssignmentLine struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	AssignmentText
	SemesterID     value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	SubjectID      value.ID   `json:"subjectId" format:"uuid" maxLength:"36"`
	ClassGroupName string     `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	StaffName      *string    `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who teaches the class. Absent when the staff record is gone."`
	Mine           bool       `json:"mine" doc:"The caller teaches this class and may record work."`
	HandedIn       int32      `json:"handedIn" minimum:"0" maximum:"500" doc:"Pupils who handed it in, on time or late."`
	Missing        int32      `json:"missing" minimum:"0" maximum:"500" doc:"Pupils recorded as not having handed it in."`
	Unscored       int32      `json:"unscored" minimum:"0" maximum:"500" doc:"Work that came in and still needs a score."`
	SentAt         *time.Time `json:"sentAt,omitempty" format:"date-time" maxLength:"35" doc:"When the scores last went to the grade book."`
	Recorded       bool       `json:"recorded" doc:"Work was recorded at least once, so the assignment can no longer be discarded."`
	SentCurrent    bool       `json:"sentCurrent" doc:"Nothing changed since the scores were sent."`
	Version        int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

type AssignmentPage struct {
	Items      []AssignmentLine `json:"items" maxItems:"100"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type PupilWork struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	State     *string  `json:"state,omitempty" enum:"handed_in,late,missing,excused" maxLength:"9" doc:"Absent while nothing is recorded; sending it absent clears the record."`
	Score     *int32   `json:"score,omitempty" minimum:"0" maximum:"100"`
	Note      string   `json:"note,omitempty" required:"false" maxLength:"500" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"For the pupil and the guardians."`
	Levels    []int32  `json:"levels,omitempty" maxItems:"10" minimum:"0" maximum:"5" doc:"With a rubric: the level per criterion, from 0. The score follows from them."`
}

type HandedIn struct {
	Text string    `json:"text" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	At   time.Time `json:"at" format:"date-time" maxLength:"35"`
}

func handedIn(a *domain.Answer) *HandedIn {
	if a == nil {
		return nil
	}
	return &HandedIn{Text: a.Text, At: a.At}
}

type AssignmentPupil struct {
	PupilWork
	Name string    `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	NIS  string    `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Done bool      `json:"done" doc:"Nothing is left to record."`
	Sent *HandedIn `json:"sent,omitempty" doc:"What the pupil handed in on screen. Until a record, the state follows from it."`
}

type Assignment struct {
	AssignmentLine
	Rubric []grading.Criterion `json:"rubric,omitempty" maxItems:"10" doc:"The criteria the work is scored with."`
	Items  []AssignmentPupil   `json:"items" maxItems:"500" doc:"Every pupil of the class on the due day, by name."`
}

type AssignmentWork struct {
	Items []PupilWork `json:"items" minItems:"1" maxItems:"500" doc:"Only pupils whose record changes, each with the whole record."`
}

type AssignmentRubric struct {
	RubricID *value.ID `json:"rubricId,omitempty" format:"uuid" maxLength:"36" doc:"Absent takes the rubric off."`
}

type AssignmentSendForm struct {
	Kind   string `json:"kind" enum:"topic,semester" maxLength:"8"`
	Weight int32  `json:"weight" minimum:"1" maximum:"100"`
}

type AssignmentSent struct {
	Taken      int32      `json:"taken" minimum:"0" maximum:"500" doc:"Pupils whose score is in the grade book."`
	Assignment Assignment `json:"assignment"`
}

type names map[value.ID]string

func (n names) of(id value.ID) *string {
	if name, ok := n[id]; ok {
		return &name
	}
	return nil
}

func plan(f LessonPlanForm) domain.Plan {
	p := domain.Plan{Subject: f.SubjectID, Grade: f.Grade, Title: f.Title, Meetings: f.Meetings, Goals: f.Goals, Steps: f.Steps, Assessment: f.Assessment, Shared: f.Shared,
		Materials: make([]domain.Material, len(f.Materials))}
	for i, m := range f.Materials {
		p.Materials[i] = domain.Material(m)
	}
	return p
}

func planBody(p domain.Plan, me value.ID, by names) LessonPlan {
	out := LessonPlan{ID: p.ID, Complete: p.Complete(), Archived: p.Archived, Mine: p.Author == me && me != (value.ID{}), AuthorName: by.of(p.Author), Version: p.Version,
		LessonPlanForm: LessonPlanForm{SubjectID: p.Subject, Grade: p.Grade, Title: p.Title, Meetings: p.Meetings, Goals: p.Goals, Steps: p.Steps, Assessment: p.Assessment, Shared: p.Shared,
			Materials: make([]LessonMaterial, len(p.Materials))}}
	for i, m := range p.Materials {
		out.Materials[i] = LessonMaterial(m)
	}
	return out
}

func assignment(f AssignmentText) domain.Assignment {
	return domain.Assignment{Title: f.Title, Topic: f.Topic, Instructions: f.Instructions, GivenOn: f.GivenOn, DueOn: f.DueOn, Scored: f.Scored, OnScreen: f.OnScreen}
}

func lineBody(l application.AssignmentLine, by names) AssignmentLine {
	return AssignmentLine{ID: l.ID, AssignmentText: AssignmentText{Title: l.Title, Topic: l.Topic, Instructions: l.Instructions, GivenOn: l.GivenOn, DueOn: l.DueOn, Scored: l.Scored, OnScreen: l.OnScreen},
		SemesterID: l.Semester, SubjectID: l.Subject, ClassGroupName: l.ClassName, StaffName: by.of(l.Staff), Mine: l.Mine, HandedIn: l.HandedIn, Missing: l.Missing, Unscored: l.Unscored,
		SentAt: l.SentAt, Recorded: l.Recorded, SentCurrent: l.SentVersion != nil && *l.SentVersion == l.Version, Version: l.Version}
}

func sheetBody(s application.AssignmentSheet, by names) Assignment {
	out := Assignment{AssignmentLine: lineBody(s.AssignmentLine, by), Items: make([]AssignmentPupil, len(s.Rows))}
	if s.Rubric != nil {
		out.Rubric = s.Rubric.Criteria
	}
	for i, r := range s.Rows {
		out.Items[i] = AssignmentPupil{PupilWork: PupilWork{StudentID: r.Pupil.ID, Score: r.Work.Score, Note: r.Work.Note}, Name: r.Pupil.Name, NIS: r.Pupil.NIS, Done: r.Done, Sent: handedIn(r.Answer)}
		if s.Rubric != nil {
			out.Items[i].Levels = s.Rubric.Levels[r.Pupil.ID]
		}
		if r.Work.State != "" {
			out.Items[i].State = &r.Work.State
		}
	}
	return out
}
