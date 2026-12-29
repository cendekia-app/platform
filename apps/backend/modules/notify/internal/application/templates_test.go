package application

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestNoticeValidation(t *testing.T) {
	m := Message{Template: VerificationPending, SourceKey: "source", To: []Recipient{{StaffID: value.NewID()}}, Params: map[string]string{"unitName": "Sekolah", "count": "2"}}
	body, err := Render(m)
	if err != nil || body.Title != "2 serah terima menunggu verifikasi" {
		t.Fatalf("render: %v", err)
	}
	m.Params["student"] = "forbidden"
	if _, err := Render(m); !errors.Is(err, ErrInvalidMessage) {
		t.Fatal("undeclared parameter accepted")
	}
	delete(m.Params, "student")
	m.Template = ApprovalRequested
	m.Params["requestKind"] = "Potongan"
	if body, err = Render(m); err != nil || body.Mail {
		t.Fatal("desk deduction must stay in the inbox")
	}
	m.Params["requestKind"] = "arbitrary"
	if _, err = Render(m); err == nil {
		t.Fatal("undeclared request kind")
	}
	m.Template = Invitation
	m.Params = map[string]string{"unitName": "Sekolah", "roleLabel": "Guru", "expiresOn": "2026-12-31"}
	m.To = []Recipient{{Address: "test@example.invalid"}}
	m.SecretParams = map[string]string{"link": "https://example.invalid/invite"}
	if body, err = Render(m); err != nil || strings.Contains(body.Body, "/invite") {
		t.Fatal("invitation leaked into inbox")
	}
}
func TestRetrySchedule(t *testing.T) {
	for i, minutes := range []time.Duration{1, 5, 30, 120, 360, 0} {
		if RetryDelay(i+1) != minutes*time.Minute {
			t.Errorf("attempt %d", i+1)
		}
	}
}

func TestTemplatePrivacy(t *testing.T) {
	values := map[string]string{"unitName": "Sekolah", "roleLabel": "Guru", "expiresOn": "2026-12-31", "count": "2", "requestKind": "Penarikan", "link": "/tasks", "statusLabel": "Selesai", "foundationName": "Yayasan", "noticeText": "Insiden data", "contact": "help@example.invalid"}
	for name, d := range templates {
		t.Run(string(name), func(t *testing.T) {
			m := Message{Template: name, SourceKey: "source", To: []Recipient{{StaffID: value.NewID()}}, Params: map[string]string{}}
			for _, field := range strings.Fields(d.fields) {
				m.Params[field] = values[field]
			}
			if name == Invitation || name == SignInMoved || name == IncidentNotice {
				m.To = []Recipient{{Address: "test@example.invalid"}}
			}
			if name == Invitation || name == SignInReset {
				m.SecretParams = map[string]string{"link": "https://example.invalid/access"}
			}
			c, err := Render(m)
			if err != nil {
				t.Fatal(err)
			}
			for key, v := range map[string]string{"studentName": "Murid Contoh", "guardianName": "Wali Contoh", "nisn": "1234567890", "className": "7A", "amount": "Rp 15.000"} {
				if strings.Contains(c.Title+c.Body+c.Path, v) {
					t.Fatal("unexpected field", key)
				}
				m.Params[key] = v
				if _, err = Render(m); !errors.Is(err, ErrInvalidMessage) {
					t.Fatal("accepted", key)
				}
				delete(m.Params, key)
			}
		})
	}
}
