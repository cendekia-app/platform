package http

import (
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

type LetterForm struct {
	Kind       string    `json:"kind" enum:"letter,certificate" doc:"A certificate states facts about a pupil and needs no addressee."`
	Subject    string    `json:"subject" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Addressee  string    `json:"addressee" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Attachment string    `json:"attachment" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"What goes with the letter, as it prints. Empty for nothing."`
	Body       string    `json:"body" minLength:"1" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"Plain text. An empty line starts a paragraph."`
	StudentID  *value.ID `json:"studentId,omitempty" format:"uuid" maxLength:"36" doc:"The pupil the letter is about."`
}

// DocumentHead is the school as a document names it.
type DocumentHead struct {
	School      string `json:"school" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Number      string `json:"number" maxLength:"20" pattern:"^[^\\x00-\\x1f]*$" doc:"NPSN, or NSM without one. Empty when unknown."`
	Address     string `json:"address" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$"`
	Contact     string `json:"contact" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Phone, email and website."`
	Place       string `json:"place" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"Regency or city, printed before the date."`
	Principal   string `json:"principal" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when no principal is recorded."`
	PrincipalID string `json:"principalId" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Staff number with its kind."`
}

// DocumentPupil is a pupil as a document names them.
type DocumentPupil struct {
	ID         value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name       string     `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	NIS        string     `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	NISN       string     `json:"nisn" maxLength:"10" pattern:"^[0-9]*$"`
	BirthPlace string     `json:"birthPlace" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	BornOn     value.Date `json:"bornOn" format:"date" maxLength:"10"`
	ClassName  string     `json:"className" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty when the pupil had no class on that day."`
}

type LetterLine struct {
	ID          value.ID    `json:"id" format:"uuid" maxLength:"36"`
	Kind        string      `json:"kind" enum:"letter,certificate"`
	Subject     string      `json:"subject" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Addressee   string      `json:"addressee" maxLength:"300" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	StudentName *string     `json:"studentName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	State       string      `json:"state" enum:"draft,submitted,issued,void"`
	Reason      string      `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was returned or voided."`
	Number      *string     `json:"number,omitempty" maxLength:"40" pattern:"^[A-Z0-9/.-]+$" doc:"Absent until the principal issues it."`
	IssuedOn    *value.Date `json:"issuedOn,omitempty" format:"date" maxLength:"10"`
	Version     int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type LetterList struct {
	Items      []LetterLine `json:"items" maxItems:"100"`
	NextCursor *string      `json:"nextCursor,omitempty" format:"uuid" maxLength:"36"`
}

type Letter struct {
	LetterForm
	ID       value.ID       `json:"id" format:"uuid" maxLength:"36"`
	State    string         `json:"state" enum:"draft,submitted,issued,void"`
	Reason   string         `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was returned or voided."`
	Number   *string        `json:"number,omitempty" maxLength:"40" pattern:"^[A-Z0-9/.-]+$" doc:"Absent until the principal issues it."`
	IssuedOn *value.Date    `json:"issuedOn,omitempty" format:"date" maxLength:"10"`
	Head     DocumentHead   `json:"head" doc:"As issued. Of today until then."`
	Pupil    *DocumentPupil `json:"pupil,omitempty" doc:"As issued. Of today until then."`
	Version  int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type OfficeReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"500" pattern:"^[^\\x00-\\x1f]*[^\\x00-\\x20][^\\x00-\\x1f]*$"`
}

type IncomingLetterForm struct {
	ReceivedOn   value.Date `json:"receivedOn" format:"date" maxLength:"10"`
	WrittenOn    value.Date `json:"writtenOn" format:"date" maxLength:"10" doc:"The day the letter itself carries."`
	LetterNumber string     `json:"letterNumber" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The sender's own number. Empty when it has none."`
	Sender       string     `json:"sender" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Summary      string     `json:"summary" minLength:"1" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Addressee    string     `json:"addressee" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Who in the school deals with it."`
	Note         string     `json:"note" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type IncomingLetter struct {
	IncomingLetterForm
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Number  string   `json:"number" maxLength:"40" pattern:"^[A-Z0-9/.-]+$" doc:"The school's own sequence."`
	Version int32    `json:"version" minimum:"1" maximum:"2147483647"`
}

type IncomingLetterList struct {
	Items      []IncomingLetter `json:"items" maxItems:"100"`
	NextCursor *string          `json:"nextCursor,omitempty" format:"uuid" maxLength:"36"`
}

// TranscriptMark is a mark in whole hundredths, or null where there is none.
type TranscriptMark struct {
	Hundredths *int32 `json:"hundredths,omitempty" minimum:"0" maximum:"10000" doc:"7250 is 72,50. Absent when there is no mark yet."`
}

type GraduatePupilForm struct {
	StudentID value.ID         `json:"studentId" format:"uuid" maxLength:"36"`
	Graduated *bool            `json:"graduated,omitempty" doc:"Absent until the school decides."`
	Marks     []TranscriptMark `json:"marks" maxItems:"40" doc:"One per subject, in the same order."`
}

type GraduationForm struct {
	DecidedOn value.Date          `json:"decidedOn" format:"date" maxLength:"10" doc:"Day of the decision. It sets the school year."`
	ClassIDs  []value.ID          `json:"classIds" format:"uuid" maxLength:"36" minItems:"1" maxItems:"40" uniqueItems:"true"`
	Subjects  []string            `json:"subjects" maxItems:"40" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"As the transcript prints them, in order."`
	Pupils    []GraduatePupilForm `json:"pupils" maxItems:"1000" doc:"Pupils left out start without a decision."`
}

type GraduationLine struct {
	ID         value.ID   `json:"id" format:"uuid" maxLength:"36"`
	SchoolYear string     `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	DecidedOn  value.Date `json:"decidedOn" format:"date" maxLength:"10"`
	State      string     `json:"state" enum:"draft,submitted,issued"`
	Revision   int32      `json:"revision" minimum:"0" maximum:"2147483647"`
	Pupils     int32      `json:"pupils" minimum:"0" maximum:"100000"`
	Graduated  int32      `json:"graduated" minimum:"0" maximum:"100000"`
}

type GraduationList struct {
	Items []GraduationLine `json:"items" maxItems:"100"`
}

type Graduate struct {
	Pupil            DocumentPupil    `json:"pupil"`
	Graduated        *bool            `json:"graduated,omitempty" doc:"Absent until the school decides."`
	Marks            []TranscriptMark `json:"marks" maxItems:"40" doc:"One per subject, in the same order."`
	Average          *int32           `json:"average,omitempty" minimum:"0" maximum:"10000" doc:"Mean of the marks in hundredths. Absent while one is missing."`
	Missing          []string         `json:"missing" maxItems:"4" enum:"decision,mark,nisn,birth" maxLength:"8" doc:"What stops the documents of this pupil."`
	LetterNumber     *string          `json:"letterNumber,omitempty" maxLength:"40" pattern:"^[A-Z0-9/.-]+$" doc:"Number of the graduation letter."`
	TranscriptNumber *string          `json:"transcriptNumber,omitempty" maxLength:"40" pattern:"^[A-Z0-9/.-]+$"`
	DiplomaNumber    *string          `json:"diplomaNumber,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"From the ministry. Without it the transcript is a draft."`
}

type Graduation struct {
	ID         value.ID     `json:"id" format:"uuid" maxLength:"36"`
	SchoolYear string       `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	DecidedOn  value.Date   `json:"decidedOn" format:"date" maxLength:"10"`
	ClassIDs   []value.ID   `json:"classIds" format:"uuid" maxLength:"36" maxItems:"40"`
	Subjects   []string     `json:"subjects" maxItems:"40" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	State      string       `json:"state" enum:"draft,submitted,issued"`
	Reason     string       `json:"reason" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was returned."`
	Complete   bool         `json:"complete" doc:"Every document can be made."`
	Number     *string      `json:"number,omitempty" maxLength:"40" pattern:"^[A-Z0-9/.-]+$" doc:"Number of the decision."`
	Revision   int32        `json:"revision" minimum:"0" maximum:"2147483647" doc:"How often it was issued. From the second time on, documents say so."`
	IssuedOn   *value.Date  `json:"issuedOn,omitempty" format:"date" maxLength:"10" doc:"Day of the transcripts."`
	Head       DocumentHead `json:"head" doc:"As issued. Of the day of the decision until then."`
	Pupils     []Graduate   `json:"pupils" maxItems:"1000" doc:"By class and name."`
	Version    int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

type PupilGraduationFacts struct {
	SchoolYear       string     `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	DecidedOn        value.Date `json:"decidedOn" format:"date" maxLength:"10"`
	Average          *int32     `json:"average,omitempty" minimum:"0" maximum:"10000" doc:"Mean of the marks in hundredths."`
	LetterNumber     string     `json:"letterNumber" maxLength:"40" pattern:"^[A-Z0-9/.-]+$"`
	TranscriptNumber string     `json:"transcriptNumber" maxLength:"40" pattern:"^[A-Z0-9/.-]+$"`
	DiplomaNumber    *string    `json:"diplomaNumber,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
}

type PupilGraduation struct {
	Graduation *PupilGraduationFacts `json:"graduation,omitempty" doc:"Absent when no issued graduation has the pupil as a graduate."`
}

type AveragePupil struct {
	StudentID value.ID         `json:"studentId" format:"uuid" maxLength:"36"`
	Marks     []TranscriptMark `json:"marks" maxItems:"200" doc:"One per subject, in the same order."`
}

type ReportAverages struct {
	Subjects []string       `json:"subjects" maxItems:"200" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Pupils   []AveragePupil `json:"pupils" maxItems:"1000"`
}

type DiplomaNumber struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Number    string   `json:"number" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Empty removes it."`
}

type DiplomaNumbers struct {
	Numbers []DiplomaNumber `json:"numbers" minItems:"1" maxItems:"1000"`
}

func each[S, T any](in []S, f func(S) T) []T {
	out := make([]T, len(in))
	for i, x := range in {
		out[i] = f(x)
	}
	return out
}

// some leaves out an empty text.
func some(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func headBody(h *domain.Head) DocumentHead {
	if h == nil {
		return DocumentHead{}
	}
	return DocumentHead(*h)
}

func letterText(f LetterForm) domain.LetterText {
	return domain.LetterText{Kind: f.Kind, Subject: f.Subject, Addressee: f.Addressee, Attachment: f.Attachment, Body: f.Body, Student: f.StudentID}
}

func letterBody(l domain.Letter) Letter {
	out := Letter{
		LetterForm: LetterForm{Kind: l.Kind, Subject: l.Subject, Addressee: l.Addressee, Attachment: l.Attachment, Body: l.Body, StudentID: l.Student},
		ID:         l.ID, State: string(l.State), Reason: l.Reason, Number: some(l.Number), IssuedOn: l.IssuedOn, Head: headBody(l.Head), Version: l.Version,
	}
	if l.About != nil {
		out.Pupil = new(DocumentPupil(*l.About))
	}
	return out
}

func letterList(p application.LetterPage) LetterList {
	out := LetterList{Items: each(p.Items, func(l domain.Letter) LetterLine {
		line := LetterLine{ID: l.ID, Kind: l.Kind, Subject: l.Subject, Addressee: l.Addressee, State: string(l.State), Reason: l.Reason, Number: some(l.Number), IssuedOn: l.IssuedOn, Version: l.Version}
		if l.Student != nil {
			line.StudentName = some(p.Pupils[*l.Student].Name)
		}
		return line
	})}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func incoming(f IncomingLetterForm) domain.Incoming {
	return domain.Incoming{ReceivedOn: f.ReceivedOn, WrittenOn: f.WrittenOn, LetterNumber: f.LetterNumber, Sender: f.Sender, Summary: f.Summary, Addressee: f.Addressee, Note: f.Note}
}

func incomingBody(i domain.Incoming) IncomingLetter {
	return IncomingLetter{ID: i.ID, Number: i.Number, Version: i.Version, IncomingLetterForm: IncomingLetterForm{
		ReceivedOn: i.ReceivedOn, WrittenOn: i.WrittenOn, LetterNumber: i.LetterNumber, Sender: i.Sender, Summary: i.Summary, Addressee: i.Addressee, Note: i.Note,
	}}
}

func incomingList(p application.IncomingPage) IncomingLetterList {
	out := IncomingLetterList{Items: each(p.Items, incomingBody)}
	if p.More {
		out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
	}
	return out
}

func marksIn(marks []TranscriptMark) []*int32 {
	return each(marks, func(m TranscriptMark) *int32 { return m.Hundredths })
}
func marksBody(marks []*int32) []TranscriptMark {
	return each(marks, func(m *int32) TranscriptMark { return TranscriptMark{m} })
}

func graduationForm(f GraduationForm) application.GraduationForm {
	return application.GraduationForm{DecidedOn: f.DecidedOn, Classes: f.ClassIDs, Subjects: f.Subjects, Pupils: each(f.Pupils, func(p GraduatePupilForm) domain.Graduate {
		return domain.Graduate{Pupil: domain.Pupil{ID: p.StudentID}, Graduated: p.Graduated, Marks: marksIn(p.Marks)}
	})}
}

func graduationBody(g domain.Graduation) Graduation {
	return Graduation{
		ID: g.ID, SchoolYear: g.YearName, DecidedOn: g.DecidedOn, ClassIDs: g.Classes, Subjects: g.Subjects, State: string(g.State), Reason: g.Reason, Complete: g.Complete(),
		Number: some(g.Number), Revision: g.Revision, IssuedOn: g.IssuedOn, Head: headBody(g.Head), Version: g.Version,
		Pupils: each(g.Pupils, func(p domain.Graduate) Graduate {
			return Graduate{
				Pupil: DocumentPupil(p.Pupil), Graduated: p.Graduated, Marks: marksBody(p.Marks), Average: p.Average(), Missing: append([]string{}, p.Missing()...),
				LetterNumber: some(p.LetterNumber), TranscriptNumber: some(p.TranscriptNumber), DiplomaNumber: some(p.Diploma),
			}
		}),
	}
}

func pupilGraduation(g domain.Graduation) PupilGraduation {
	if len(g.Pupils) == 0 {
		return PupilGraduation{}
	}
	p := g.Pupils[0]
	return PupilGraduation{Graduation: &PupilGraduationFacts{
		SchoolYear: g.YearName, DecidedOn: g.DecidedOn, Average: p.Average(), LetterNumber: p.LetterNumber, TranscriptNumber: p.TranscriptNumber, DiplomaNumber: some(p.Diploma),
	}}
}

func graduationList(rows []application.GraduationLine) GraduationList {
	return GraduationList{Items: each(rows, func(g application.GraduationLine) GraduationLine {
		return GraduationLine{ID: g.ID, SchoolYear: g.YearName, DecidedOn: g.DecidedOn, State: string(g.State), Revision: g.Revision, Pupils: g.Total, Graduated: g.Passed}
	})}
}

func averagesBody(a application.Averages) ReportAverages {
	out := ReportAverages{Subjects: append([]string{}, a.Subjects...), Pupils: make([]AveragePupil, 0, len(a.Marks))}
	for id, marks := range a.Marks {
		out.Pupils = append(out.Pupils, AveragePupil{StudentID: id, Marks: marksBody(marks)})
	}
	return out
}
