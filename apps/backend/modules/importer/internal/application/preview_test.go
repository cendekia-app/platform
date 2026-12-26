package application

import (
	"context"
	"reflect"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type owners struct {
	order   []string
	student bool
	id      value.ID
}

func (o *owners) result(kind string, n int) []people.RowOutcome {
	o.order = append(o.order, kind)
	out := make([]people.RowOutcome, n)
	for i := range out {
		out[i] = people.RowOutcome{Row: int32(i + 2), RecordID: &o.id, Action: "created"}
	}
	return out
}

func (o *owners) ImportStaff(_ context.Context, r []people.StaffRow) ([]people.RowOutcome, error) {
	return o.result("staff", len(r)), nil
}

func (o *owners) ImportClassGroups(_ context.Context, r []roster.ClassGroupRow) ([]people.RowOutcome, error) {
	return o.result("class_groups", len(r)), nil
}

func (o *owners) ImportStudents(_ context.Context, r []people.StudentRow) ([]people.RowOutcome, error) {
	o.student = true
	return o.result("students", len(r)), nil
}

func (o *owners) ImportPlacements(_ context.Context, r []roster.PlacementRow) ([]people.RowOutcome, error) {
	return o.result("placements", len(r)), nil
}

func (o *owners) ImportGuardians(_ context.Context, r []people.GuardianRow) ([]people.RowOutcome, error) {
	out := o.result("guardians", len(r))
	if !o.student {
		for i := range out {
			out[i].Action = "rejected"
			out[i].RecordID = nil
			out[i].Issues = []people.RowIssue{{Code: "reference-not-found", Severity: "error"}}
		}
	}
	return out, nil
}

func TestPreviewMatchesReplay(t *testing.T) {
	var rows []Row
	sizes := []int{10, 4, 120, 180}
	for j, s := range sheets {
		for i := range sizes[j] {
			rows = append(rows, Row{Sheet: s.kind, Number: int32(i + 2), Cells: map[string]string{"Rombel": "7C"}})
		}
	}
	id := value.NewID()
	run := func() Preview {
		f := &owners{id: id}
		p, e := (Engine{People: f, Roster: f}).Apply(t.Context(), rows, value.Date{})
		if e != nil || p.Status != "ready" || len(p.Digest) != 64 || !reflect.DeepEqual(f.order, []string{"staff", "class_groups", "students", "placements", "guardians"}) {
			t.Fatalf("validation %v order %v", e, f.order)
		}
		for i, s := range sheets {
			if int(p.Counts[s.kind]["create"]) != sizes[i] {
				t.Fatal(s.kind)
			}
		}
		return p
	}
	if !reflect.DeepEqual(run(), run()) {
		t.Fatal("different preview outcomes")
	}
}

func TestExclusionsRevalidate(t *testing.T) {
	rows := []Row{{Sheet: "students", Number: 2, Problems: []people.RowIssue{{Severity: "error", Code: "invalid-date"}}}, {Sheet: "guardians", Number: 2}, {Sheet: "guardians", Number: 3}}
	f := &owners{}
	e := Engine{People: f, Roster: f}
	rows[0].Excluded = true
	p, err := e.Apply(t.Context(), rows, value.Date{})
	if err != nil || p.Status != "has_errors" || p.Counts["guardians"]["error"] != 2 {
		t.Fatalf("recheck %v", err)
	}
	for i := 1; i < 3; i++ {
		if p.Rows[i].Issues[0].Code != "reference-not-found" {
			t.Fatal("missing dependency error")
		}
		rows[i].Excluded = true
	}
	p, err = e.Apply(t.Context(), rows, value.Date{})
	if err != nil || p.Status != "ready" {
		t.Fatal("excluded rows blocked preview")
	}
}

func TestProvenance(t *testing.T) {
	today, _ := value.ParseDate("2026-01-01")
	future, _ := value.ParseDate("2026-01-02")
	unit := value.NewID()
	p := Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Revision: "1", Extracted: today}
	if !p.Valid(unit, today) {
		t.Fatal("lost leading zeroes")
	}
	for _, change := range []func(*Provenance){func(q *Provenance) { q.Extracted = future }, func(q *Provenance) { q.Namespace = "npsn" }, func(q *Provenance) { q.Revision = "2" }, func(q *Provenance) { q.Namespace = "local_unit"; q.Identifier = value.NewID().String() }} {
		q := p
		change(&q)
		if q.Valid(unit, today) {
			t.Fatal("accepted bad provenance")
		}
	}
}

func TestDigestCoversChangedFields(t *testing.T) {
	o := Outcome{Row: Row{Sheet: "students", Number: 2}, Action: "update", ChangedFields: []string{"address"}}
	first := summarize([]Outcome{o}).Digest
	o.ChangedFields = []string{"fullName", "address"}
	second := summarize([]Outcome{o}).Digest
	if first == second {
		t.Fatal("changed overwrite set kept the digest")
	}
	o.ChangedFields = []string{"address", "fullName"}
	if second != summarize([]Outcome{o}).Digest {
		t.Fatal("field order changed digest")
	}
}
