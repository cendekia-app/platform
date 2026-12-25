// Package domain holds the rules for personal data breaches and their notices.
package domain

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	// processorTarget is how soon Cendekia tells the foundation, from its own awareness (BR-004).
	processorTarget = 24 * time.Hour
	// controllerDeadline is how soon the foundation tells the people affected and the authority, from its awareness.
	controllerDeadline = 72 * time.Hour

	Foundation   = "foundation"
	DataSubjects = "data_subjects"
	Authority    = "authority"
	Public       = "public"

	Open      = "open"
	Contained = "contained"
	Closed    = "closed"

	Pending = "pending"
	Partial = "partial"
	Sent    = "sent"

	publicChannel = "public_notice"
)

var (
	ErrMissing     = errors.New("privacy: record not found")
	ErrDetection   = errors.New("privacy: detected in the future")
	ErrTransition  = errors.New("privacy: step not allowed")
	ErrAlreadySent = errors.New("privacy: notice already sent")
	ErrKeyReused   = errors.New("privacy: key used for other data")
	ErrCursor      = errors.New("privacy: unknown page cursor")
)

// FieldError is refused input, with the field to correct.
type FieldError struct{ Field, Message string }

func (e FieldError) Error() string { return "privacy: invalid " + e.Field }

// StaleError carries the version a stale edit should have named.
type StaleError struct{ Current int32 }

func (StaleError) Error() string { return "privacy: incident changed" }

// StepError is a refused step with the reason a person can act on.
type StepError struct{ Reason string }

func (StepError) Error() string   { return ErrTransition.Error() }
func (StepError) Is(e error) bool { return e == ErrTransition }

// Notice is one notice an incident requires.
type Notice struct {
	ID        value.ID   `json:"id"`
	Recipient string     `json:"recipient"`
	DueAt     time.Time  `json:"due_at"`
	Status    string     `json:"status"`
	SentAt    *time.Time `json:"sent_at"`
	Channel   *string    `json:"channel"`
	Evidence  *value.ID  `json:"evidence_ref"`
}

// Incident is a suspected or confirmed breach. It holds counts and categories, never personal data (BR-007).
type Incident struct {
	ID, FoundationID  value.ID
	UnitIDs           []value.ID
	DetectedAt        time.Time
	Severity, Summary string
	ProcessorAwareAt  *time.Time
	ControllerAwareAt *time.Time
	PublicNotice      bool
	Affected          *int32
	Status            string
	Version           int32
	Notices           []Notice
}

// Change edits an incident; a nil field stays.
type Change struct {
	Severity, Summary, Status *string
	ProcessorAwareAt          *time.Time
	ControllerAwareAt         *time.Time
	PublicNotice              *bool
	Affected                  *int32
}

// Dispatch is written proof that a notice went out.
type Dispatch struct {
	Channel                   string
	SentAt                    time.Time
	Exposure, How, Mitigation string
	Evidence                  value.ID
	Complete                  bool
}

func checkText(field, text string) error {
	if strings.TrimSpace(text) == "" {
		return FieldError{field, "Bagian ini wajib diisi"}
	}
	if value.HasContactOrID(text) {
		return FieldError{field, "Jangan sertakan data pribadi"}
	}
	return nil
}

// Report checks a new incident and gives it the notices it already requires.
func (i Incident) Report(now time.Time) (Incident, error) {
	if i.DetectedAt.After(now) {
		return i, ErrDetection
	}
	for field, at := range map[string]*time.Time{"processorAwareAt": i.ProcessorAwareAt, "controllerAwareAt": i.ControllerAwareAt} {
		if at != nil && at.After(now) {
			return i, FieldError{field, "Waktu tidak boleh setelah sekarang"}
		}
	}
	if err := checkText("summary", i.Summary); err != nil {
		return i, err
	}
	i.Status, i.Version = Open, 1
	return i.withRequired(), nil
}

// withRequired adds each notice the recorded awareness calls for. It never moves a due time that already stands. A
// public notice waits for the foundation's awareness, which sets its deadline.
func (i Incident) withRequired() Incident {
	i.Notices = slices.Clone(i.Notices)
	require := func(recipient string, aware *time.Time, within time.Duration) {
		if aware == nil || slices.ContainsFunc(i.Notices, func(n Notice) bool { return n.Recipient == recipient }) {
			return
		}
		i.Notices = append(i.Notices, Notice{ID: value.NewID(), Recipient: recipient, DueAt: aware.Add(within), Status: Pending})
	}
	require(Foundation, i.ProcessorAwareAt, processorTarget)
	require(DataSubjects, i.ControllerAwareAt, controllerDeadline)
	require(Authority, i.ControllerAwareAt, controllerDeadline)
	if i.PublicNotice {
		require(Public, i.ControllerAwareAt, controllerDeadline)
	}
	return i
}

// recordAware returns the awareness time to keep: a recorded one stands, and naming another is refused.
func recordAware(kept, at *time.Time, now time.Time) (*time.Time, error) {
	switch {
	case at == nil:
		return kept, nil
	case at.After(now):
		return nil, StepError{"Waktu mengetahui insiden tidak boleh setelah sekarang"}
	case kept != nil && !kept.Equal(*at):
		return nil, StepError{"Waktu mengetahui insiden sudah tercatat dan tidak bisa diubah"}
	case kept != nil:
		return kept, nil
	}
	return at, nil
}

// Apply returns the incident after c. Awareness times are kept once recorded (BR-004) and a status only moves forward.
func (i Incident) Apply(c Change, now time.Time) (Incident, error) {
	if i.Status == Closed {
		return i, StepError{"Insiden ini sudah ditutup"}
	}
	next := i
	var err error
	if next.ProcessorAwareAt, err = recordAware(i.ProcessorAwareAt, c.ProcessorAwareAt, now); err != nil {
		return i, err
	}
	if next.ControllerAwareAt, err = recordAware(i.ControllerAwareAt, c.ControllerAwareAt, now); err != nil {
		return i, err
	}
	if c.Summary != nil {
		if err := checkText("summary", *c.Summary); err != nil {
			return i, err
		}
		next.Summary = *c.Summary
	}
	if c.Severity != nil {
		next.Severity = *c.Severity
	}
	if c.Affected != nil {
		next.Affected = c.Affected
	}
	if c.PublicNotice != nil {
		if i.PublicNotice && !*c.PublicNotice {
			return i, StepError{"Pengumuman publik yang sudah diwajibkan tidak bisa dibatalkan"}
		}
		next.PublicNotice = *c.PublicNotice
	}
	next = next.withRequired()
	if c.Status != nil {
		if err := next.move(*c.Status); err != nil {
			return i, err
		}
	}
	next.Version++
	return next, nil
}

func (i *Incident) move(to string) error {
	switch {
	case i.Status == Open && to == Contained:
	case i.Status == Contained && to == Closed:
		if i.PublicNotice && i.ControllerAwareAt == nil || slices.ContainsFunc(i.Notices, func(n Notice) bool { return n.Status != Sent }) {
			return StepError{"Selesaikan semua pemberitahuan sebelum menutup insiden"}
		}
	default:
		return StepError{"Insiden harus terkendali dulu sebelum ditutup"}
	}
	i.Status = to
	return nil
}

// AddPublic requires a public notice and returns it. Asking twice returns the same notice.
func (i Incident) AddPublic() (Incident, Notice, error) {
	find := func(in Incident) int {
		return slices.IndexFunc(in.Notices, func(n Notice) bool { return n.Recipient == Public })
	}
	if at := find(i); at >= 0 {
		return i, i.Notices[at], nil
	}
	if i.Status == Closed {
		return i, Notice{}, StepError{"Insiden ini sudah ditutup"}
	}
	if i.ControllerAwareAt == nil {
		return i, Notice{}, StepError{"Catat dulu kapan yayasan mengetahui insiden ini"}
	}
	i.PublicNotice = true
	i = i.withRequired()
	i.Version++
	return i, i.Notices[find(i)], nil
}

// Dispatched returns the notice after one written dispatch of an incident detected at detected. A partial delivery
// leaves it incomplete (FR-028), and a public notice never stands in for a personal one (AC-024).
func (n Notice) Dispatched(d Dispatch, detected, now time.Time) (Notice, error) {
	if n.Status == Sent {
		return n, ErrAlreadySent
	}
	if (n.Recipient == Public) != (d.Channel == publicChannel) {
		return n, FieldError{"channel", "Saluran ini tidak sesuai dengan penerimanya"}
	}
	if d.SentAt.After(now) || d.SentAt.Before(detected) {
		return n, FieldError{"sentAt", "Waktu kirim harus setelah insiden ditemukan dan tidak setelah sekarang"}
	}
	if d.Evidence == (value.ID{}) {
		return n, FieldError{"evidenceRef", "Simpan bukti pengiriman lebih dulu"}
	}
	for _, part := range []struct{ field, text string }{
		{"exposureCategories", d.Exposure}, {"exposureTimingAndMethod", d.How}, {"mitigationAndRecovery", d.Mitigation},
	} {
		if err := checkText(part.field, part.text); err != nil {
			return n, err
		}
	}
	n.Status, n.Channel, n.Evidence = Partial, &d.Channel, &d.Evidence
	if d.Complete {
		n.Status, n.SentAt = Sent, &d.SentAt
	}
	return n, nil
}
