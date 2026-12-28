package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLetterText(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		text  LetterText
		field string
	}{
		"letter":                {LetterText{Kind: "letter", Subject: " Undangan ", Addressee: "Wali murid", Body: "Isi"}, ""},
		"certificate":           {LetterText{Kind: Certificate, Subject: "Surat keterangan", Body: "Isi"}, ""},
		"letter to nobody":      {LetterText{Kind: "letter", Subject: "Undangan", Body: "Isi"}, "body.addressee"},
		"letter without title":  {LetterText{Kind: "letter", Subject: " ", Addressee: "Wali", Body: "Isi"}, "body.subject"},
		"letter without a text": {LetterText{Kind: "letter", Subject: "Undangan", Addressee: "Wali", Body: "\n "}, "body.body"},
	} {
		got, err := c.text.Clean()
		var field *FieldError
		if errors.As(err, &field) != (c.field != "") || field != nil && field.Field != c.field {
			t.Errorf("%s: %v", name, err)
		}
		if name == "letter" && got.Subject != "Undangan" {
			t.Errorf("subject = %q", got.Subject)
		}
	}
}

// What each step of a letter allows, from every state.
func TestLetterSteps(t *testing.T) {
	t.Parallel()
	on := day(t, "2027-02-12")
	steps := map[string]func(*Letter) error{
		"edit":   func(l *Letter) error { return l.Edit(LetterText{Subject: "Baru"}) },
		"submit": (*Letter).Submit,
		"return": func(l *Letter) error { return l.Return("Perbaiki") },
		"issue":  func(l *Letter) error { return l.Issue(Head{Principal: "Kepala"}, nil, on) },
		"void":   func(l *Letter) error { return l.Cancel("Salah tujuan") },
	}
	allowed := map[State]map[string]State{
		Draft:     {"edit": Draft, "submit": Submitted, "issue": Issued},
		Submitted: {"return": Draft, "issue": Issued},
		Issued:    {"void": Void},
		Void:      {},
	}
	for from, to := range allowed {
		for name, step := range steps {
			l := Letter{State: from, Version: 3}
			err := step(&l)
			if want, ok := to[name]; ok {
				if err != nil || l.State != want || l.Version != 4 {
					t.Errorf("%s of a %s letter: %v, %s, version %d", name, from, err, l.State, l.Version)
				}
			} else if !errors.Is(err, ErrState) || l.State != from || l.Version != 3 {
				t.Errorf("%s of a %s letter: %v, %s", name, from, err, l.State)
			}
		}
	}
	unsigned := Letter{State: Submitted}
	if err := unsigned.Issue(Head{}, nil, on); !errors.Is(err, ErrNoPrincipal) || unsigned.State != Submitted {
		t.Errorf("issued without a principal: %v", err)
	}
}

func TestIncomingDays(t *testing.T) {
	t.Parallel()
	today := day(t, "2027-02-12")
	for name, c := range map[string]struct {
		received, written string
		ok                bool
	}{
		"same day":              {"2027-02-12", "2027-02-12", true},
		"received tomorrow":     {"2027-02-13", "2027-02-12", false},
		"written after arrival": {"2027-02-10", "2027-02-11", false},
	} {
		_, err := Incoming{Sender: "Dinas", Summary: "Undangan", ReceivedOn: day(t, c.received), WrittenOn: day(t, c.written)}.Clean(today)
		if (err == nil) != c.ok {
			t.Errorf("%s: %v", name, err)
		}
	}
}
