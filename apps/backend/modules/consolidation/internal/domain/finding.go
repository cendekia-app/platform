package domain

import "github.com/cendekia-app/platform/apps/backend/kernel/value"

type FindingState string

const (
	FindingDraft     FindingState = "draft"
	FindingSent      FindingState = "sent" // the school has to answer
	FindingAnswered  FindingState = "answered"
	FindingAccepted  FindingState = "accepted"
	FindingWithdrawn FindingState = "withdrawn"
)

// FindingText is what the office found, what should have been and what to do about it. Cause and Effect may be empty.
type FindingText struct {
	Title, Condition, Criterion, Cause, Effect, Recommendation string
	Weight                                                     string // low, medium or high
	DueOn                                                      value.Date
}

// Finding belongs to an audit. SentOn is nil while the school does not know about it.
type Finding struct {
	ID, Audit, Office, School value.ID
	FindingText
	State      FindingState
	SentOn     *value.Date
	Answer     string
	AnsweredOn *value.Date
	Reason     string // why the answer came back, or why the finding was withdrawn
	Version    int32
}

// Clean trims and checks the text.
func (t FindingText) Clean() (FindingText, error) {
	t.Cause, t.Effect = trimmed(t.Cause), trimmed(t.Effect)
	for _, f := range []struct {
		text           *string
		field, message string
	}{
		{&t.Title, "title", "Isi judul"}, {&t.Condition, "condition", "Isi yang ditemukan"},
		{&t.Criterion, "criterion", "Isi yang seharusnya"}, {&t.Recommendation, "recommendation", "Isi saran perbaikan"},
	} {
		if err := required(f.text, f.field, f.message); err != nil {
			return t, err
		}
	}
	if t.DueOn.IsZero() {
		return t, &FieldError{"body.dueOn", "Pilih tanggal"}
	}
	return t, nil
}

// Open tells whether somebody still has to act.
func (f Finding) Open() bool { return f.State != FindingAccepted && f.State != FindingWithdrawn }

// Late tells whether the school's day has passed. An answer that waits for the office is late too: the fault is not settled.
func (f Finding) Late(today value.Date) bool {
	return f.SentOn != nil && f.Open() && f.DueOn.Before(today)
}

// move checks the state a step starts from.
func (f *Finding) move(from, to FindingState) error {
	if f.State != from {
		return ErrFindingMoved
	}
	f.State = to
	f.Version++
	return nil
}

// Change replaces the text of a draft.
func (f *Finding) Change(t FindingText) error {
	t, err := t.Clean()
	if err != nil {
		return err
	}
	if err := f.move(FindingDraft, FindingDraft); err != nil {
		return err
	}
	f.FindingText = t
	return nil
}

// Send shows the finding to the school and fixes its text.
func (f *Finding) Send(today value.Date) error {
	if f.State == FindingDraft && f.DueOn.Before(today) {
		return &FieldError{"body.dueOn", "Batas perbaikan sudah lewat"}
	}
	if err := f.move(FindingDraft, FindingSent); err != nil {
		return err
	}
	f.SentOn = &today
	return nil
}

// Reply is what the school did about the finding.
func (f *Finding) Reply(answer string, today value.Date) error {
	if err := required(&answer, "answer", "Isi yang sudah dilakukan"); err != nil {
		return err
	}
	if err := f.move(FindingSent, FindingAnswered); err != nil {
		return err
	}
	f.Answer, f.AnsweredOn = answer, &today
	return nil
}

// Accept settles the finding.
func (f *Finding) Accept() error {
	if err := f.move(FindingAnswered, FindingAccepted); err != nil {
		return err
	}
	f.Reason = ""
	return nil
}

// Return asks the school for more.
func (f *Finding) Return(reason string) error {
	if err := required(&reason, "reason", "Isi alasan"); err != nil {
		return err
	}
	if err := f.move(FindingAnswered, FindingSent); err != nil {
		return err
	}
	f.Reason = reason
	return nil
}

// Withdraw takes back a finding that was a mistake, sent or not.
func (f *Finding) Withdraw(reason string) error {
	if !f.Open() {
		return ErrFindingMoved
	}
	if err := required(&reason, "reason", "Isi alasan"); err != nil {
		return err
	}
	f.State, f.Reason = FindingWithdrawn, reason
	f.Version++
	return nil
}
