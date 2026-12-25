package domain

import (
	"bytes"
	"errors"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestCode(t *testing.T) {
	t.Parallel()
	code, digest := NewCode()
	other, _ := NewCode()
	if len(code) != 19 || code == other {
		t.Fatalf("codes %q and %q", code, other)
	}
	for _, typed := range []string{code, strings.ToLower(code), strings.ReplaceAll(code, "-", " "), strings.ReplaceAll(code, "0", "o")} {
		if got, ok := CodeDigest(typed); !ok || got != digest {
			t.Errorf("%q is not read as %q", typed, code)
		}
	}
	for _, wrong := range []string{"", "ABCD", code + "A", strings.Repeat("U", 16)} {
		if _, ok := CodeDigest(wrong); ok {
			t.Errorf("%q passes for a code", wrong)
		}
	}
}

func TestCheckPhoto(t *testing.T) {
	t.Parallel()
	picture := image.NewGray(image.Rect(0, 0, 4, 4))
	var jpg, small, animated bytes.Buffer
	if err := errors.Join(jpeg.Encode(&jpg, picture, nil), png.Encode(&small, picture), gif.Encode(&animated, picture, nil)); err != nil {
		t.Fatal(err)
	}
	huge := bytes.Clone(small.Bytes())
	copy(huge[16:24], []byte{0, 0, 0xff, 0xff, 0, 0, 0xff, 0xff}) // the header now claims 65535 x 65535
	for name, c := range map[string]struct {
		data []byte
		good bool
	}{
		"jpeg": {jpg.Bytes(), true}, "png": {small.Bytes(), true}, "empty": {nil, false}, "gif": {animated.Bytes(), false},
		"pdf": {[]byte("%PDF-1.7"), false}, "page": {[]byte("<html>"), false}, "huge picture": {huge, false},
		"large file": {append(bytes.Clone(jpg.Bytes()), make([]byte, MaxPhoto)...), false},
	} {
		if err := CheckPhoto(c.data); (err == nil) != c.good {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSubmissionMoves(t *testing.T) {
	t.Parallel()
	child := Child{Name: " Sari  Dewi ", Gender: "female"}
	today := value.DayOf(time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC))
	child.BirthDate = today.AddDays(-7 * 365)
	guardian := Guardian{Name: "Wali", Relationship: "mother", Phone: "+6281234567890"}
	for state, open := range map[SubmissionState]bool{
		SubmissionWaiting: true, SubmissionReturned: true, SubmissionTaken: false, SubmissionRefused: false, SubmissionWithdrawn: false,
	} {
		for name, move := range map[string]func(*Submission) error{
			"correct":  func(s *Submission) error { return s.Correct(child, guardian, today) },
			"withdraw": (*Submission).Withdraw,
			"take":     func(s *Submission) error { return s.Take(value.NewID()) },
			"refuse":   func(s *Submission) error { return s.Answer(SubmissionRefused, "Penuh") },
		} {
			s := Submission{State: state, Reason: "Foto buram"}
			if err := move(&s); (err == nil) != open {
				t.Errorf("%s from %s: %v", name, state, err)
			}
		}
	}
	s := Submission{State: SubmissionReturned, Reason: "Foto buram"}
	if err := s.Answer(SubmissionReturned, "Lagi"); !errors.Is(err, ErrSubmission) {
		t.Errorf("a returned form was returned again: %v", err)
	}
	if err := s.Correct(child, guardian, today); err != nil || s.State != SubmissionReturned || s.Child.Name != "Sari Dewi" {
		t.Errorf("corrected: %+v, %v", s, err)
	}
	first := time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC)
	s.SentAt = first
	if err := s.Hand(first.Add(time.Hour)); err != nil || s.State != SubmissionWaiting || s.Reason != "" || !s.SentAt.Equal(first) {
		t.Errorf("sent again: %+v, %v", s, err)
	}
	if err := s.Hand(first); !errors.Is(err, ErrSubmission) {
		t.Errorf("sent twice: %v", err)
	}
}

// AC-005: the office never touches a draft, and the place in the queue counts from sending.
func TestDraftBelongsToTheFamily(t *testing.T) {
	t.Parallel()
	now := time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC)
	s := Submission{State: SubmissionDraft, SentAt: now}
	for name, err := range map[string]error{
		"take": s.Take(value.NewID()), "refuse": s.Answer(SubmissionRefused, "Penuh"), "return": s.Answer(SubmissionReturned, "Kurang"), "withdraw": s.Withdraw(),
	} {
		if !errors.Is(err, ErrSubmission) || s.State != SubmissionDraft {
			t.Errorf("%s a draft: %v, now %s", name, err, s.State)
		}
	}
	if err := s.Hand(now.Add(time.Hour)); err != nil || s.State != SubmissionWaiting || !s.SentAt.Equal(now.Add(time.Hour)) {
		t.Errorf("sent: %+v, %v", s, err)
	}
}
