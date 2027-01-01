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
	Books    []ReadingBook  `json:"books" maxItems:"500" nullable:"false" doc:"Books pupils learn to read from, in order."`
	Today    value.Date     `json:"today" format:"date" maxLength:"10"`
}

type Verse struct {
	Surah int32 `json:"surah" minimum:"1" maximum:"114"`
	Ayah  int32 `json:"ayah" minimum:"1" maximum:"286"`
}

type VerseRange struct {
	First Verse `json:"first"`
	Last  Verse `json:"last"`
}

type ReadingBookForm struct {
	ID    *value.ID `json:"id,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"Absent for a new book."`
	Name  string    `json:"name" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Pages int32     `json:"pages" minimum:"1" maximum:"700"`
}

type ReadingBooksForm struct {
	Books []ReadingBookForm `json:"books" maxItems:"40" nullable:"false" doc:"In the order pupils read them."`
}

type ReadingBook struct {
	ID       value.ID `json:"id" format:"uuid" maxLength:"36"`
	Name     string   `json:"name" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Pages    int32    `json:"pages" minimum:"1" maximum:"700"`
	Archived bool     `json:"archived" doc:"No longer in the school's list; older records still name it."`
}

type BookPages struct {
	BookID value.ID `json:"bookId" format:"uuid" maxLength:"36"`
	First  int32    `json:"first" minimum:"1" maximum:"700"`
	Last   int32    `json:"last" minimum:"1" maximum:"700"`
}

type BookPage struct {
	BookID value.ID `json:"bookId" format:"uuid" maxLength:"36"`
	Page   int32    `json:"page" minimum:"1" maximum:"700"`
}

type ReadingPlace struct {
	Page    *BookPage `json:"page,omitempty" nullable:"false" doc:"Absent when the pupil reads the Quran."`
	Verse   *Verse    `json:"verse,omitempty" nullable:"false" doc:"Absent when the pupil reads a book."`
	TestDue bool      `json:"testDue" doc:"The book is read to its end, and its test is not passed yet."`
}

type GoalText struct {
	Learn *VerseRange `json:"learn,omitempty" nullable:"false" doc:"Verses to know by heart. A range that runs from a later to an earlier surah means those surahs as a whole."`
	Read  *BookPage   `json:"read,omitempty" nullable:"false" doc:"The page to reach."`
	By    value.Date  `json:"by" format:"date" maxLength:"10"`
}

type GoalForm struct {
	StudentIDs []value.ID `json:"studentIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"200" nullable:"false"`
	Goal       *GoalText  `json:"goal,omitempty" nullable:"false" doc:"Absent removes it."`
}

type Goal struct {
	GoalText
	Known int32 `json:"known" minimum:"0" maximum:"6236" doc:"Verses of the goal the pupil knows."`
	Size  int32 `json:"size" minimum:"0" maximum:"6236" doc:"Verses of the goal; 0 for a goal of reading only."`
}

type PupilTahfizh struct {
	StudentID   value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string       `json:"studentName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Verses      int32        `json:"verses" minimum:"0" maximum:"6236" doc:"Memorised, each verse once."`
	CompleteJuz int32        `json:"completeJuz" minimum:"0" maximum:"30"`
	HeardOn     *value.Date  `json:"heardOn,omitempty" format:"date" maxLength:"10" nullable:"false" doc:"The last day anybody heard the pupil. Absent for a pupil nobody heard yet."`
	Last        *DepositText `json:"last,omitempty" nullable:"false" doc:"The last verses from memory."`
	Next        *Verse       `json:"next,omitempty" nullable:"false" doc:"Where new memorisation goes on."`
	LastRead    *DepositText `json:"lastRead,omitempty" nullable:"false" doc:"The last pages or verses the pupil read."`
	ReadOn      ReadingPlace `json:"readOn"`
	Goal        *Goal        `json:"goal,omitempty" nullable:"false"`
}

type TahfizhProgress struct {
	ID       value.ID       `json:"id" format:"uuid" maxLength:"36" doc:"The circle or the class."`
	Name     string         `json:"name" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Pupils   []PupilTahfizh `json:"pupils" maxItems:"200" nullable:"false"`
	Juz      []JuzSpan      `json:"juz" minItems:"30" maxItems:"30" nullable:"false"`
	Books    []ReadingBook  `json:"books" maxItems:"500" nullable:"false" doc:"In order, those of older records included."`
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
	HeardOn value.Date  `json:"heardOn" format:"date" maxLength:"10"`
	Kind    string      `json:"kind" enum:"new,revision,earlier,reading" maxLength:"8" doc:"earlier: known before the school began to record. reading: not from memory."`
	Fluency string      `json:"fluency" enum:"fluent,hesitant,repeat" maxLength:"8"`
	Verses  *VerseRange `json:"verses,omitempty" nullable:"false" doc:"Absent when pages of a book were read."`
	Pages   *BookPages  `json:"pages,omitempty" nullable:"false" doc:"Only for reading, in place of verses."`
	Note    string      `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The family reads it."`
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

type JuzRange struct {
	First int32 `json:"first" minimum:"1" maximum:"30"`
	Last  int32 `json:"last" minimum:"1" maximum:"30"`
}

type TahfizhExamText struct {
	HeldOn value.Date `json:"heldOn" format:"date" maxLength:"10"`
	Juz    *JuzRange  `json:"juz,omitempty" nullable:"false" doc:"Absent for a test of a book."`
	BookID *value.ID  `json:"bookId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"The book that was tested, in place of juz."`
	Mark   int32      `json:"mark" minimum:"0" maximum:"100"`
	Passed bool       `json:"passed"`
	Note   string     `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The family reads it."`
}

type TahfizhExamForm struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	TahfizhExamText
}

type TahfizhExam struct {
	Certified bool     `json:"certified,omitempty" doc:"A valid paper is available to this child."`
	ID        value.ID `json:"id" format:"uuid" maxLength:"36"`
	TahfizhExamText
	StaffName  *string `json:"staffName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	VoidReason *string `json:"voidReason,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Present when the exam was voided."`
}

type TahfizhVoidForm struct {
	Reason string `json:"reason" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

// Memorisation is what staff and families read alike.
type Memorisation struct {
	Verses      int32         `json:"verses" minimum:"0" maximum:"6236" doc:"Memorised, each verse once."`
	CompleteJuz int32         `json:"completeJuz" minimum:"0" maximum:"30"`
	Juz         []JuzState    `json:"juz" minItems:"30" maxItems:"30" nullable:"false"`
	Goal        *Goal         `json:"goal,omitempty" nullable:"false"`
	Deposits    []Deposit     `json:"deposits" maxItems:"100" nullable:"false" doc:"Newest first."`
	Exams       []TahfizhExam `json:"exams" maxItems:"200" nullable:"false" doc:"Newest first."`
	Books       []ReadingBook `json:"books" maxItems:"500" nullable:"false" doc:"In order, those of older records included."`
	LastRead    *DepositText  `json:"lastRead,omitempty" nullable:"false" doc:"The last pages or verses the pupil read."`
	ReadOn      ReadingPlace  `json:"readOn"`
	Today       value.Date    `json:"today" format:"date" maxLength:"10"`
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
func (VerseRange) SchemaDescription() string      { return "Verses, the first and the last included." }
func (ReadingBookForm) SchemaDescription() string { return "A book of the list." }
func (ReadingBooksForm) SchemaDescription() string {
	return "The whole list. A book that is left out is archived."
}
func (ReadingBook) SchemaDescription() string  { return "A book pupils learn to read from." }
func (BookPages) SchemaDescription() string    { return "Pages of a book." }
func (BookPage) SchemaDescription() string     { return "A page of a book." }
func (ReadingPlace) SchemaDescription() string { return "Where a pupil goes on reading." }
func (GoalText) SchemaDescription() string {
	return "What a pupil should know by a day: at least one of the two."
}
func (GoalForm) SchemaDescription() string        { return "One goal for some pupils." }
func (Goal) SchemaDescription() string            { return "A goal and how far the pupil is." }
func (JuzRange) SchemaDescription() string        { return "Juz, the first and the last included." }
func (PupilTahfizh) SchemaDescription() string    { return "A pupil and how far they are." }
func (TahfizhProgress) SchemaDescription() string { return "The pupils of a circle or a class." }
func (JuzSpan) SchemaDescription() string {
	return "Where a juz begins and ends in the Indonesian standard mushaf."
}
func (JuzState) SchemaDescription() string        { return "What a pupil knows of one juz." }
func (DepositText) SchemaDescription() string     { return "What was heard." }
func (DepositForm) SchemaDescription() string     { return "What a pupil recited or read." }
func (Deposit) SchemaDescription() string         { return "A deposit of a pupil." }
func (TahfizhExamText) SchemaDescription() string { return "The result of an exam." }
func (TahfizhExamForm) SchemaDescription() string { return "The result of a pupil's exam." }
func (TahfizhExam) SchemaDescription() string     { return "An exam of one or more juz, or of a book." }
func (TahfizhVoidForm) SchemaDescription() string { return "Why the record is wrong." }
func (Memorisation) SchemaDescription() string    { return "What a pupil knows and reads." }
func (StudentTahfizh) SchemaDescription() string  { return "The memorisation of a pupil." }
func (ChildTahfizh) SchemaDescription() string    { return "The memorisation of the caller's child." }
