package domain

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestActivationRules(t *testing.T) {
	t.Parallel()
	today, err := value.ParseDate("2027-01-01")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		students, groups int32
		ok               bool
	}{{950, 95, true}, {949, 100, false}, {1000, 94, false}, {0, 0, false}, {1001, 100, false}} {
		r := ActivationRecord{ActivationFacts: ActivationFacts{StudentsSubmitted: 1000, StudentsRecorded: tc.students, ClassGroupsSubmitted: 100, ClassGroupsRecorded: tc.groups}}
		if (r.CheckCounts() == nil) != tc.ok {
			t.Errorf("unexpected outcome for %+v", tc)
		}
	}
	r := CreateActivationRecordRequest{UnitID: value.NewID(), SignedDocumentUploadID: value.NewID()}
	for _, n := range []int{-8, -7, 0, 7, 8} {
		r.ActivatedOn = today.AddDays(n)
		if (r.Validate(today) == nil) != (n >= -7 && n <= 7) {
			t.Errorf("day offset %d", n)
		}
	}
	r.ActivatedOn = today
	id := value.NewID()
	r.Supersedes = &id
	for _, reason := range []string{"", "too short", "                      ", "backdated by one week\nonly"} {
		r.SupersedeReason = reason
		if r.Validate(today) == nil {
			t.Error("invalid correction accepted")
		}
	}
}
