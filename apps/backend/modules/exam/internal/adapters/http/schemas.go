package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

type ExamMedia struct {
	FileID value.ID `json:"fileId" format:"uuid" maxLength:"36"`
	Alt    string   `json:"alt" minLength:"1" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What it shows or says, for who cannot see or hear it. It should not give the answer away."`
}

type ExamOption struct {
	Text    string     `json:"text" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"An answer to choose, a statement to judge, or the left side of a pair."`
	Correct bool       `json:"correct" doc:"The key of a choice, or a statement that is true."`
	Match   string     `json:"match,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"The right side of a pair, only for match."`
	Picture *ExamMedia `json:"picture,omitempty" doc:"With one, the text may be empty."`
}

type ExamQuestionForm struct {
	SubjectID      value.ID     `json:"subjectId" format:"uuid" maxLength:"36"`
	Grade          string       `json:"grade" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Grade level name."`
	Topic          string       `json:"topic" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Indicator      string       `json:"indicator" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What the question shows a pupil can do, for the blueprint."`
	Kind           string       `json:"kind" enum:"choice,multiple,statement,match,short,essay" maxLength:"9"`
	Passage        string       `json:"passage" maxLength:"6000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"A text the question is about."`
	PassagePicture *ExamMedia   `json:"passagePicture,omitempty"`
	Text           string       `json:"text" minLength:"1" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Picture        *ExamMedia   `json:"picture,omitempty"`
	Audio          *ExamMedia   `json:"audio,omitempty" doc:"A sound to listen to."`
	Options        []ExamOption `json:"options" maxItems:"10"`
	Guide          string       `json:"guide" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$" doc:"The answer of a short question, how to mark an essay, or why the key is right."`
	Shared         bool         `json:"shared" doc:"Other teachers of the subject may read and use it."`
}

type ExamFileUpload struct {
	Data []byte `json:"data" minLength:"1" maxLength:"5600000" format:"byte" contentEncoding:"base64" doc:"A PNG, JPEG or WebP picture up to 1 MB, or an MP3, M4A, OGG or WAV sound up to 4 MB."`
}

type ExamFileLine struct {
	ID        value.ID `json:"id" format:"uuid" maxLength:"36"`
	MediaType string   `json:"mediaType" maxLength:"20" pattern:"^[a-z0-9/]*$"`
}

type ExamFile struct {
	ExamFileLine
	Data []byte `json:"data" maxLength:"5600000" format:"byte" contentEncoding:"base64"`
}

type ExamQuestionUpdate struct {
	ExamQuestionForm
	Archived bool `json:"archived"`
}

type ExamQuestionBatch struct {
	Items []ExamQuestionForm `json:"items" minItems:"1" maxItems:"100" doc:"Saved as a whole or not at all."`
}

type ExamQuestion struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	ExamQuestionForm
	Key        string  `json:"key" maxLength:"10" pattern:"^[A-J]*S?[A-JS]*$" doc:"The right answer in letters, empty for short answers and essays. Statements use B for true and S for false."`
	Archived   bool    `json:"archived"`
	Mine       bool    `json:"mine" doc:"The caller wrote it and may change it."`
	AuthorName *string `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Version    int32   `json:"version" minimum:"1" maximum:"2147483647"`
}

type ExamQuestionPage struct {
	Items      []ExamQuestion `json:"items" maxItems:"100"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type ExamPaperForm struct {
	SubjectID    value.ID `json:"subjectId" format:"uuid" maxLength:"36" doc:"Fixed once the exam exists."`
	Grade        string   `json:"grade" minLength:"1" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	Title        string   `json:"title" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Minutes      int32    `json:"minutes" minimum:"5" maximum:"300"`
	Instructions string   `json:"instructions" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
	Shared       bool     `json:"shared" doc:"Other teachers of the subject may give the final exam to their classes."`
}

type ExamPick struct {
	QuestionID value.ID `json:"questionId" format:"uuid" maxLength:"36"`
	Points     int32    `json:"points" minimum:"1" maximum:"100" doc:"Per line for statements and pairs, otherwise per question."`
}

type ExamPaperUpdate struct {
	ExamPaperForm
	Items []ExamPick `json:"items" maxItems:"100" doc:"Every question in order."`
}

type ExamScreenForm struct {
	OpensAt  time.Time `json:"opensAt" format:"date-time" maxLength:"35" doc:"Its day is the day of the exam."`
	ClosesAt time.Time `json:"closesAt" format:"date-time" maxLength:"35" doc:"At least the minutes of the exam later, and at most 14 days."`
	Shuffled bool      `json:"shuffled" doc:"Each pupil gets the questions and options in another order."`
	Guard    string    `json:"guard,omitempty" enum:"none,focus,locked" default:"none" maxLength:"6" doc:"focus: full screen, a code that changes, and an exam that locks when a pupil keeps leaving it. locked: also only in Safe Exam Browser, where the school uses it."`
}

type ExamScreen struct {
	ExamScreenForm
	Code string `json:"code" maxLength:"6" pattern:"^[A-HJKMNP-Z2-9]{6}$" doc:"Announced in the room. Pupils type it to begin. In a guarded exam it changes every five minutes."`
}

type ExamBrowserFile struct {
	File []byte `json:"file" maxLength:"20000" format:"byte" contentEncoding:"base64" doc:"A .seb file."`
}

type ExamSittingLine struct {
	ID             value.ID    `json:"id" format:"uuid" maxLength:"36"`
	ClassGroupID   value.ID    `json:"classGroupId" format:"uuid" maxLength:"36"`
	ClassGroupName string      `json:"classGroupName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	SemesterID     value.ID    `json:"semesterId" format:"uuid" maxLength:"36"`
	HeldOn         value.Date  `json:"heldOn" format:"date" maxLength:"10"`
	Screen         *ExamScreen `json:"screen,omitempty" doc:"Absent when the class takes it on paper."`
	Started        int32       `json:"started" minimum:"0" maximum:"500" doc:"Pupils who started on screen or with anything recorded."`
	Mine           bool        `json:"mine" doc:"The caller teaches this class and may record answers."`
	SentAt         *time.Time  `json:"sentAt,omitempty" format:"date-time" maxLength:"35" doc:"When the results last went to the grade book."`
	SentCurrent    bool        `json:"sentCurrent" doc:"Nothing changed since the results were sent."`
	Version        int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type ExamPaperLine struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	ExamPaperForm
	Status     string            `json:"status" enum:"draft,final" maxLength:"5"`
	Mine       bool              `json:"mine" doc:"The caller wrote it and may change it."`
	AuthorName *string           `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	Sittings   []ExamSittingLine `json:"sittings" maxItems:"200" doc:"The classes the caller may see."`
	CreatedAt  time.Time         `json:"createdAt" format:"date-time" maxLength:"35"`
	Version    int32             `json:"version" minimum:"1" maximum:"2147483647"`
}

type ExamPaperPage struct {
	Items      []ExamPaperLine `json:"items" maxItems:"50"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"36" pattern:"^[0-9a-f-]*$" nullable:"false"`
}

type ExamItem struct {
	Number    int32               `json:"number" minimum:"1" maximum:"100"`
	Points    int32               `json:"points" minimum:"1" maximum:"100"`
	MaxPoints int32               `json:"maxPoints" minimum:"1" maximum:"1000" doc:"What a pupil can earn, with every line counted."`
	Question  ExamQuestion        `json:"question" doc:"The bank's question while the exam is a draft, the exam's own copy once it is final."`
	Rubric    []grading.Criterion `json:"rubric,omitempty" maxItems:"10" doc:"In a sitting: the criteria this essay is scored with for this class."`
}

type ExamPaper struct {
	ExamPaperLine
	MaxPoints int32      `json:"maxPoints" minimum:"0" maximum:"100000"`
	Items     []ExamItem `json:"items" maxItems:"100"`
}

type ExamSittingForm struct {
	TeachingID value.ID `json:"teachingId" format:"uuid" maxLength:"36" doc:"A class in which the caller teaches the subject."`
	SemesterID value.ID `json:"semesterId" format:"uuid" maxLength:"36"`
	ExamArrangement
}

type ExamArrangement struct {
	HeldOn value.Date      `json:"heldOn" format:"date" maxLength:"10" doc:"On screen it follows the opening time."`
	Screen *ExamScreenForm `json:"screen,omitempty" doc:"Absent for an exam on paper."`
}

type ExamText struct {
	Number int32  `json:"number" minimum:"1" maximum:"100"`
	Text   string `json:"text" maxLength:"10000" pattern:"^[^\\x00-\\x08\\x0b\\x0c\\x0e-\\x1f]*$"`
}

type ExamSeat struct {
	StartedAt  time.Time  `json:"startedAt" format:"date-time" maxLength:"35"`
	EndsAt     time.Time  `json:"endsAt" format:"date-time" maxLength:"35"`
	FinishedAt *time.Time `json:"finishedAt,omitempty" format:"date-time" maxLength:"35" doc:"Absent while working, and when the time ran out."`
	Over       bool       `json:"over"`
	Away       int32      `json:"away" minimum:"0" maximum:"999" doc:"How often the pupil left the exam."`
	Signals    int32      `json:"signals" minimum:"0" maximum:"999" doc:"What else happened, such as pasted text or another device."`
	Connected  bool       `json:"connected" doc:"The device was heard from within the last minute."`
	HeldAt     *time.Time `json:"heldAt,omitempty" format:"date-time" maxLength:"35" doc:"Locked since then, until a teacher lets the pupil go on."`
	Trace      int32      `json:"trace" minimum:"0" maximum:"2147483647" doc:"Makes the hidden mark on the screen of this pupil, to find whose screen a leaked picture shows."`
}

type ExamSeatRelease struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
}

type ExamSeatEvent struct {
	ID         value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Kind       string    `json:"kind" enum:"left,windowed,copied,pasted,inserted,screens,moved,held,released" maxLength:"8"`
	Seconds    *int32    `json:"seconds,omitempty" minimum:"0" maximum:"36000" doc:"How long it lasted, once that is known."`
	HappenedAt time.Time `json:"happenedAt" format:"date-time" maxLength:"35"`
}

type ExamSeatEvents struct {
	Items []ExamSeatEvent `json:"items" maxItems:"600" doc:"The newest first. They prove nothing by themselves."`
}

type ExamSeatProgress struct {
	StudentID   value.ID  `json:"studentId" format:"uuid" maxLength:"36"`
	Name        string    `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Absent      bool      `json:"absent"`
	Answered    int32     `json:"answered" minimum:"0" maximum:"100"`
	SecondsLeft int32     `json:"secondsLeft" minimum:"0" maximum:"10000000"`
	Seat        *ExamSeat `json:"seat,omitempty" doc:"Absent until the pupil starts."`
}

type ExamProgress struct {
	ExamSittingLine
	Title     string             `json:"title" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Minutes   int32              `json:"minutes" minimum:"5" maximum:"300"`
	Questions int32              `json:"questions" minimum:"0" maximum:"100"`
	Items     []ExamSeatProgress `json:"items" maxItems:"500" doc:"Every pupil of the class, by name."`
}

type ExamExtraTime struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Minutes   int32    `json:"minutes" minimum:"1" maximum:"180" doc:"Counted from now, or from the end of the pupil when that is later."`
}

type ExamAnswer struct {
	Number int32   `json:"number" minimum:"1" maximum:"100"`
	Answer string  `json:"answer" maxLength:"10" pattern:"^[A-Z-]*$" doc:"Letters of the paper, - for a question left blank, empty when a teacher marks the kind."`
	Points int32   `json:"points" minimum:"0" maximum:"1000"`
	Levels []int32 `json:"levels,omitempty" maxItems:"10" minimum:"0" maximum:"5" doc:"The level chosen per criterion of the question's rubric, from 0."`
}

type ExamPupil struct {
	StudentID value.ID     `json:"studentId" format:"uuid" maxLength:"36"`
	Name      string       `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	NIS       string       `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$"`
	Absent    bool         `json:"absent"`
	Answers   []ExamAnswer `json:"answers" maxItems:"100" doc:"Only what is recorded, in paper order."`
	Texts     []ExamText   `json:"texts" maxItems:"100" doc:"What the pupil wrote on screen to short and essay questions, once finished."`
	Seat      *ExamSeat    `json:"seat,omitempty" doc:"Absent for a pupil who did not start on screen."`
	Complete  bool         `json:"complete"`
	Mark      *int32       `json:"mark,omitempty" minimum:"0" maximum:"100" doc:"Absent until the pupil is complete, and for an absent pupil."`
}

type ExamSitting struct {
	ExamSittingLine
	Paper ExamPaper   `json:"paper"`
	Items []ExamPupil `json:"items" maxItems:"500" doc:"Every pupil of the class on that day, by name."`
}

type ExamAnswerChange struct {
	Number int32   `json:"number" minimum:"1" maximum:"100"`
	Answer *string `json:"answer,omitempty" minLength:"1" maxLength:"20" pattern:"^[A-Za-z, -]*$" doc:"For questions with a key."`
	Points *int32  `json:"points,omitempty" minimum:"0" maximum:"100" doc:"For short answers and essays."`
	Levels []int32 `json:"levels,omitempty" maxItems:"10" minimum:"0" maximum:"5" doc:"On an essay with a rubric: the level per criterion, from 0. The points follow from them."`
}

type ExamPupilChange struct {
	StudentID value.ID           `json:"studentId" format:"uuid" maxLength:"36"`
	Absent    bool               `json:"absent" doc:"Clears the answers of the pupil."`
	Answers   []ExamAnswerChange `json:"answers" maxItems:"100" doc:"Only what changed. Without an answer and points the entry is cleared."`
}

type ExamAnswerChanges struct {
	Items []ExamPupilChange `json:"items" minItems:"1" maxItems:"500"`
}

type ExamItemRubric struct {
	RubricID *value.ID `json:"rubricId,omitempty" format:"uuid" maxLength:"36" doc:"Absent takes the rubric off."`
}

type ExamResultForm struct {
	Title  string `json:"title" minLength:"1" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Name of the assessment in the grade book."`
	Topic  string `json:"topic" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What it assessed, in words that fit a description."`
	Kind   string `json:"kind" enum:"topic,semester" maxLength:"8"`
	Weight int32  `json:"weight" minimum:"1" maximum:"100"`
}

type ExamResultsSent struct {
	Taken   int32       `json:"taken" minimum:"0" maximum:"500" doc:"Pupils whose mark is in the grade book."`
	Sitting ExamSitting `json:"sitting"`
}

type ExamOptionUse struct {
	Letter  string `json:"letter" maxLength:"1" pattern:"^[A-J]$"`
	Correct bool   `json:"correct"`
	Pupils  int32  `json:"pupils" minimum:"0" maximum:"100000"`
	Idle    bool   `json:"idle" doc:"A wrong option that misled almost nobody. Only from 20 pupils."`
}

type ExamItemFacts struct {
	Number     int32           `json:"number" minimum:"1" maximum:"100"`
	Earned     int32           `json:"earned" minimum:"0" maximum:"100" doc:"Share of the possible points that pupils earned."`
	Level      string          `json:"level" enum:"easy,medium,hard" maxLength:"6"`
	Separation *int32          `json:"separation,omitempty" minimum:"-100" maximum:"100" doc:"Share of the stronger pupils minus that of the weaker. Absent under ten pupils."`
	Weak       bool            `json:"weak" doc:"The question does not separate strong from weak pupils."`
	Options    []ExamOptionUse `json:"options" maxItems:"6" doc:"Only for choices."`
	Blank      int32           `json:"blank" minimum:"0" maximum:"100000"`
}

type ExamAnalysis struct {
	Classes int32           `json:"classes" minimum:"0" maximum:"200"`
	Pupils  int32           `json:"pupils" minimum:"0" maximum:"100000" doc:"Pupils with every answer recorded."`
	Average int32           `json:"average" minimum:"0" maximum:"100"`
	Lowest  int32           `json:"lowest" minimum:"0" maximum:"100"`
	Highest int32           `json:"highest" minimum:"0" maximum:"100"`
	Items   []ExamItemFacts `json:"items" maxItems:"100"`
}

func (x *ExamMedia) media() *domain.Media {
	if x == nil {
		return nil
	}
	return &domain.Media{File: x.FileID, Alt: x.Alt}
}

func mediaBody(x *domain.Media) *ExamMedia {
	if x == nil {
		return nil
	}
	return &ExamMedia{FileID: x.File, Alt: x.Alt}
}

func question(f ExamQuestionForm) domain.Question {
	q := domain.Question{Subject: f.SubjectID, Grade: f.Grade, Topic: f.Topic, Indicator: f.Indicator, Kind: f.Kind, Shared: f.Shared,
		Content: domain.Content{Passage: f.Passage, PassagePicture: f.PassagePicture.media(), Text: f.Text, Picture: f.Picture.media(), Audio: f.Audio.media(), Guide: f.Guide, Options: make([]domain.Option, len(f.Options))}}
	for i, o := range f.Options {
		q.Content.Options[i] = domain.Option{Text: o.Text, Correct: o.Correct, Match: o.Match, Picture: o.Picture.media()}
	}
	return q
}

type names map[value.ID]string

func (n names) of(id value.ID) *string {
	if name, ok := n[id]; ok {
		return &name
	}
	return nil
}

func questionBody(q domain.Question, me value.ID, by names) ExamQuestion {
	c := q.Content
	out := ExamQuestion{ID: q.ID, Key: q.Key(), Archived: q.Archived, Mine: q.Author == me && me != (value.ID{}), AuthorName: by.of(q.Author), Version: q.Version,
		ExamQuestionForm: ExamQuestionForm{SubjectID: q.Subject, Grade: q.Grade, Topic: q.Topic, Indicator: q.Indicator, Kind: q.Kind, Passage: c.Passage, PassagePicture: mediaBody(c.PassagePicture), Text: c.Text, Picture: mediaBody(c.Picture), Audio: mediaBody(c.Audio), Guide: c.Guide, Shared: q.Shared, Options: make([]ExamOption, len(c.Options))}}
	for i, o := range c.Options {
		out.Options[i] = ExamOption{Text: o.Text, Correct: o.Correct, Match: o.Match, Picture: mediaBody(o.Picture)}
	}
	return out
}

func paperForm(p domain.Paper) ExamPaperForm {
	return ExamPaperForm{SubjectID: p.Subject, Grade: p.Grade, Title: p.Title, Minutes: p.Minutes, Instructions: p.Instructions, Shared: p.Shared}
}

func paper(f ExamPaperForm) domain.Paper {
	return domain.Paper{Subject: f.SubjectID, Grade: f.Grade, Title: f.Title, Minutes: f.Minutes, Instructions: f.Instructions, Shared: f.Shared}
}

func sittingLine(l application.SittingLine) ExamSittingLine {
	out := ExamSittingLine{ID: l.ID, ClassGroupID: l.Class, ClassGroupName: l.ClassName, SemesterID: l.Semester, HeldOn: l.HeldOn, Started: l.Started, Mine: l.Mine,
		SentAt: l.SentAt, SentCurrent: l.SentVersion != nil && *l.SentVersion == l.Version, Version: l.Version}
	if x := l.Screen; x != nil {
		out.Screen = &ExamScreen{ExamScreenForm: ExamScreenForm{OpensAt: x.Opens, ClosesAt: x.Closes, Shuffled: x.Shuffled, Guard: x.Guard}, Code: x.Code}
	}
	return out
}

func (f ExamArrangement) onScreen() *domain.Screen {
	if f.Screen == nil {
		return nil
	}
	return &domain.Screen{Opens: f.Screen.OpensAt, Closes: f.Screen.ClosesAt, Shuffled: f.Screen.Shuffled, Guard: f.Screen.Guard}
}

func seatBody(sitting value.ID, s *domain.Seat) *ExamSeat {
	if s == nil {
		return nil
	}
	return &ExamSeat{StartedAt: s.StartedAt, EndsAt: s.EndsAt, FinishedAt: s.FinishedAt, Over: s.Over, Away: s.Away, Signals: s.Signals, Connected: s.Connected, HeldAt: s.HeldAt, Trace: domain.Trace(sitting, s.Seed)}
}

func progressBody(s application.AnswerSheet) ExamProgress {
	out := ExamProgress{ExamSittingLine: sittingLine(s.SittingLine), Title: s.Paper.Title, Minutes: s.Paper.Minutes, Questions: int32(len(s.Paper.Items)), Items: make([]ExamSeatProgress, len(s.Rows))} //nolint:gosec // At most 100 items.
	out.Started = 0
	for i, r := range s.Rows {
		p := ExamSeatProgress{StudentID: r.Pupil.ID, Name: r.Pupil.Name, Absent: r.Result.Absent, Seat: seatBody(s.ID, r.Seat)}
		if r.Seat != nil {
			out.Started++
			p.Absent, p.Answered = false, r.Seat.Answered
			if !r.Seat.Over {
				p.SecondsLeft = r.Seat.SecondsLeft
			}
		}
		out.Items[i] = p
	}
	return out
}

func paperLine(p application.PaperSheet, by names) ExamPaperLine {
	out := ExamPaperLine{ID: p.ID, ExamPaperForm: paperForm(p.Paper), Status: p.Status, Mine: p.Mine, AuthorName: by.of(p.Author), CreatedAt: p.CreatedAt, Version: p.Version, Sittings: make([]ExamSittingLine, len(p.Sittings))}
	for i, l := range p.Sittings {
		out.Sittings[i] = sittingLine(l)
	}
	return out
}

func paperBody(p application.PaperSheet, by names) ExamPaper {
	out := ExamPaper{ExamPaperLine: paperLine(p, by), MaxPoints: p.Most(), Items: make([]ExamItem, len(p.Items))}
	for i, x := range p.Items {
		out.Items[i] = ExamItem{Number: int32(i) + 1, Points: x.Points, MaxPoints: x.Most(), Question: questionBody(x.Question, value.ID{}, nil)} //nolint:gosec // At most 100 items.
	}
	return out
}

func sittingBody(s application.AnswerSheet) ExamSitting {
	out := ExamSitting{ExamSittingLine: sittingLine(s.SittingLine), Paper: paperBody(application.PaperSheet{Paper: s.Paper}, nil), Items: make([]ExamPupil, len(s.Rows))}
	for n, item := range s.Paper.Items {
		out.Paper.Items[n].Rubric = s.Rubrics[item.ID].Criteria
	}
	for i, r := range s.Rows {
		p := ExamPupil{StudentID: r.Pupil.ID, Name: r.Pupil.Name, NIS: r.Pupil.NIS, Absent: r.Result.Absent, Complete: r.Done, Mark: r.Mark, Answers: []ExamAnswer{}, Texts: []ExamText{}, Seat: seatBody(s.ID, r.Seat)}
		for n, item := range s.Paper.Items {
			if x, ok := r.Result.Responses[item.ID]; ok {
				p.Answers = append(p.Answers, ExamAnswer{Number: int32(n) + 1, Answer: x.Answer, Points: x.Points, Levels: s.Rubrics[item.ID].Levels[r.Pupil.ID]}) //nolint:gosec // At most 100 items.
			}
			if r.Seat != nil && r.Seat.Over && !domain.HasKey(item.Question.Kind) && r.Seat.Answers[item.ID] != "" {
				p.Texts = append(p.Texts, ExamText{Number: int32(n) + 1, Text: r.Seat.Answers[item.ID]}) //nolint:gosec // At most 100 items.
			}
		}
		out.Items[i] = p
	}
	return out
}

func analysisBody(f application.Facts) ExamAnalysis {
	out := ExamAnalysis{Classes: int32(f.Classes), Pupils: f.Pupils, Average: f.Average, Lowest: f.Lowest, Highest: f.Highest, Items: make([]ExamItemFacts, len(f.Items))} //nolint:gosec // At most 200 classes.
	for i, x := range f.Items {
		row := ExamItemFacts{Number: int32(i) + 1, Earned: x.Earned, Level: x.Level, Separation: x.Separation, Weak: x.Weak, Blank: x.Blank, Options: make([]ExamOptionUse, len(x.Options))} //nolint:gosec // At most 100 items.
		for n, o := range x.Options {
			row.Options[n] = ExamOptionUse(o)
		}
		out.Items[i] = row
	}
	return out
}
