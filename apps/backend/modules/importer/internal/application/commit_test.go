package application

import (
	"errors"
	"testing"
	"time"
)

func TestApproval(t *testing.T) {
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	r := Approval{Version: 1, Digest: "preview", At: now}
	for _, tc := range []struct {
		status   string
		warnings int32
		expires  time.Time
		want     error
	}{
		{"ready", 0, now, ErrExpired}, {"has_errors", 0, now.Add(time.Hour), ErrNotReady}, {"ready", 1, now.Add(time.Hour), ErrWarnings}, {"ready", 0, now.Add(time.Hour), nil},
	} {
		i := Import{Submission: Submission{Expires: tc.expires}, Status: tc.status, Version: 1, Digest: r.Digest, Warnings: tc.warnings}
		if err := r.Check(i); !errors.Is(err, tc.want) {
			t.Fatalf("approval %v", err)
		}
		if tc.warnings > 0 {
			approved := r
			approved.Acknowledge = true
			if approved.Check(i) != nil {
				t.Fatal("acknowledged warnings")
			}
		}
	}
}
