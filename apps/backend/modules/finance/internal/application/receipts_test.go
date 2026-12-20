package application_test

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// memReceipts is an in-memory ReceiptStore that applies the filter the use case builds from the caller's relation.
type memReceipts struct {
	application.ReceiptStore
	rows    []domain.ReceiptSlip
	printed map[value.ID]bool
	marks   int
}

func (m *memReceipts) Receipts(_ context.Context, f application.ReceiptFilter) ([]domain.ReceiptSlip, error) {
	var out []domain.ReceiptSlip
	for _, r := range m.rows {
		if !f.All && !contains(f.Classes, r.Class) {
			continue
		}
		if (f.ID != nil && *f.ID != r.ID) || (f.Deposit != nil && *f.Deposit != r.Deposit) {
			continue
		}
		out = append(out, r)
	}
	return out, nil
}

func (m *memReceipts) MarkPrinted(_ context.Context, ids []value.ID, _ string) (map[value.ID]bool, error) {
	m.marks++
	before := map[value.ID]bool{}
	for _, id := range ids {
		before[id] = m.printed[id]
		m.printed[id] = true
	}
	return before, nil
}

func contains(ids []value.ID, id value.ID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

type recorder struct {
	audit.Service
	reads []audit.Read
	fail  bool
}

func (r *recorder) RecordRead(_ context.Context, read audit.Read) error {
	if r.fail {
		return errors.New("unavailable")
	}
	r.reads = append(r.reads, read)
	return nil
}

type staffNames struct{ names }

func (staffNames) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{FullName: "Ibu Sari"}, nil
}

func newReceipts(filter access.Filter, rows []domain.ReceiptSlip, student value.ID) (application.Receipts, *memReceipts, *recorder) {
	store := &memReceipts{rows: rows, printed: map[value.ID]bool{}}
	log := &recorder{}
	return application.Receipts{Store: store, Access: &readPolicy{filter: filter}, Audit: log,
		People: staffNames{names{byID: map[value.ID]string{student: "Aisyah Putri"}}}, Clock: value.SystemClock{}}, store, log
}

func TestReceiptsRelation(t *testing.T) {
	t.Parallel()
	ctx := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()}), "teacher")
	own, other, student := value.NewID(), value.NewID(), value.NewID()
	mine := domain.ReceiptSlip{ID: value.NewID(), Deposit: value.NewID(), Class: own, Student: student, Number: "R-1"}
	theirs := domain.ReceiptSlip{ID: value.NewID(), Deposit: value.NewID(), Class: other, Student: student, Number: "R-2"}
	u, _, log := newReceipts(access.Filter{ClassGroups: []value.ID{own}}, []domain.ReceiptSlip{mine, theirs}, student)

	rows, _, err := u.List(ctx, application.ReceiptFilter{}, 50, "")
	if err != nil || len(rows) != 1 || rows[0].ID != mine.ID || rows[0].StudentName != "Aisyah Putri" || rows[0].StaffName != "Ibu Sari" {
		t.Fatalf("list %v %v", rows, err)
	}
	if _, err := u.Get(ctx, theirs.ID); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Fatalf("another class's receipt: %v", err)
	}
	if _, err := u.Slips(ctx, theirs.Deposit); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Fatalf("another class's deposit: %v", err)
	}
	// A caller with no relation at all sees nothing, and nothing is read.
	none, _, denied := newReceipts(access.Filter{}, []domain.ReceiptSlip{mine}, student)
	if rows, _, err := none.List(ctx, application.ReceiptFilter{}, 50, ""); err != nil || len(rows) != 0 {
		t.Fatalf("no relation: %v %v", rows, err)
	}
	if len(denied.reads) != 0 {
		t.Fatal("logged an inaccessible receipt")
	}
	if len(log.reads) != 1 || log.reads[0].Operation != "listReceipts" {
		t.Fatalf("reads %+v", log.reads)
	}
}

// AC-019: the first print is the original, a second marks every slip SALINAN, and each is logged as a read.
func TestReceiptsReprint(t *testing.T) {
	t.Parallel()
	ctx := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()}), "teacher")
	class, student, deposit := value.NewID(), value.NewID(), value.NewID()
	rows := []domain.ReceiptSlip{{ID: value.NewID(), Deposit: deposit, Class: class, Student: student}, {ID: value.NewID(), Deposit: deposit, Class: class, Student: student}}
	u, _, log := newReceipts(access.Filter{ClassGroups: []value.ID{class}}, rows, student)
	first, err := u.Slips(ctx, deposit)
	if err != nil || len(first) != 2 || first[0].Copy || first[1].Copy {
		t.Fatalf("first print %v %v", first, err)
	}
	second, err := u.Slips(ctx, deposit)
	if err != nil || !second[0].Copy || !second[1].Copy || second[0].Number != first[0].Number {
		t.Fatalf("second print %v %v", second, err)
	}
	if len(log.reads) != 2 || log.reads[1].Operation != "getDepositReceipts" || log.reads[1].Purpose != "print" || log.reads[1].TargetCount != 2 {
		t.Fatalf("reads %+v", log.reads)
	}
}

// A print the audit log cannot record returns nothing and marks nothing.
func TestReceiptsFailClosed(t *testing.T) {
	t.Parallel()
	ctx := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()}), "teacher")
	class, student, deposit := value.NewID(), value.NewID(), value.NewID()
	rows := []domain.ReceiptSlip{{ID: value.NewID(), Deposit: deposit, Class: class, Student: student}}
	u, store, log := newReceipts(access.Filter{ClassGroups: []value.ID{class}}, rows, student)
	log.fail = true
	if _, err := u.Slips(ctx, deposit); err == nil || store.marks != 0 {
		t.Fatalf("print with a failed audit: %v, %d marks", err, store.marks)
	}
	if _, err := u.Get(ctx, rows[0].ID); err == nil {
		t.Fatal("a read the audit log refused was returned")
	}
	u.Audit = nil
	if _, err := u.Slips(ctx, deposit); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("no audit provider: %v", err)
	}
	// Printing is attributed to a subject.
	u2, _, _ := newReceipts(access.Filter{All: true}, rows, student)
	if _, err := u2.Slips(tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID()}), deposit); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("print without a subject: %v", err)
	}
}
