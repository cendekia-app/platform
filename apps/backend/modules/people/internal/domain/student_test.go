package domain

import (
	"errors"
	"slices"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// All people and numbers below are synthetic.

func day(t *testing.T, s string) Day {
	t.Helper()
	d, ferr := ParseDay(wire(s), "test")
	if ferr != nil {
		t.Fatal(ferr)
	}
	return d
}

// wire is a valid wire date for a test literal.
func wire(s string) value.Date {
	v, err := value.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return v
}

func ahmad() StudentInput {
	in := StudentInput{FullName: "Ahmad Fauzi", Gender: "male", BirthDate: wire("2016-05-12"), NISN: "0161234567"}
	in.Admission.Kind = "new"
	return in
}

func locations(err error) []string {
	var verr *ValidationError
	if !errors.As(err, &verr) {
		return nil
	}
	var out []string
	for _, f := range verr.Fields {
		out = append(out, f.Location)
	}
	slices.Sort(out)
	return out
}

func TestNewStudent(t *testing.T) {
	today := day(t, "2027-01-11")
	s, entry, err := NewStudent(ahmad(), today)
	if err != nil {
		t.Fatal(err)
	}
	// AC-021: active, a registered entry, version 1.
	if s.Status != StudentActive || s.Version != 1 || s.NISN != "0161234567" || s.NameKey != "ahmad fauzi" {
		t.Errorf("student = %+v", s)
	}
	if entry.Event != EventRegistered || entry.To != StudentActive || entry.EffectiveOn != today || entry.From != "" {
		t.Errorf("entry = %+v", entry)
	}

	in := ahmad()
	in.Admission.Kind = "transfer_in"
	in.Admission.OriginSchoolName = "SD Contoh"
	in.Admission.OriginNPSN = "20212345"
	if _, entry, err := NewStudent(in, today); err != nil || entry.Event != EventTransferredIn {
		t.Errorf("transfer in: %+v, %v", entry, err)
	}
}

func TestNewStudentReportsEveryField(t *testing.T) {
	today := day(t, "2027-01-11")
	// AC-022: one error per field, none echoing a value.
	in := ahmad()
	in.NISN = "016123456"
	in.NIK = "12345"
	in.NIS = "A B"
	in.Admission.OriginNPSN = "2021234"
	in.BirthDate = wire("2027-01-12")
	_, _, err := NewStudent(in, today)
	want := []string{"body.admission.originNpsn", "body.birthDate", "body.nik", "body.nis", "body.nisn"}
	if got := locations(err); !slices.Equal(got, want) {
		t.Errorf("locations = %v, want %v", got, want)
	}

	in = StudentInput{FullName: "  ", Gender: "x", BirthDate: wire("1996-12-31")}
	_, _, err = NewStudent(in, today)
	want = []string{"body.admission.kind", "body.birthDate", "body.fullName", "body.gender"}
	if got := locations(err); !slices.Equal(got, want) {
		t.Errorf("locations = %v, want %v", got, want)
	}

	in = ahmad()
	in.Admission.Kind = "transfer_in"
	_, _, err = NewStudent(in, today)
	if got := locations(err); !slices.Equal(got, []string{"body.admission.originSchoolName"}) {
		t.Errorf("transfer in without origin: %v", got)
	}
	in.Admission.OriginSchoolName = " \t "
	_, _, err = NewStudent(in, today)
	if got := locations(err); !slices.Equal(got, []string{"body.admission.originSchoolName"}) {
		t.Errorf("transfer in with a blank origin: %v", got)
	}
	in.Admission.OriginSchoolName = "SD Contoh"
	if _, _, err := NewStudent(in, today); err != nil {
		t.Errorf("transfer in with an origin: %v", err)
	}

	in = ahmad()
	in.NIS, in.NIK = "   ", ""
	if s, _, err := NewStudent(in, today); err != nil || s.NIS != "" {
		t.Errorf("blank optional fields: %+v, %v", s, err)
	}
}

func TestBirthDateBounds(t *testing.T) {
	today := day(t, "2027-01-11")
	for date, ok := range map[value.Date]bool{
		wire("2027-01-11"): true,  // today
		wire("1997-01-11"): true,  // exactly 30 years
		wire("1997-01-10"): false, // over 30 years
		wire("2027-01-12"): false, // tomorrow
		{}:                 false, // missing
	} {
		in := ahmad()
		in.BirthDate = date
		if _, _, err := NewStudent(in, today); (err == nil) != ok {
			t.Errorf("birth date %s: err = %v, want ok %v", date, err, ok)
		}
	}
}

func active(t *testing.T) Student {
	t.Helper()
	in := ahmad()
	in.NIK = "3201010101010001"
	in.Address = "Jl. Melati 1"
	s, _, err := NewStudent(in, day(t, "2026-07-13"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func ptr[T any](v T) *T { return &v }

func TestEdit(t *testing.T) {
	today := day(t, "2027-01-11")
	s := active(t)
	// AC-028: address old -> new, NIK masked.
	changes, err := s.Edit(StudentPatch{Address: ptr("Jl. Kenanga 2"), NIK: ptr("3201010101010002")}, 1, today)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{
		{Field: "nik", Old: "************0001", New: "************0002"},
		{Field: "address", Old: "Jl. Melati 1", New: "Jl. Kenanga 2"},
	}
	if !slices.Equal(changes, want) || s.Version != 2 {
		t.Errorf("changes = %+v, version %d", changes, s.Version)
	}

	// AC-027: the second operator still holds version 1.
	if _, err := s.Edit(StudentPatch{Address: ptr("Jl. Mawar 3")}, 1, today); !errors.Is(err, ErrVersionMismatch) {
		t.Errorf("stale version: err = %v", err)
	}
	if s.Address != "Jl. Kenanga 2" {
		t.Errorf("stale edit changed the address to %q", s.Address)
	}

	// Clearing an optional field and a no-op patch.
	if changes, err := s.Edit(StudentPatch{NIK: ptr("")}, 2, today); err != nil || len(changes) != 1 || s.NIK != "" {
		t.Errorf("clear NIK: %+v, %v", changes, err)
	}
	if changes, err := s.Edit(StudentPatch{FullName: ptr(" Ahmad  Fauzi ")}, 3, today); err != nil || changes != nil || s.Version != 3 {
		t.Errorf("no-op edit: %+v, %v, version %d", changes, err, s.Version)
	}

	// A bad field leaves the student untouched.
	if _, err := s.Edit(StudentPatch{NISN: ptr("123"), Address: ptr("Jl. Mawar 3")}, 3, today); !slices.Equal(locations(err), []string{"body.nisn"}) || s.Address != "Jl. Kenanga 2" {
		t.Errorf("bad edit: err = %v, address %q", err, s.Address)
	}
}

func TestGraduateAndWithdraw(t *testing.T) {
	s := active(t)
	// AC-034: missing or unknown reason.
	for _, reason := range []string{"", "pindah_kota"} {
		if _, err := s.Withdraw(wire("2027-02-01"), reason); !slices.Equal(locations(err), []string{"body.reason"}) {
			t.Errorf("reason %q: err = %v", reason, err)
		}
	}
	if _, err := s.Withdraw(wire("2026-07-12"), "moved_away"); !slices.Equal(locations(err), []string{"body.effectiveOn"}) {
		t.Errorf("date before status since: err = %v", err)
	}
	entry, err := s.Withdraw(wire("2027-02-01"), "moved_away")
	if err != nil {
		t.Fatal(err)
	}
	if s.Status != StudentWithdrawn || s.StatusSince.String() != "2027-02-01" || s.Version != 2 {
		t.Errorf("student = %+v", s)
	}
	if entry.Event != EventWithdrawn || entry.From != StudentActive || entry.To != StudentWithdrawn || entry.WithdrawalReason != "moved_away" {
		t.Errorf("entry = %+v", entry)
	}

	// AC-062: a student who left is read-only.
	if _, err := s.Graduate(wire("2027-06-20")); !errors.Is(err, ErrStudentNotActive) {
		t.Errorf("graduate after withdrawal: err = %v", err)
	}
	if _, err := s.Edit(StudentPatch{Address: ptr("x")}, 2, day(t, "2027-03-01")); !errors.Is(err, ErrStudentReadOnly) {
		t.Errorf("edit after withdrawal: err = %v", err)
	}

	g := active(t)
	if entry, err := g.Graduate(wire("2027-06-20")); err != nil || entry.Event != EventGraduated || g.Status != StudentGraduated {
		t.Errorf("graduate: %+v, %v", entry, err)
	}
}
