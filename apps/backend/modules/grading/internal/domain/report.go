package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Person is the signed-in caller; Staff is zero when the account has no staff record.
type Person struct {
	Account, Staff value.ID
	At             time.Time
}

type Activity struct {
	Name   string `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Remark string `json:"remark" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

func (Activity) SchemaDescription() string {
	return "An extracurricular activity and how the pupil did in it."
}

// Entry is what the homeroom teacher adds for a pupil. Height and weight are in tenths.
type Entry struct {
	Student                  value.ID
	Sick, Excused, Unexcused *int32
	Note, Cocurricular       string
	Activities               []Activity
	Height, Weight           *int32
	Manners
}

// Counted reports whether the days away are filled in.
func (e Entry) Counted() bool { return e.Sick != nil && e.Excused != nil && e.Unexcused != nil }

// Clean trims the texts and refuses numbers no semester has.
func (e Entry) Clean() (Entry, error) {
	for _, days := range []*int32{e.Sick, e.Excused, e.Unexcused} {
		if days != nil && (*days < 0 || *days > 200) {
			return e, &FieldError{"body.pupils", "Jumlah hari antara 0 dan 200"}
		}
	}
	e.Note, e.Cocurricular = strings.TrimSpace(e.Note), strings.TrimSpace(e.Cocurricular)
	rows := make([]Activity, 0, len(e.Activities))
	for _, a := range e.Activities {
		a.Name, a.Remark = strings.TrimSpace(a.Name), strings.TrimSpace(a.Remark)
		if a.Name == "" {
			return e, &FieldError{"body.pupils", "Isi nama setiap ekstrakurikuler"}
		}
		rows = append(rows, a)
	}
	e.Activities = rows
	return e, nil
}

// Report is the state of a class in a semester. Version 0 means nobody has written it yet.
type Report struct {
	ID, Class, Semester      value.ID
	Status, Reason           string
	Version                  int32
	SubmittedAt, PublishedAt *time.Time
}

// CardSubject is one line of a report card.
type CardSubject struct {
	Name               string `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Category           string `json:"category" enum:"general,religion,elective,local" maxLength:"8"`
	Reporting          string `json:"reporting" enum:"score,narrative" maxLength:"9"`
	Score              *int32 `json:"score,omitempty" minimum:"0" maximum:"100" doc:"Absent for a narrative, and when no assessment counts for the pupil."`
	NameArabic         string `json:"nameArabic,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Letter             string `json:"letter,omitempty" enum:"A,B,C,D" maxLength:"1" doc:"Only in an MDT."`
	NameEnglish        string `json:"nameEnglish,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Makes the card print in Indonesian and English."`
	Grade              string `json:"grade,omitempty" enum:"A*,A,B,C,D,E,F,G,U,a,b,c,d,e,9,8,7,6,5,4,3,2,1" maxLength:"2" doc:"The score on the scale of Cambridge or the IB."`
	Scale              string `json:"scale,omitempty" enum:"igcse,igcse_9_1,as_level,a_level,ib_myp,ib_dp" maxLength:"9"`
	DescriptionEnglish string `json:"descriptionEnglish,omitempty" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Absent when the teacher wrote the description."`
	ClassAverage       *int32 `json:"classAverage,omitempty" minimum:"0" maximum:"100" doc:"Only in an MDT, and only when at least five pupils have a score."`
	Description        string `json:"description" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

func (CardSubject) SchemaDescription() string {
	return "A subject with its final score and description."
}

// CardContent is everything a report card shows. It is stored as it was issued.
type CardContent struct {
	SchoolName   string        `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolNumber string        `json:"schoolNumber" maxLength:"20" pattern:"^[^\\x00-\\x1f]*$" doc:"NPSN, or NSM without one. Empty when unknown."`
	Address      string        `json:"address" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Name         string        `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	NIS          string        `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	NISN         string        `json:"nisn" maxLength:"10" pattern:"^[0-9]*$"`
	ClassName    string        `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Phase        string        `json:"phase" maxLength:"10" pattern:"^[A-Za-z]*$" doc:"Learning phase, empty when the grade has none."`
	SchoolYear   string        `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	Semester     int32         `json:"semester" minimum:"1" maximum:"2"`
	Subjects     []CardSubject `json:"subjects" maxItems:"100"`
	Cocurricular string        `json:"cocurricular" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Activities   []Activity    `json:"activities" maxItems:"6"`
	Sick         int32         `json:"sick" minimum:"0" maximum:"200"`
	Excused      int32         `json:"excused" minimum:"0" maximum:"200"`
	Unexcused    int32         `json:"unexcused" minimum:"0" maximum:"200"`
	Note         string        `json:"note" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Height       *float64      `json:"height,omitempty" minimum:"30" maximum:"250" doc:"Centimetres."`
	Weight       *float64      `json:"weight,omitempty" minimum:"3" maximum:"250" doc:"Kilograms."`
	Homeroom     string        `json:"homeroom" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the class has no homeroom teacher."`
	Principal    string        `json:"principal" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when no principal is recorded."`
	HomeroomID   string        `json:"homeroomId,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff number with its kind, as it prints under the name."`
	PrincipalID  string        `json:"principalId,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff number with its kind, as it prints under the name."`
	Place        string        `json:"place,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Regency or city, printed before the date."`
	Diniyah      bool          `json:"diniyah,omitempty" doc:"The card is the report book of a madrasah diniyah takmiliyah."`
	Manners
}

func (CardContent) SchemaDescription() string { return "Everything a report card shows." }

// Card is an issued report card, or a draft with revision 0.
type Card struct {
	Student, Semester, Class value.ID
	Revision                 int32
	IssuedOn                 value.Date
	Content                  CardContent
}

// Phase is the learning phase of a grade in the national curriculum, empty when the school names its grades otherwise
// or teaches outside that curriculum.
func Phase(level, grade string) string {
	if Diniyah(level) {
		return ""
	}
	if level == "tk" || level == "ra" {
		return "Fondasi"
	}
	n, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(grade, "Kelas ")))
	if err != nil || n < 1 || n > 13 {
		return ""
	}
	return []string{"A", "A", "B", "B", "C", "C", "D", "D", "D", "E", "F", "F", "F"}[n-1]
}

// Tenths turns a stored measure into centimetres or kilograms.
func Tenths(v *int32) *float64 {
	if v == nil {
		return nil
	}
	f := float64(*v) / 10
	return &f
}
