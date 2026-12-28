package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestSafetyClosure(t *testing.T) {
	today, err := value.ParseDate("2026-12-26")
	if err != nil {
		t.Fatal(err)
	}
	j := RepairJob{Danger: true}
	assignment := RepairAssignment{WorkerID: value.NewID(), Due: today}
	proof := RepairCompletion{Safe: true, Result: "Selesai", Photo: []byte{1}}
	if !errors.Is(j.Finish(proof, today), ErrState) {
		t.Fatal("closed unassigned")
	}
	if !errors.Is(j.Assign(assignment, today.AddDays(1)), ErrInvalid) {
		t.Fatal("accepted past date")
	}
	if err = j.Assign(assignment, today); err != nil || j.Priority() != 0 {
		t.Fatal("assignment lost hazard")
	}
	for _, tc := range []struct {
		in   RepairCompletion
		want error
	}{
		{RepairCompletion{Safe: true, Result: "Selesai"}, ErrPhoto},
		{RepairCompletion{Result: "Selesai", Photo: []byte{1}}, ErrInvalid},
		{proof, nil}, {proof, ErrState},
	} {
		if err = j.Finish(tc.in, today); !errors.Is(err, tc.want) {
			t.Fatalf("finish: %v, expected %v", err, tc.want)
		}
	}
	if j.Priority() != 3 || !errors.Is(j.Assign(assignment, today), ErrState) {
		t.Fatal("completed job remained open")
	}
}
