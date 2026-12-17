package domain

import (
	"regexp"
	"testing"
)

// makerNote matches the matrix notes that exclude the record's maker.
var makerNote = regexp.MustCompile(`(?i)holder-not|not own|requester excluded`)

func TestExcludesMakerFollowsTheMatrixNotes(t *testing.T) {
	t.Parallel()
	for _, g := range matrix {
		if g.Release != "" {
			continue
		}
		if want := makerNote.MatchString(g.Note); ExcludesMaker(g.Permission) != want {
			t.Errorf("ExcludesMaker(%q) = %v, want %v (note %q)", g.Permission, !want, want, g.Note)
		}
	}
	for p := range excludesMaker {
		if _, ok := Pilot(p); !ok {
			t.Errorf("%s is listed but is not a Pilot permission", p)
		}
	}
}

func TestReadsNeverExcludeTheMaker(t *testing.T) {
	t.Parallel()
	for p := range excludesMaker {
		if IsRead(p) {
			t.Errorf("%s is a read but excludes its maker", p)
		}
	}
}
