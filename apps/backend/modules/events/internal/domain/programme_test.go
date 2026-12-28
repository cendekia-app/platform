package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestProgrammeReview(t *testing.T) {
	author := Actor{Account: value.NewID(), Staff: value.NewID(), All: true}
	other := Actor{Account: value.NewID(), Staff: value.NewID(), All: true}
	for _, tc := range []struct {
		by   Actor
		want error
	}{{author, ErrSelf}, {Actor{Account: author.Account, Staff: other.Staff, All: true}, ErrSelf}, {Actor{Account: other.Account, Staff: author.Staff, All: true}, ErrSelf}, {other, nil}} {
		p := Programme{}
		err := p.Draft(author, Schedule{Version: 1}, ProgrammeDraft{CalendarVersion: 1, Capacity: 1, Venue: "Aula", Proposal: "P-1", Funding: "Sekolah", Tasks: []CommitteeTask{{Work: "Pintu", StaffID: other.Staff}}}, map[value.ID]bool{other.Staff: true})
		if err != nil {
			t.Fatal(err)
		}
		if err = p.Approve(tc.by, true); !errors.Is(err, tc.want) {
			t.Fatalf("approval %v", err)
		}
	}
}
