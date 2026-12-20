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
