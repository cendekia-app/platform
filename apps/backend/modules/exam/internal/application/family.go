package application

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/exam/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
)

// How a pupil finds an exam. The database decides by its own clock.
const (
	Upcoming = "upcoming"
	Open     = "open"
	Running  = "running"
	Finished = "finished"
	Closed   = "closed"
)

// PupilExam is an exam on screen as its pupil sees it.
type PupilExam struct {
	ID, Teaching       value.ID
	Title              string
	Minutes            int32
	Instructions       string
	Questions          int32
	Opens, Closes      time.Time
	Shuffled           bool
	Seed               int32
	State              string
	SecondsLeft        int32
	EndsAt, FinishedAt *time.Time
	Mark               *int32
	Subject            string
	Guard              string
	Held               bool
	// Rubrics are the levels reached per essay question, once the marks were sent.
	Rubrics []grading.PublishedRubric
}

// Happened is what a device noticed, Ago seconds before it could tell. Sent again, it adds how long it lasted.
type Happened struct {
	ID      value.ID `json:"id"`
	Kind    string   `json:"kind"`
	Seconds *int32   `json:"seconds"`
	Ago     int32    `json:"ago"`
}

// How a pupil stands with an exam at one device.
const (
	Working = "working"
	Held    = "held"
	Moved   = "moved"
	Over    = "over"
)

type Presence struct {
	Standing    string
	Leaves      int32 // since a teacher last let the pupil go on
	SecondsLeft int32
}

// Asked is a question without its key. Letters are those of the final paper, in the order this pupil sees the options.
type Asked struct {
	Item    value.ID
	Points  int32
	Kind    string
	Content d.Content // without key, guide and pairs
	Matches []string
	Letters []string
	Answer  string
}

// question is enough of the question to read an answer.
func (a Asked) question() d.Question {
	return d.Question{Kind: a.Kind, Content: d.Content{Options: make([]d.Option, len(a.Content.Options))}}
}

// PupilSchool answers what a pupil's request needs from other modules.
type PupilSchool interface {
	// Open refuses a unit without exams on screen and anybody but the signed-in pupil.
	Open(ctx context.Context) error
	// Subjects names the subject of each teaching.
	Subjects(ctx context.Context, teaching []value.ID) (map[value.ID]string, error)
	Seen(ctx context.Context, operation string) error
}

// PupilSession works under the pupil's own database role, which reads no key.
type PupilSession interface {
	Exams(ctx context.Context) ([]PupilExam, error)
	// Start returns "started", "running" when the pupil already sat down, or why not.
	Start(ctx context.Context, sitting, device value.ID, code string) (string, error)
	// Questions are empty unless the pupil is working on the exam. A zero item means all of them.
	Questions(ctx context.Context, sitting, device, item value.ID) ([]Asked, error)
	// File is ErrNotFound unless the pupil is working on an exam that shows it.
	File(ctx context.Context, sitting, device, id value.ID) (d.File, error)
	Answer(ctx context.Context, sitting, item value.ID, answer string) error
	Presence(ctx context.Context, sitting, device value.ID, events []Happened) (Presence, error)
	// Finish reports false when the exam is over or goes on elsewhere.
	Finish(ctx context.Context, sitting, device value.ID) (bool, error)
	Record(ctx context.Context, c Change) error
	// Rubrics reads what was published about the child.
	Rubrics() grading.RubricUses
}

type PupilStore interface {
	WithinFamily(ctx context.Context, fn func(PupilSession) error) error
}

// Room is where a pupil takes exams.
type Room struct {
	School  PupilSchool
	Store   PupilStore
	Browser d.LockedBrowser
}

// Exams lists what is open, coming and done.
func (r *Room) Exams(ctx context.Context) ([]PupilExam, error) {
	out, err := r.exams(ctx)
	if err != nil {
		return nil, err
	}
	return out, r.School.Seen(ctx, "listStudentExams")
}

func (r *Room) exams(ctx context.Context) ([]PupilExam, error) {
	if err := r.School.Open(ctx); err != nil {
		return nil, err
	}
	var out []PupilExam
	if err := r.Store.WithinFamily(ctx, func(tx PupilSession) (e error) {
		if out, e = tx.Exams(ctx); e != nil {
			return e
		}
		return judged(ctx, tx, out)
	}); err != nil || len(out) == 0 {
		return nil, err
	}
	teaching := make([]value.ID, len(out))
	for i, x := range out {
		teaching[i] = x.Teaching
	}
	names, err := r.School.Subjects(ctx, teaching)
	for i, x := range out {
		out[i].Subject = names[x.Teaching]
	}
	return out, err
}

// judged adds the rubric levels to the exams whose mark the pupil sees.
func judged(ctx context.Context, tx PupilSession, rows []PupilExam) error {
	works := make([]value.ID, len(rows))
	for i, x := range rows {
		works[i] = x.ID
	}
	published, err := tx.Rubrics().Child(ctx, grading.OnQuestion, works)
	for _, p := range published {
		if i := slices.IndexFunc(rows, func(x PupilExam) bool { return x.ID == p.Work && x.Mark != nil }); i >= 0 {
			rows[i].Rubrics = append(rows[i].Rubrics, p.Result)
		}
	}
	return err
}

// find reads one exam of the pupil, or ErrNotFound.
func find(ctx context.Context, tx PupilSession, sitting value.ID) (PupilExam, error) {
	exams, err := tx.Exams(ctx)
	if err != nil {
		return PupilExam{}, err
	}
	i := slices.IndexFunc(exams, func(x PupilExam) bool { return x.ID == sitting })
	if i < 0 {
		return PupilExam{}, d.ErrNotFound
	}
	return exams[i], nil
}

var refused = map[string]error{"missing": d.ErrNotFound, "code": d.ErrCode, "closed": d.ErrClosed}

// Start begins the time of the pupil and hands out the questions. Asking again goes on where the pupil was. A locked exam
// also needs the proof of the locked browser.
func (r *Room) Start(ctx context.Context, sitting, device value.ID, code, proof string) (PupilExam, []Asked, error) {
	var exam PupilExam
	var asked []Asked
	if err := r.School.Open(ctx); err != nil {
		return exam, nil, err
	}
	held := false
	err := r.Store.WithinFamily(ctx, func(tx PupilSession) error {
		known, err := find(ctx, tx, sitting)
		if err != nil {
			return err
		}
		if known.Guard == d.Locked && !r.proves(ctx, sitting, proof) {
			return d.ErrBrowser
		}
		how, err := tx.Start(ctx, sitting, device, code)
		if err != nil {
			return err
		}
		if held = how == Held; held {
			return nil // what the database noted about the device stays
		}
		if why := refused[how]; why != nil {
			return why
		}
		if exam, err = find(ctx, tx, sitting); err != nil {
			return err
		}
		if asked, err = tx.Questions(ctx, sitting, device, value.ID{}); err != nil {
			return err
		}
		if len(asked) == 0 {
			return d.ErrClosed
		}
		if how == "started" {
			return tx.Record(ctx, Change{Action: "exam.seat.start", Target: "exam.sitting", ID: sitting})
		}
		return nil
	})
	if err == nil && held {
		err = d.ErrHeld
	}
	if err != nil {
		return exam, nil, err
	}
	names, err := r.School.Subjects(ctx, []value.ID{exam.Teaching})
	exam.Subject = names[exam.Teaching]
	return exam, arrangeFor(exam, asked), err
}

func (r *Room) proves(ctx context.Context, sitting value.ID, proof string) bool {
	pupil, ok := tenancy.PupilFrom(ctx)
	return ok && r.Browser.Proves(r.Browser.Room(pupil.ID.String(), sitting.String()), proof)
}

const letters = "ABCDEFGHIJ"

// arrangeFor puts the questions in the pupil's own order. Statements and pairs keep theirs, so that their answer stays
// one word of letters.
func arrangeFor(exam PupilExam, asked []Asked) []Asked {
	out := make([]Asked, len(asked))
	order := make([]int, len(asked))
	for i := range order {
		order[i] = i
	}
	if exam.Shuffled {
		order = d.Order(exam.Seed, 0, len(asked))
	}
	for at, from := range order {
		q := asked[from]
		options := q.Content.Options
		q.Content.Options, q.Letters = make([]d.Option, len(options)), make([]string, len(options))
		places := make([]int, len(options))
		for i := range places {
			places[i] = i
		}
		if exam.Shuffled && (q.Kind == d.Choice || q.Kind == d.Multiple) {
			places = d.Order(exam.Seed, from+1, len(options))
		}
		for i, p := range places {
			q.Content.Options[i], q.Letters[i] = options[p], letters[p:p+1]
		}
		out[at] = q
	}
	return out
}

// File hands out a picture or a sound of the exam the pupil is taking.
func (r *Room) File(ctx context.Context, sitting, device, id value.ID) (d.File, error) {
	if err := r.School.Open(ctx); err != nil {
		return d.File{}, err
	}
	var out d.File
	err := r.Store.WithinFamily(ctx, func(tx PupilSession) (e error) {
		out, e = tx.File(ctx, sitting, device, id)
		return e
	})
	return out, err
}

// Answer keeps the last answer to one question.
func (r *Room) Answer(ctx context.Context, sitting, device, item value.ID, typed string) error {
	if err := r.School.Open(ctx); err != nil {
		return err
	}
	return r.Store.WithinFamily(ctx, func(tx PupilSession) error {
		found, err := tx.Questions(ctx, sitting, device, item)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return over(ctx, tx, sitting, device)
		}
		q := found[0]
		answer := strings.TrimSpace(strings.ReplaceAll(typed, "\r\n", "\n"))
		if d.HasKey(q.Kind) {
			if answer, err = q.question().ReadAnswer(orBlank(answer)); err != nil {
				return err
			}
		}
		return tx.Answer(ctx, sitting, item, answer)
	})
}

func orBlank(answer string) string {
	if answer == "" {
		return d.Blank
	}
	return answer
}

// over tells why nothing can be written: the exam is finished, locked or elsewhere, or it is not the pupil's.
func over(ctx context.Context, tx PupilSession, sitting, device value.ID) error {
	if _, err := find(ctx, tx, sitting); err != nil {
		return err
	}
	now, err := tx.Presence(ctx, sitting, device, nil)
	switch {
	case err != nil:
		return err
	case now.Standing == Held:
		return d.ErrHeld
	case now.Standing == Moved:
		return d.ErrMoved
	case now.Standing == Working:
		return d.ErrNotFound // the question is not in this exam
	}
	return d.ErrClosed
}

// Presence notes that the pupil is there and what happened, and tells the device where the exam stands.
func (r *Room) Presence(ctx context.Context, sitting, device value.ID, events []Happened) (Presence, error) {
	var out Presence
	if err := r.School.Open(ctx); err != nil {
		return out, err
	}
	err := r.Store.WithinFamily(ctx, func(tx PupilSession) error {
		exam, err := find(ctx, tx, sitting)
		if err != nil {
			return err
		}
		if out, err = tx.Presence(ctx, sitting, device, events); err != nil {
			return err
		}
		if out.Standing == "missing" {
			return d.ErrClosed // never started
		}
		out.SecondsLeft = exam.SecondsLeft
		return nil
	})
	return out, err
}

// Finish hands the exam in. An exam that is over already stays as it is.
func (r *Room) Finish(ctx context.Context, sitting, device value.ID) (PupilExam, error) {
	var exam PupilExam
	if err := r.School.Open(ctx); err != nil {
		return exam, err
	}
	err := r.Store.WithinFamily(ctx, func(tx PupilSession) error {
		done, err := tx.Finish(ctx, sitting, device)
		if err != nil {
			return err
		}
		if done {
			if err := tx.Record(ctx, Change{Action: "exam.seat.finish", Target: "exam.sitting", ID: sitting}); err != nil {
				return err
			}
		}
		if exam, err = find(ctx, tx, sitting); err != nil || exam.State == Finished {
			return err
		}
		if exam.State == Running {
			return d.ErrMoved
		}
		return d.ErrNotFound // never started
	})
	if err != nil {
		return exam, err
	}
	names, err := r.School.Subjects(ctx, []value.ID{exam.Teaching})
	exam.Subject = names[exam.Teaching]
	return exam, err
}
