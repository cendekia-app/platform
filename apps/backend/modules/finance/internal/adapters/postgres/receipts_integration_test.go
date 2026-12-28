//go:build integration

package postgres_test

import (
	"context"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type relation struct {
	access.Service
	filter access.Filter
}

func (r relation) Filter(context.Context, string, value.Date) (access.Filter, error) {
	return r.filter, nil
}

type directoryNames struct {
	people.Service
	renamed bool
}

func (d directoryNames) StudentsByIDs(ctx context.Context, ids []value.ID) ([]people.StudentInfo, error) {
	scope, _ := tenancy.From(ctx)
	out := make([]people.StudentInfo, len(ids))
	for i, id := range ids {
		out[i] = people.StudentInfo{ID: id, UnitID: scope.Unit, FullName: "Murid Uji"}
		if d.renamed {
			out[i].FullName = "Updated"
		}
	}
	return out, nil
}

func (d directoryNames) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	if d.renamed {
		return people.StaffInfo{FullName: "Updated"}, nil
	}
	return people.StaffInfo{FullName: "Ibu Sari"}, nil
}

type readTrail struct {
	audit.Service
	reads []audit.Read
	fail  bool
}

func (r *readTrail) RecordRead(_ context.Context, read audit.Read) error {
	if r.fail {
		return errors.New("audit offline")
	}
	r.reads = append(r.reads, read)
	return nil
}

// AC-019 and FR-016/FR-017 on real Postgres: receipts follow the deposit's class, another class's receipt is not
// found, and the second print of a deposit marks every slip a copy and is logged as a read.
func TestReceiptsRelationAndReprint(t *testing.T) {
	t.Parallel()
	ctx, repo, _, owner, ids := setup(t, 4)
	ctx = tenancy.WithSubject(ctx, "teacher")
	a, b := &directory{staff: value.NewID(), class: value.NewID()}, &directory{staff: value.NewID(), class: value.NewID()}
	first, err := (postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: a, Numbers: a}).Submit(ctx, domain.Submission{CollectiveDeposit: deposit("a", ids[:2]), Class: a.class})
	if err != nil {
		t.Fatal(err)
	}
	second, err := (postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: b, Numbers: b}).Submit(ctx, domain.Submission{CollectiveDeposit: deposit("b", ids[2:]), Class: b.class})
	if err != nil {
		t.Fatal(err)
	}
	trail := &readTrail{}
	use := func(filter access.Filter) application.Receipts {
		return application.Receipts{Store: repo, Access: relation{filter: filter}, Audit: trail, People: directoryNames{}, Clock: value.SystemClock{}}
	}

	homeroom := use(access.Filter{ClassGroups: []value.ID{a.class}})
	history := application.DepositHistory{Audit: trail, Store: repo, Access: homeroom.Access, Clock: homeroom.Clock}
	page, next, err := history.List(ctx, application.DepositFilter{Limit: 1, Staff: &a.staff}, "")
	if err != nil || next != "" || len(page) != 1 || page[0].ID != first.ID || len(page[0].Lines) != 2 || page[0].Lines[0].Status == "" {
		t.Fatalf("class history: %v %v", page, err)
	}
	page, _, err = history.List(ctx, application.DepositFilter{Limit: 1, ID: &second.ID}, "")
	if err != nil || len(page) != 0 {
		t.Fatalf("foreign deposit: %v %v", page, err)
	}
	history.Access = relation{filter: access.Filter{All: true}}
	page, next, err = history.List(ctx, application.DepositFilter{Limit: 1}, "")
	if err != nil || next == "" || len(page) != 1 {
		t.Fatalf("first page: %v %v", page, err)
	}
	last, end, err := history.List(ctx, application.DepositFilter{Limit: 1}, next)
	if err != nil || end != "" || len(last) != 1 || page[0].ID == last[0].ID {
		t.Fatalf("last page: %v %v", last, err)
	}
	homeroom.People = directoryNames{renamed: true}
	if issued, err := homeroom.Get(ctx, first.Lines[0].Receipt); err != nil || issued.StudentName != "Murid Uji" || issued.StaffName != "Ibu Sari" || issued.ClassName != "7A" {
		t.Fatalf("issuance snapshot missing: %v", err)
	}
	homeroom.People = directoryNames{}
	rows, _, err := homeroom.List(ctx, application.ReceiptFilter{}, 50, "")
	if err != nil || len(rows) != 2 || rows[0].Class != a.class || rows[0].StudentName != "Murid Uji" || rows[0].StaffName != "Ibu Sari" {
		t.Fatalf("homeroom list: %v, %v", rows, err)
	}
	if _, err := homeroom.Get(ctx, second.Lines[0].Receipt); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Fatalf("another class's receipt: %v", err)
	}
	if got, err := homeroom.Get(ctx, first.Lines[0].Receipt); err != nil || got.Number != first.Lines[0].Number || got.Amount != 5000 {
		t.Fatalf("own receipt: %v, %v", got, err)
	}
	if _, err := homeroom.Slips(ctx, second.ID); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Fatalf("another class's deposit: %v", err)
	}
	zero := value.ID{}
	if _, err := homeroom.Get(ctx, zero); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Errorf("zero receipt: %v", err)
	}
	for _, filter := range []application.ReceiptFilter{{Deposit: &zero}, {Account: &zero}} {
		if page, next, err := homeroom.List(ctx, filter, 1, ""); err != nil || len(page) != 0 || next != "" {
			t.Errorf("zero filter: %d, %v", len(page), err)
		}
	}
	trail.fail = true
	if _, err := homeroom.Slips(ctx, first.ID); !errors.Is(err, domain.ErrAuditUnavailable) {
		t.Fatal(err)
	}
	trail.fail = false
	if _, err := homeroom.Slips(ctx, value.ID{}); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Errorf("zero deposit: %v", err)
	}
	var printed int
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM finance.receipt_print`).Scan(&printed); err != nil || printed != 0 {
		t.Fatalf("a refused print marked %d receipts (%v)", printed, err)
	}

	before := len(trail.reads)
	original, err := homeroom.Slips(ctx, first.ID)
	if err != nil || len(original) != 2 || original[0].Copy || original[1].Copy {
		t.Fatalf("first print: %v, %v", original, err)
	}
	homeroom.People = directoryNames{renamed: true}
	copies, err := homeroom.Slips(ctx, first.ID)
	if err != nil || len(copies) != 2 || !copies[0].Copy || !copies[1].Copy || copies[0].Number != original[0].Number {
		t.Fatalf("second print: %v, %v", copies, err)
	}
	if copies[0].StudentName != "Murid Uji" || copies[0].StaffName != "Ibu Sari" || copies[0].ClassName != "7A" {
		t.Error("reprint used renamed directory entries")
	}
	if got := trail.reads[before:]; len(got) != 2 || got[1].Operation != "getDepositReceipts" || got[1].Purpose != "print" || got[1].TargetCount != 2 {
		t.Fatalf("print reads: %+v", got)
	}

	// The principal sees both classes, in the deposit's line order; the other unit sees nothing.
	if rows, _, err := use(access.Filter{All: true}).List(ctx, application.ReceiptFilter{}, 50, ""); err != nil || len(rows) != 4 {
		t.Fatalf("all receipts: %d, %v", len(rows), err)
	}
	elsewhere := tenancy.WithSubject(tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Write: true}), "other")
	if rows, _, err := use(access.Filter{All: true}).List(elsewhere, application.ReceiptFilter{}, 50, ""); err != nil || len(rows) != 0 {
		t.Fatalf("another unit sees %d receipts (%v)", len(rows), err)
	}
	if _, err := use(access.Filter{All: true}).Slips(elsewhere, first.ID); !errors.Is(err, domain.ErrReceiptNotFound) {
		t.Fatalf("another unit prints: %v", err)
	}
	// receipt_print is append-only and belongs to its unit: another unit cannot mark this unit's receipts.
	if _, err := repo.MarkPrinted(elsewhere, []value.ID{first.Lines[0].Receipt}, "other"); err == nil {
		t.Fatal("another unit marked a receipt printed")
	}
	if _, err := owner.Exec(ctx, `UPDATE finance.receipt_print SET printed_by = 'x'`); err == nil {
		t.Fatal("a receipt print row was updated")
	}
	if err := owner.QueryRow(ctx, `SELECT count(*) FROM finance.receipt_print`).Scan(&printed); err != nil || printed != 2 {
		t.Fatalf("%d receipts marked, want the 2 of the printed deposit (%v)", printed, err)
	}
}

func TestReceiptsDepositPages(t *testing.T) {
	t.Parallel()
	ctx, repo, _, _, ids := setup(t, 2)
	ctx = tenancy.WithSubject(ctx, "teacher")
	a := &directory{staff: value.NewID(), class: value.NewID()}
	d, err := (postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: a, Numbers: a}).Submit(ctx, domain.Submission{CollectiveDeposit: deposit("pages", ids), Class: a.class})
	if err != nil {
		t.Fatal(err)
	}
	u := application.Receipts{Store: repo, Access: relation{filter: access.Filter{All: true}}, Audit: &readTrail{}, People: directoryNames{}, Clock: value.SystemClock{}}
	f := application.ReceiptFilter{Deposit: &d.ID}
	page, next, err := u.List(ctx, f, 1, "")
	if err != nil || len(page) != 1 || page[0].ID != d.Lines[0].Receipt || next == "" {
		t.Fatalf("first page: %v", err)
	}
	// Even a receipt sorting before the previous ID must appear at the next position.
	raw, err := base64.RawURLEncoding.DecodeString(next)
	if err != nil || len(raw) < 16 {
		t.Fatal("invalid cursor")
	}
	for i := len(raw) - 16; i < len(raw); i++ {
		raw[i] = 255
	}
	for _, cursor := range []string{next, base64.RawURLEncoding.EncodeToString(raw)} {
		page, next, err = u.List(ctx, f, 1, cursor)
		if err != nil || len(page) != 1 || page[0].ID != d.Lines[1].Receipt || next != "" {
			t.Fatalf("second page: %d rows, %v", len(page), err)
		}
	}
}

func TestConcurrentFirstPrint(t *testing.T) {
	t.Parallel()
	ctx, repo, _, _, ids := setup(t, 2)
	ctx = tenancy.WithSubject(ctx, "teacher")
	d := &directory{staff: value.NewID(), class: value.NewID()}
	first, err := (postgres.PendingStore{ReceiptNames: receiptNames, Repo: repo, Directory: d, Numbers: d}).Submit(ctx, domain.Submission{CollectiveDeposit: deposit("a", ids), Class: d.class})
	if err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	type result struct {
		slips []application.Slip
		err   error
	}
	results := make(chan result, 2)
	for range 2 {
		go func() {
			use := application.Receipts{Store: repo, Access: relation{filter: access.Filter{All: true}}, Audit: &readTrail{}, People: directoryNames{}, Clock: value.SystemClock{}}
			<-start
			slips, err := use.Slips(ctx, first.ID)
			results <- result{slips, err}
		}()
	}
	close(start)
	originals := 0
	for range 2 {
		r := <-results
		if r.err != nil || len(r.slips) != 2 || r.slips[0].Copy != r.slips[1].Copy {
			t.Errorf("inconsistent print: %d slips, %v", len(r.slips), r.err)
			continue
		}
		if !r.slips[0].Copy {
			originals++
		}
	}
	if originals != 1 {
		t.Errorf("got %d original batches, want 1", originals)
	}
}
