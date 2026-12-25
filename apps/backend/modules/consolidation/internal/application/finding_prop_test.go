package application

import (
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

// Whatever the office and the school do and in whatever order (0055 BR-004): only the office settles a finding, its text is fixed once
// it was sent, and an audit closes exactly when nothing is open.
func TestFindingSteps(t *testing.T) {
	today := value.DateFromUTC(time.Date(2027, 2, 12, 0, 0, 0, 0, time.UTC))
	text := d.FindingText{Title: "Kas", Condition: "Selisih", Criterion: "Cocok", Recommendation: "Hitung", Weight: "high", DueOn: today}
	rapid.Check(t, func(r *rapid.T) {
		f := d.Finding{ID: value.NewID(), FindingText: text, State: d.FindingDraft, Version: 1}
		for range rapid.IntRange(1, 14).Draw(r, "steps") {
			before, step := f, rapid.SampledFrom([]string{"change", "send", "reply", "accept", "return", "withdraw"}).Draw(r, "step")
			var err error
			switch step {
			case "change":
				other := text
				other.Title = rapid.StringMatching(`[a-z]{1,5}`).Draw(r, "title")
				err = f.Change(other)
			case "send":
				err = f.Send(today)
			case "reply":
				err = f.Reply("Sudah dihitung ulang", today)
			case "accept":
				err = f.Accept()
			case "return":
				err = f.Return("Belum ada buktinya")
			case "withdraw":
				err = f.Withdraw("Salah sekolah")
			}
			switch {
			case err != nil && f != before:
				r.Fatalf("a refused %s changed %+v to %+v", step, before, f)
			case err == nil && (!before.Open() || f.Version != before.Version+1):
				r.Fatalf("%s moved %+v to %+v", step, before, f)
			case before.SentOn != nil && f.FindingText != before.FindingText:
				r.Fatalf("%s changed a sent text", step)
			case f.State == d.FindingAccepted && (f.Answer == "" || before.State != d.FindingAnswered && before.State != d.FindingAccepted):
				r.Fatalf("%s accepted a finding without an answer", step)
			case f.SentOn == nil && f.State != d.FindingDraft && f.State != d.FindingWithdrawn:
				r.Fatalf("%s is known to the school without being sent", f.State)
			}
			a := d.Audit{AuditText: d.AuditText{School: value.NewID()}}
			if closed := a.Close([]d.Finding{f}, "Baik", today) == nil; closed == f.Open() {
				r.Fatalf("closed = %v over a finding that is %s", closed, f.State)
			}
		}
	})
}
