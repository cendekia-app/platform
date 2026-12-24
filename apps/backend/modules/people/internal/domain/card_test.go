package domain

import (
	"errors"
	"regexp"
	"testing"
)

func TestCardStopsWorking(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		card Card
		want string
	}{
		"in use":          {Card{}, ""},
		"lost":            {Card{Blocked: "lost"}, "lost"},
		"holder left":     {Card{HasLeft: true}, HolderLeft},
		"lost, then left": {Card{Blocked: "lost", HasLeft: true}, "lost"},
	} {
		if got := c.card.Reason(); got != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}

func TestCardCanBlock(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		card    Card
		version int32
		want    error
	}{
		"in use":      {Card{Version: 1}, 1, nil},
		"old version": {Card{Version: 2}, 1, ErrVersionMismatch},
		"blocked":     {Card{Version: 2, Blocked: "lost"}, 2, ErrCardBlocked},
	} {
		if err := c.card.CanBlock(c.version); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

func TestNewCardCode(t *testing.T) {
	t.Parallel()
	pattern, seen := regexp.MustCompile("^[A-Z2-7]{26}$"), map[string]bool{}
	for range 1000 {
		code := NewCardCode()
		if seen[code] || !pattern.MatchString(code) {
			t.Fatal("a card code repeats or does not fit the card")
		}
		seen[code] = true
	}
}
