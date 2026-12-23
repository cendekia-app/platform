package domain

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var monday = time.Date(2027, 3, 1, 2, 0, 0, 0, time.UTC) // 09.00 WIB

func report(t *testing.T, i Incident) Incident {
	t.Helper()
	i.DetectedAt, i.Severity, i.Summary = monday, "major", "Laptop kantor hilang di ruang guru."
	out, err := i.Report(monday.Add(4 * time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func due(i Incident) map[string]time.Time {
	out := map[string]time.Time{}
	for _, n := range i.Notices {
		out[n.Recipient] = n.DueAt
	}
	return out
}

// AC-029: the two clocks run independently and a sent escalation satisfies no statutory notice.
func TestIncidentClocks(t *testing.T) {
	t.Parallel()
	noon := monday.Add(3 * time.Hour)
	i := report(t, Incident{ProcessorAwareAt: &monday})
	if d := due(i); len(d) != 1 || !d[Foundation].Equal(monday.Add(24*time.Hour)) {
		t.Fatalf("processor notices: %v", d)
	}
	i, err := i.Apply(Change{ControllerAwareAt: &noon, PublicNotice: new(true)}, noon)
	if err != nil {
		t.Fatal(err)
	}
	d := due(i)
	for _, r := range []string{DataSubjects, Authority, Public} {
		if !d[r].Equal(noon.Add(72 * time.Hour)) {
			t.Errorf("%s due %v", r, d[r])
		}
	}
	if len(d) != 4 || !d[Foundation].Equal(monday.Add(24*time.Hour)) || i.Version != 2 {
		t.Fatalf("notices after controller awareness: %v, version %d", d, i.Version)
	}
	if _, err := i.Apply(Change{ControllerAwareAt: &monday}, noon); !errors.Is(err, ErrTransition) {
		t.Errorf("awareness was rewritten: %v", err)
	}
	if _, err := i.Apply(Change{Status: new(Closed)}, noon); !errors.Is(err, ErrTransition) {
		t.Errorf("open incident closed directly: %v", err)
	}
	i, err = i.Apply(Change{Status: new(Contained)}, noon)
	if err != nil {
		t.Fatal(err)
	}
	for at := range i.Notices {
		if _, err := i.Apply(Change{Status: new(Closed)}, noon); !errors.Is(err, ErrTransition) {
			t.Fatalf("closed with %d notices sent: %v", at, err)
		}
		channel := "letter"
		if i.Notices[at].Recipient == Public {
			channel = "public_notice"
		}
		dispatch := Dispatch{Channel: channel, SentAt: noon, Exposure: "Nama", How: "Laptop", Mitigation: "Sandi diganti", Evidence: value.NewID()}
		partial, err := i.Notices[at].Dispatched(dispatch, i.DetectedAt, noon)
		if err != nil || partial.Status != Partial || partial.SentAt != nil {
			t.Fatalf("partial dispatch: %+v %v", partial, err)
		}
		dispatch.Complete = true
		if i.Notices[at], err = partial.Dispatched(dispatch, i.DetectedAt, noon); err != nil {
			t.Fatal(err)
		}
		if _, err := i.Notices[at].Dispatched(dispatch, i.DetectedAt, noon); !errors.Is(err, ErrAlreadySent) {
			t.Fatalf("second complete dispatch: %v", err)
		}
	}
	i, err = i.Apply(Change{Status: new(Closed)}, noon)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := i.Apply(Change{Severity: new("minor")}, noon); !errors.Is(err, ErrTransition) {
		t.Errorf("closed incident changed: %v", err)
	}
}

func TestIncidentRefusals(t *testing.T) {
	t.Parallel()
	later := monday.Add(time.Hour)
	if _, err := (Incident{DetectedAt: later, Summary: "Laptop hilang."}).Report(monday); !errors.Is(err, ErrDetection) {
		t.Errorf("future detection: %v", err)
	}
	var field FieldError
	if _, err := (Incident{DetectedAt: monday, ProcessorAwareAt: &later, Summary: "Laptop hilang."}).Report(monday); !errors.As(err, &field) || field.Field != "processorAwareAt" {
		t.Errorf("future awareness: %v", err)
	}
	if _, err := (Incident{DetectedAt: monday, Summary: "Hubungi 081234567890"}).Report(monday); !errors.As(err, &field) || field.Field != "summary" {
		t.Errorf("phone number in the summary: %v", err)
	}
	i := report(t, Incident{PublicNotice: true})
	if len(i.Notices) != 0 {
		t.Errorf("a public notice has no deadline before the foundation knows: %+v", i.Notices)
	}
	if _, _, err := i.AddPublic(); !errors.Is(err, ErrTransition) {
		t.Errorf("public notice without a deadline: %v", err)
	}
	subjects := Notice{Recipient: DataSubjects, Status: Pending}
	good := Dispatch{Channel: "email", SentAt: later, Exposure: "Nama", How: "Laptop", Mitigation: "Sandi diganti", Evidence: value.NewID()}
	for name, spoil := range map[string]func(*Dispatch){
		"channel":               func(d *Dispatch) { d.Channel = "public_notice" },
		"evidenceRef":           func(d *Dispatch) { d.Evidence = value.ID{} },
		"sentAt":                func(d *Dispatch) { d.SentAt = monday.Add(-time.Hour) },
		"mitigationAndRecovery": func(d *Dispatch) { d.Mitigation = " " },
	} {
		d := good
		spoil(&d)
		if _, err := subjects.Dispatched(d, monday, later); !errors.As(err, &field) || field.Field != name {
			t.Errorf("%s: %v", name, err)
		}
	}
}
