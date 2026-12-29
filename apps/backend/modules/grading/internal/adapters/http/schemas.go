package http

import (
	"math"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

type GradebookLine struct {
	TeachingID     value.ID   `json:"teachingId" format:"uuid" maxLength:"36"`
	SemesterID     value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	ClassGroupID   value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string     `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	SubjectName    string     `json:"subjectName" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Reporting      string     `json:"reporting" enum:"score,narrative" maxLength:"9"`
	StaffID        value.ID   `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName      *string    `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Mine           bool       `json:"mine" doc:"The caller teaches this subject and may change it."`
	Status         string     `json:"status" enum:"open,submitted" maxLength:"9"`
	Assessments    int32      `json:"assessments" minimum:"0" maximum:"40"`
	Pupils         int32      `json:"pupils" minimum:"0" maximum:"500"`
	Complete       int32      `json:"complete" minimum:"0" maximum:"500" doc:"Pupils with nothing left to fill in."`
	ReturnReason   string     `json:"returnReason" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why the subject came back, empty otherwise."`
	SubmittedAt    *time.Time `json:"submittedAt,omitempty" format:"date-time" maxLength:"35"`
	Version        int32      `json:"version" minimum:"0" maximum:"2147483647"`
}

func (GradebookLine) SchemaDescription() string {
	return "One subject of a class in a semester and how far its scores are."
}

type GradebookList struct {
	Items []GradebookLine `json:"items" maxItems:"500"`
}

type GradebookAssessment struct {
	ID     value.ID `json:"id" format:"uuid" maxLength:"36"`
	Title  string   `json:"title" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Topic  string   `json:"topic" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What it assessed, in words that fit a description."`
	Kind   string   `json:"kind" enum:"topic,semester" maxLength:"8"`
	Weight int32    `json:"weight" minimum:"1" maximum:"100"`
	// Sourced columns are filled from an assignment or an exam, so a rubric goes there instead.
	Sourced bool               `json:"sourced" doc:"Filled from an assignment or an exam."`
	Rubric  []domain.Criterion `json:"rubric,omitempty" maxItems:"10" doc:"The criteria this column is scored with."`
}

type PupilScore struct {
	AssessmentID value.ID `json:"assessmentId" format:"uuid" maxLength:"36"`
	Score        *int32   `json:"score,omitempty" minimum:"0" maximum:"100"`
	Remedial     *int32   `json:"remedial,omitempty" minimum:"0" maximum:"100" doc:"Score after remedial work. The higher of the two counts."`
	Excused      bool     `json:"excused" doc:"The pupil does not take this assessment."`
	Levels       []int32  `json:"levels,omitempty" maxItems:"10" minimum:"0" maximum:"5" doc:"The level chosen per criterion of the column's rubric, from 0."`
}

type GradebookPupil struct {
	StudentID           value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	Name                string       `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	NIS                 string       `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Scores              []PupilScore `json:"scores" maxItems:"40" doc:"Only what is recorded."`
	FinalScore          *int32       `json:"finalScore,omitempty" minimum:"0" maximum:"100"`
	ComposedDescription string       `json:"composedDescription" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Description         string       `json:"description" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The teacher's own words, empty when the composed ones stand."`
	Complete            bool         `json:"complete"`
}

type GradeStep struct {
	Grade string `json:"grade" maxLength:"2" pattern:"^([A-Ua-e]\\*?|[1-9])$"`
	From  int32  `json:"from" minimum:"0" maximum:"100" doc:"The lowest score with this grade."`
}

type Gradebook struct {
	GradebookLine
	ReportStatus string                `json:"reportStatus" enum:"draft,submitted,published" maxLength:"9" doc:"Scores change only while the class is a draft."`
	CanReturn    bool                  `json:"canReturn" doc:"The caller may open this submitted subject again."`
	Method       string                `json:"method" enum:"average,weighted" maxLength:"8"`
	Passing      int32                 `json:"passing" minimum:"1" maximum:"100"`
	Plan         []GradebookAssessment `json:"plan" maxItems:"40"`
	Grades       []GradeStep           `json:"grades,omitempty" maxItems:"10" doc:"The subject's Cambridge or IB scale from the best grade down. Absent without one."`
	Items        []GradebookPupil      `json:"items" maxItems:"500" doc:"Every pupil of the class, by name."`
}

type AssessmentForm struct {
	ID     *value.ID `json:"id,omitempty" format:"uuid" maxLength:"36" doc:"Absent for a new assessment."`
	Title  string    `json:"title" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Topic  string    `json:"topic" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Kind   string    `json:"kind" enum:"topic,semester" maxLength:"8"`
	Weight int32     `json:"weight" minimum:"1" maximum:"100"`
}

type GradebookPlan struct {
	Method      string           `json:"method" enum:"average,weighted" maxLength:"8"`
	Passing     int32            `json:"passing" minimum:"1" maximum:"100"`
	Assessments []AssessmentForm `json:"assessments" maxItems:"40"`
}

type ScoreEntry struct {
	StudentID    value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	AssessmentID value.ID `json:"assessmentId" format:"uuid" maxLength:"36"`
	Score        *int32   `json:"score,omitempty" minimum:"0" maximum:"100" doc:"Absent without excused clears the score."`
	Remedial     *int32   `json:"remedial,omitempty" minimum:"0" maximum:"100"`
	Excused      bool     `json:"excused,omitempty"`
	Levels       []int32  `json:"levels,omitempty" maxItems:"10" minimum:"0" maximum:"5" doc:"On a column with a rubric: the level per criterion, from 0. The score follows from them."`
}

type DescriptionEntry struct {
	StudentID   value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Description string   `json:"description" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Empty returns to the composed description."`
}

type ScoreChanges struct {
	Scores       []ScoreEntry       `json:"scores" maxItems:"4000"`
	Descriptions []DescriptionEntry `json:"descriptions" maxItems:"500"`
}

type GradingReason struct {
	Reason string `json:"reason" minLength:"5" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type ClassReportLine struct {
	ClassGroupID     value.ID   `json:"classGroupId" format:"uuid" maxLength:"36"`
	SemesterID       value.ID   `json:"semesterId" format:"uuid" maxLength:"36"`
	ClassGroupName   string     `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	GradeLevelName   string     `json:"gradeLevelName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	HomeroomName     *string    `json:"homeroomName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the class has no homeroom teacher."`
	Status           string     `json:"status" enum:"draft,submitted,published" maxLength:"9"`
	ReturnReason     string     `json:"returnReason" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Why the class came back, empty otherwise."`
	Subjects         int32      `json:"subjects" minimum:"0" maximum:"100"`
	SubjectsHandedIn int32      `json:"subjectsHandedIn" minimum:"0" maximum:"100"`
	SubmittedAt      *time.Time `json:"submittedAt,omitempty" format:"date-time" maxLength:"35"`
	PublishedAt      *time.Time `json:"publishedAt,omitempty" format:"date-time" maxLength:"35"`
	Version          int32      `json:"version" minimum:"0" maximum:"2147483647"`
}

func (ClassReportLine) SchemaDescription() string {
	return "The report cards of a class in a semester and whose turn it is."
}

type ClassReportList struct {
	Items []ClassReportLine `json:"items" maxItems:"500"`
}

type RegisterAbsences struct {
	Sick      int32 `json:"sick" minimum:"0" maximum:"400"`
	Excused   int32 `json:"excused" minimum:"0" maximum:"400"`
	Unexcused int32 `json:"unexcused" minimum:"0" maximum:"400"`
}

// ReportEntry is what the homeroom teacher fills in for a pupil.
type ReportEntry struct {
	StudentID    value.ID          `json:"studentId" format:"uuid" maxLength:"36"`
	Sick         *int32            `json:"sick,omitempty" minimum:"0" maximum:"200"`
	Excused      *int32            `json:"excused,omitempty" minimum:"0" maximum:"200"`
	Unexcused    *int32            `json:"unexcused,omitempty" minimum:"0" maximum:"200"`
	Note         string            `json:"note" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Cocurricular string            `json:"cocurricular" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Activities   []domain.Activity `json:"activities" maxItems:"6"`
	Height       *float64          `json:"height,omitempty" minimum:"30" maximum:"250" multipleOf:"0.1" doc:"Centimetres."`
	Weight       *float64          `json:"weight,omitempty" minimum:"3" maximum:"250" multipleOf:"0.1" doc:"Kilograms."`
	domain.Manners
}

type ReportPupil struct {
	ReportEntry
	Name     string            `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	NIS      string            `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Register *RegisterAbsences `json:"register,omitempty" doc:"Days away by the daily register, when it is complete and the class can still change."`
}

type ClassReport struct {
	ClassReportLine
	Mine    bool            `json:"mine" doc:"The caller may fill in this class."`
	Diniyah bool            `json:"diniyah" doc:"The class gets the report book of a madrasah diniyah takmiliyah, which needs conduct, diligence and cleanliness."`
	Books   []GradebookLine `json:"books" maxItems:"100"`
	Items   []ReportPupil   `json:"items" maxItems:"500" doc:"Every pupil of the class, by name."`
}

type ReportEntries struct {
	Items []ReportEntry `json:"items" minItems:"1" maxItems:"500" doc:"The pupils that changed, each whole."`
}

type ReportCard struct {
	StudentID    value.ID           `json:"studentId" format:"uuid" maxLength:"36"`
	SemesterID   value.ID           `json:"semesterId" format:"uuid" maxLength:"36"`
	ClassGroupID value.ID           `json:"classGroupId" format:"uuid" maxLength:"36"`
	Revision     int32              `json:"revision" minimum:"0" maximum:"32767" doc:"0 for a draft that was never issued."`
	IssuedOn     *value.Date        `json:"issuedOn,omitempty" format:"date" maxLength:"10" doc:"Absent for a draft."`
	Content      domain.CardContent `json:"content"`
}

func (ReportCard) SchemaDescription() string { return "A report card as it is printed." }

type ReportCards struct {
	Items []ReportCard `json:"items" maxItems:"500"`
}

func line(l application.BookLine, semester value.ID, names map[value.ID]string) GradebookLine {
	return GradebookLine{TeachingID: l.Teaching.ID, SemesterID: semester, ClassGroupID: l.Class.ID, ClassGroupName: l.Class.Name,
		SubjectName: l.Teaching.Subject, Reporting: l.Teaching.Reporting, StaffID: l.Teaching.Staff, StaffName: named(names, &l.Teaching.Staff),
		Mine: l.Mine, Status: l.Book.Status, Assessments: small(len(l.Book.Plan.Assessments)), Pupils: small(l.Pupils), Complete: small(l.Done),
		ReturnReason: l.Book.Reason, SubmittedAt: l.Book.SubmittedAt, Version: l.Book.Version}
}

func named(names map[value.ID]string, staff *value.ID) *string {
	if staff == nil {
		return nil
	}
	if name, ok := names[*staff]; ok {
		return &name
	}
	return nil
}

func small(n int) int32 { return int32(min(max(n, 0), math.MaxInt32)) }

func bookBody(s application.Sheet, names map[value.ID]string) Gradebook {
	out := Gradebook{GradebookLine: line(s.BookLine, s.Term.ID, names), ReportStatus: s.Report.Status, CanReturn: s.CanReturn, Method: s.Book.Plan.Method, Passing: s.Book.Plan.Passing,
		Plan: make([]GradebookAssessment, len(s.Book.Plan.Assessments)), Items: make([]GradebookPupil, len(s.Rows))}
	for i, a := range s.Book.Plan.Assessments {
		out.Plan[i] = GradebookAssessment{ID: a.ID, Title: a.Title, Topic: a.Topic, Kind: a.Kind, Weight: a.Weight, Sourced: a.Source != nil, Rubric: s.Rubrics[a.ID].Criteria}
	}
	for _, g := range s.Teaching.Grades {
		out.Grades = append(out.Grades, GradeStep{Grade: g.Name, From: g.From})
	}
	for i, r := range s.Rows {
		scores := []PupilScore{}
		for _, a := range s.Book.Plan.Assessments {
			if m, ok := r.Marks[a.ID]; ok {
				scores = append(scores, PupilScore{AssessmentID: a.ID, Score: m.Score, Remedial: m.Remedial, Excused: m.Excused, Levels: s.Rubrics[a.ID].Levels[r.Pupil.ID]})
			}
		}
		out.Items[i] = GradebookPupil{StudentID: r.Pupil.ID, Name: r.Pupil.Name, NIS: r.Pupil.NIS, Scores: scores, FinalScore: r.Final,
			ComposedDescription: r.Composed, Description: r.Text, Complete: r.Done}
	}
	return out
}

func reportLine(l application.ReportLine, semester value.ID, names map[value.ID]string) ClassReportLine {
	return ClassReportLine{ClassGroupID: l.Class.ID, SemesterID: semester, ClassGroupName: l.Class.Name, GradeLevelName: l.Class.Grade, HomeroomName: named(names, l.Class.Homeroom),
		Status: l.Report.Status, ReturnReason: l.Report.Reason, Subjects: small(l.Subjects), SubjectsHandedIn: small(l.HandedIn),
		SubmittedAt: l.Report.SubmittedAt, PublishedAt: l.Report.PublishedAt, Version: l.Report.Version}
}

func reportBody(s application.ReportSheet, names map[value.ID]string) ClassReport {
	out := ClassReport{ClassReportLine: reportLine(s.ReportLine, s.Term.ID, names), Mine: s.Mine, Diniyah: s.Diniyah, Books: make([]GradebookLine, len(s.Books)), Items: make([]ReportPupil, len(s.Pupils))}
	for i, b := range s.Books {
		out.Books[i] = line(b, s.Term.ID, names)
	}
	for i, p := range s.Pupils {
		e := p.Entry
		if e.Activities == nil {
			e.Activities = []domain.Activity{}
		}
		out.Items[i] = ReportPupil{Name: p.Pupil.Name, NIS: p.Pupil.NIS, ReportEntry: ReportEntry{StudentID: p.Pupil.ID, Sick: e.Sick, Excused: e.Excused, Unexcused: e.Unexcused,
			Note: e.Note, Cocurricular: e.Cocurricular, Activities: e.Activities, Height: domain.Tenths(e.Height), Weight: domain.Tenths(e.Weight), Manners: e.Manners}}
		if r := p.Register; r != nil {
			out.Items[i].Register = &RegisterAbsences{Sick: r.Sick, Excused: r.Excused, Unexcused: r.Unexcused}
		}
	}
	return out
}
