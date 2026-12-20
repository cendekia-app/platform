package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func staffInput() StaffInput {
	return StaffInput{FullName: "Guru  Contoh", Gender: "female", Position: "teacher", StartsOn: wire("2026-07-01"), NUPTK: "0000000000000001", NIP: "000000000000000002", Phone: "+62800000000", Email: "staff@example.invalid"}
}

func TestStaffFirstAssignment(t *testing.T) {
	in := staffInput()
	s, nik, err := NewStaff(in)
	if err != nil {
		t.Fatal(err)
	}
	if nik != "" || s.Version != 1 || len(s.Assignments) != 1 || !slices.Equal(s.Positions(in.StartsOn), []string{"teacher"}) {
		t.Fatal("unexpected initial record")
	}
	if len(s.Positions(in.StartsOn.AddDays(-1))) != 0 {
		t.Error("position active too early")
	}
	if !s.Matches("RU  CON") || !s.Matches("00000000000000000") || !s.Matches(in.NUPTK) || s.Matches("00001") || s.Matches(in.Phone) {
		t.Error("incorrect search fields or normalization")
	}
}

func TestStaffInvalidFields(t *testing.T) {
	in := staffInput()
	in.NIP = strings.Repeat("1", 17)
	in.NUPTK = strings.Repeat("2", 15)
	in.NIK = strings.Repeat("3", 15)
	in.Phone = "12345"
	in.Email = "staff@"
	in.Position = "unknown"
	in.StartsOn = value.Date{}
	_, nik, err := NewStaff(in)
	if nik != "" || !slices.Equal(locations(err), []string{"body.assignment.position", "body.assignment.startsOn", "body.email", "body.nik", "body.nip", "body.nuptk", "body.phone"}) {
		t.Fatalf("unexpected validation fields %v", locations(err))
	}
	for _, raw := range []string{in.NIP, in.NUPTK, in.NIK, in.Phone, in.Email} {
		if strings.Contains(err.Error(), raw) {
			t.Error("validation leaked input")
		}
	}
}

func TestStaffAssignmentLifecycle(t *testing.T) {
	s, _, err := NewStaff(staffInput())
	if err != nil {
		t.Fatal(err)
	}
	first := s.Assignments[0]
	end := wire("2027-03-31")
	if _, err := s.AddAssignment("teacher", end); !errors.Is(err, ErrAssignmentExists) {
		t.Error("accepted duplicate position")
	}
	if _, _, err := s.EndAssignment(first.ID, 2, end); !errors.Is(err, ErrVersionMismatch) {
		t.Error("accepted stale version")
	}
	if _, _, err := s.EndAssignment(first.ID, 1, first.StartsOn.AddDays(-1)); err == nil {
		t.Error("accepted reversed dates")
	}
	ended, left, err := s.EndAssignment(first.ID, 1, end)
	if err != nil || left != 0 || ended.Version != 2 || !ended.Active(end) || ended.Active(end.AddDays(1)) {
		t.Fatalf("incorrect final assignment: %v", err)
	}
	s.Assignments[0] = ended
	if _, err := s.ChangePosition(first.ID, 2, "operator"); !errors.Is(err, ErrAssignmentEnded) {
		t.Error("changed ended assignment")
	}
	if _, err := s.AddAssignment("teacher", end); !errors.Is(err, ErrAssignmentExists) {
		t.Error("end day must be inclusive")
	}
	if _, err := s.AddAssignment("teacher", end.AddDays(1)); err != nil {
		t.Fatal(err)
	}
}

func TestStaffRemainingPositions(t *testing.T) {
	s, _, err := NewStaff(staffInput())
	if err != nil {
		t.Fatal(err)
	}
	first := s.Assignments[0]
	other, err := s.AddAssignment("operator", first.StartsOn)
	if err != nil {
		t.Fatal(err)
	}
	s.Assignments = append(s.Assignments, other)
	if _, err := s.ChangePosition(first.ID, 1, "operator"); !errors.Is(err, ErrAssignmentExists) {
		t.Error("change duplicated position")
	}
	changed, err := s.ChangePosition(other.ID, 1, "principal")
	if err != nil || changed.Position != "principal" || changed.Version != 2 {
		t.Fatalf("change: %v", err)
	}
	if _, left, err := s.EndAssignment(first.ID, 1, first.StartsOn); err != nil || left != 1 {
		t.Fatalf("remaining positions = %d, error %v", left, err)
	}
	if _, _, err := s.EndAssignment(value.NewID(), 1, first.StartsOn); !errors.Is(err, ErrNotFound) {
		t.Error("ended an unknown assignment")
	}
}

func TestStaffEdit(t *testing.T) {
	s := Staff{FullName: "Rina Susanti", NameKey: NameKey("Rina Susanti"), Gender: "female", NUPTK: "1234567890123456", Version: 3}
	str := func(v string) *string { return &v }
	if _, err := s.Edit(StaffPatch{FullName: str("X")}, 2); !errors.Is(err, ErrVersionMismatch) {
		t.Fatalf("stale version: %v", err)
	}
	e, err := s.Edit(StaffPatch{Phone: str("+6281234567890"), NUPTK: str(""), NIK: str("3201010101010001")}, 3)
	if err != nil || s.Version != 4 || s.NUPTK != "" || s.Phone != "+6281234567890" || s.NIKLastFour != "0001" || !e.NIKChanged {
		t.Fatalf("edit: %+v %+v %v", s, e, err)
	}
	for _, c := range e.Changes {
		if c.Field == "nik" && (c.Old != "" || c.New != "") {
			t.Fatalf("audit change carries a NIK value: %+v", c)
		}
	}
	if _, err := s.Edit(StaffPatch{NIP: str("123"), Email: str("rina@")}, 4); err == nil || s.Version != 4 {
		t.Fatalf("invalid values accepted: %v version %d", err, s.Version)
	}
	if e, err := s.Edit(StaffPatch{Phone: str("+6281234567890")}, 4); err != nil || len(e.Changes) != 0 || s.Version != 4 {
		t.Fatalf("no-op edit changed state: %+v %v v%d", e, err, s.Version)
	}
}

func TestMaskName(t *testing.T) {
	if got := MaskName("Rina  Susanti"); got != "R*** S******" {
		t.Fatalf("MaskName = %q", got)
	}
}
