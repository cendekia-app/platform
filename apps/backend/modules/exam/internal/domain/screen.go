package domain

import (
	"crypto/rand"
	"math/big"
	pseudo "math/rand/v2"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// longestOpen is how long an exam may stay open for a class.
const longestOpen = 14 * 24 * time.Hour

// Screen is how a class takes an exam on screen.
type Screen struct {
	Opens, Closes time.Time
	Shuffled      bool
	Guard         string
	Code          string
}

// How an exam on screen is guarded (0048). A guarded exam locks when a pupil keeps leaving it or goes on elsewhere.
const (
	Unguarded = "none"
	Focus     = "focus"
	Locked    = "locked" // Focus, and only in the locked browser
)

// Check refuses hours in which a pupil cannot finish.
func (x Screen) Check(minutes int32) error {
	switch open := x.Closes.Sub(x.Opens); {
	case open < time.Duration(minutes)*time.Minute:
		return &FieldError{"body.screen.closesAt", "Jam tutup terlalu dekat dengan jam buka untuk lama ujian ini"}
	case open > longestOpen:
		return &FieldError{"body.screen.closesAt", "Ujian dibuka paling lama 14 hari"}
	}
	return nil
}

// codeSigns leaves out what looks alike on a whiteboard: I, L and 1, O and 0.
const codeSigns = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewCode makes the six signs a teacher announces in the room.
func NewCode() (string, error) {
	code := make([]byte, 6)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeSigns))))
		if err != nil {
			return "", err //nolint:wrapcheck // The caller names the write.
		}
		code[i] = codeSigns[n.Int64()]
	}
	return string(code), nil
}

// Seat is one pupil taking an exam on screen.
type Seat struct {
	Student           value.ID
	StartedAt, EndsAt time.Time
	FinishedAt        *time.Time
	Over              bool // handed in or out of time, by the clock of the database
	SecondsLeft       int32
	Away, Answered    int32
	Signals           int32 // what else happened that a teacher may want to look at
	Connected         bool  // heard from within the last minute
	HeldAt            *time.Time
	Seed              int32
	Answers           map[value.ID]string
}

// SeatEvent is something that happened around the exam. Seconds are known once it is over.
type SeatEvent struct {
	ID         value.ID
	Kind       string
	Seconds    *int32
	HappenedAt time.Time
}

// Collect turns what a pupil answered on screen into the result a teacher would have typed. What has a key is marked;
// given holds the points of the teacher for the rest, and an empty answer needs none. While the pupil is still working
// there is no result.
func (p Paper) Collect(s Seat, given Result) Result {
	out := Result{Student: s.Student, Responses: map[value.ID]Response{}}
	if !s.Over {
		return out
	}
	for _, i := range p.Items {
		answer := s.Answers[i.ID]
		marked, ok := given.Responses[i.ID]
		switch {
		case HasKey(i.Question.Kind):
			if answer == "" {
				answer = Blank
			}
			out.Responses[i.ID] = Response{Item: i.ID, Answer: answer, Points: i.Earn(answer)}
		case ok:
			out.Responses[i.ID] = marked
		case answer == "":
			out.Responses[i.ID] = Response{Item: i.ID}
		}
	}
	return out
}

// Order is how one pupil sees n things. The same seed and place always give the same order.
func Order(seed int32, place, n int) []int {
	return pseudo.New(pseudo.NewPCG(uint64(uint32(seed)), uint64(place))).Perm(n) //nolint:gosec // An order, not a secret; both are never negative.
}
