package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type TahfizhNamed struct {
	ID   value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type HalaqahForm struct {
	Name       string     `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	StaffID    value.ID   `json:"staffId" format:"uuid" maxLength:"36" doc:"The teacher who hears the pupils."`
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" maxItems:"60" nullable:"false"`
}

type HalaqahChange struct {
	HalaqahForm
	Archived bool `json:"archived" doc:"Lets every pupil go."`
}

type Halaqah struct {
	ID        value.ID       `json:"id" format:"uuid" maxLength:"36"`
	Name      string         `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	StaffID   value.ID       `json:"staffId" format:"uuid" maxLength:"36"`
	StaffName string         `json:"staffName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the staff record is gone."`
	Pupils    []TahfizhNamed `json:"pupils" maxItems:"60" nullable:"false"`
	Archived  bool           `json:"archived"`
	Version   int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type Halaqahs struct {
	Halaqahs []Halaqah      `json:"halaqahs" maxItems:"500" nullable:"false"`
	Classes  []TahfizhNamed `json:"classes" maxItems:"200" nullable:"false" doc:"Classes the caller leads."`
	Today    value.Date     `json:"today" format:"date" maxLength:"10"`
}

type Verse struct {
	Surah int32 `json:"surah" minimum:"1" maximum:"114"`
	Ayah  int32 `json:"ayah" minimum:"1" maximum:"286"`
}

type Goal struct {
	Juz int32      `json:"juz" minimum:"1" maximum:"30"`
	By  value.Date `json:"by" format:"date" maxLength:"10"`
}

type GoalForm struct {
	Goal *Goal `json:"goal,omitempty" nullable:"false" doc:"Absent removes it."`
}

type PupilTahfizh struct {
	StudentID   value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string       `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Verses      int32        `json:"verses" minimum:"0" maximum:"6236" doc:"Memorised, each verse once."`
	CompleteJuz int32        `json:"completeJuz" minimum:"0" maximum:"30"`
	Last        *DepositText `json:"last,omitempty" nullable:"false" doc:"Absent for a pupil nobody heard yet."`
	Next        *Verse       `json:"next,omitempty" nullable:"false" doc:"Where new memorisation goes on."`
	Goal        *Goal        `json:"goal,omitempty" nullable:"false"`
}

type TahfizhProgress struct {
	ID       value.ID       `json:"id" format:"uuid" maxLength:"36" doc:"The circle or the class."`
	Name     string         `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Pupils   []PupilTahfizh `json:"pupils" maxItems:"200" nullable:"false"`
	Juz      []JuzSpan      `json:"juz" minItems:"30" maxItems:"30" nullable:"false"`
	CanWrite bool           `json:"canWrite"`
	Today    value.Date     `json:"today" format:"date" maxLength:"10"`
}

type JuzSpan struct {
	Juz   int32 `json:"juz" minimum:"1" maximum:"30"`
	First Verse `json:"first"`
	Last  Verse `json:"last"`
}

type JuzState struct {
	JuzSpan
	Memorised int32       `json:"memorised" minimum:"0" maximum:"6236" doc:"Verses."`
	Size      int32       `json:"size" minimum:"1" maximum:"6236" doc:"Verses."`
	RevisedOn *value.Date `json:"revisedOn,omitempty" format:"date" maxLength:"10" nullable:"false"`
}

type DepositText struct {
	HeardOn value.Date `json:"heardOn" format:"date" maxLength:"10"`
	Kind    string     `json:"kind" enum:"new,revision,earlier" maxLength:"8" doc:"earlier: known before the school began to record."`
	Fluency string     `json:"fluency" enum:"fluent,hesitant,repeat" maxLength:"8"`
	First   Verse      `json:"first"`
	Last    Verse      `json:"last"`
	Note    string     `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The family reads it."`
}

type DepositForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	DepositText
}

type Deposit struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	DepositText
	StaffName  *string   `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	RecordedAt time.Time `json:"recordedAt" maxLength:"40"`
	VoidReason *string   `json:"voidReason,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Present when the deposit was voided."`
}

type JuzExamText struct {
	HeldOn   value.Date `json:"heldOn" format:"date" maxLength:"10"`
	FirstJuz int32      `json:"firstJuz" minimum:"1" maximum:"30"`
	LastJuz  int32      `json:"lastJuz" minimum:"1" maximum:"30"`
	Mark     int32      `json:"mark" minimum:"0" maximum:"100"`
	Passed   bool       `json:"passed"`
	Note     string     `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The family reads it."`
}

type JuzExamForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	JuzExamText
}

type JuzExam struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	JuzExamText
	StaffName  *string `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	VoidReason *string `json:"voidReason,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Present when the exam was voided."`
}

type TahfizhVoidForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

// Memorisation is what staff and families read alike.
type Memorisation struct {
	Verses      int32      `json:"verses" minimum:"0" maximum:"6236" doc:"Memorised, each verse once."`
	CompleteJuz int32      `json:"completeJuz" minimum:"0" maximum:"30"`
	Juz         []JuzState `json:"juz" minItems:"30" maxItems:"30" nullable:"false"`
	Goal        *Goal      `json:"goal,omitempty" nullable:"false"`
	Deposits    []Deposit  `json:"deposits" maxItems:"100" nullable:"false" doc:"Newest first."`
	Exams       []JuzExam  `json:"exams" maxItems:"200" nullable:"false" doc:"Newest first."`
	Today       value.Date `json:"today" format:"date" maxLength:"10"`
}

type StudentTahfizh struct {
	StudentID   value.ID      `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string        `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Halaqah     *TahfizhNamed `json:"halaqah,omitempty" nullable:"false" doc:"Absent for a pupil in no circle."`
	TeacherName *string       `json:"teacherName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" nullable:"false" doc:"Who teaches the circle."`
	Next        *Verse        `json:"next,omitempty" nullable:"false" doc:"Where new memorisation goes on."`
	CanWrite    bool          `json:"canWrite"`
	Memorisation
}

type ChildTahfizh struct{ Memorisation }

func (TahfizhNamed) SchemaDescription() string    { return "A pupil, a class or a circle." }
func (HalaqahForm) SchemaDescription() string     { return "A circle and who is in it." }
func (HalaqahChange) SchemaDescription() string   { return "The whole circle." }
func (Halaqah) SchemaDescription() string         { return "A circle of pupils with their teacher." }
func (Halaqahs) SchemaDescription() string        { return "What the caller may open." }
func (Verse) SchemaDescription() string           { return "A verse of the Quran." }
func (Goal) SchemaDescription() string            { return "Juz to know by a day." }
func (GoalForm) SchemaDescription() string        { return "What a pupil aims for." }
func (PupilTahfizh) SchemaDescription() string    { return "A pupil and how far they are." }
func (TahfizhProgress) SchemaDescription() string { return "The pupils of a circle or a class." }
func (JuzSpan) SchemaDescription() string {
	return "Where a juz begins and ends in the Indonesian standard mushaf."
}
func (JuzState) SchemaDescription() string        { return "What a pupil knows of one juz." }
func (DepositText) SchemaDescription() string     { return "Verses that were heard." }
func (DepositForm) SchemaDescription() string     { return "Verses that a pupil recited." }
func (Deposit) SchemaDescription() string         { return "A deposit of a pupil." }
func (JuzExamText) SchemaDescription() string     { return "The result of an exam." }
func (JuzExamForm) SchemaDescription() string     { return "The result of a pupil's exam." }
func (JuzExam) SchemaDescription() string         { return "An exam of one or more juz." }
func (TahfizhVoidForm) SchemaDescription() string { return "Why the record is wrong." }
func (Memorisation) SchemaDescription() string    { return "What a pupil knows." }
func (StudentTahfizh) SchemaDescription() string  { return "The memorisation of a pupil." }
func (ChildTahfizh) SchemaDescription() string    { return "The memorisation of the caller's child." }
