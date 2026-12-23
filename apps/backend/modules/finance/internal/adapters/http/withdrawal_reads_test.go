package http

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type staffRoles struct {
	access.Service
	staff value.ID
}

func (r staffRoles) CurrentStaff(context.Context) (value.ID, error) { return r.staff, nil }
func (staffRoles) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, nil
}

type deskNames struct{ student, staff value.ID }

func (n deskNames) StudentsByIDs(context.Context, []people.StudentID) ([]people.StudentInfo, error) {
	return []people.StudentInfo{{ID: n.student, FullName: "Siswa Contoh"}}, nil
}

func (n deskNames) Staff(_ context.Context, id people.StaffID, _ value.Date) (people.StaffInfo, error) {
	if id != n.staff {
		return people.StaffInfo{}, people.ErrNotFound
	}
	return people.StaffInfo{ID: id, FullName: "Petugas Contoh"}, nil
}

func TestWithdrawalsNameStudentAndRequester(t *testing.T) {
	me, other, student := value.NewID(), value.NewID(), value.NewID()
	h := &Savings{Names: deskNames{student: student, staff: me}}
	ctx := tenancy.With(t.Context(), tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Write: true})
	rows := []application.Deduction{
		{StudentID: student, RequestedBy: me, RequestedAt: time.Unix(0, 0), ReceiptNumber: "TRK-1"},
		{StudentID: student, RequestedBy: other, RequestedAt: time.Unix(0, 0)},
	}
	h.Requests.Roles = staffRoles{staff: me}
	got := h.withdrawals(ctx, rows)
	mine, theirs := got[0], got[1]
	if mine.RequestedByYou == nil || !*mine.RequestedByYou || theirs.RequestedByYou == nil || *theirs.RequestedByYou {
		t.Fatalf("requestedByYou = %v, %v", mine.RequestedByYou, theirs.RequestedByYou)
	}
	if mine.StudentName == nil || *mine.StudentName != "Siswa Contoh" || mine.RequestedByName == nil || *mine.RequestedByName != "Petugas Contoh" {
		t.Fatalf("names = %+v", mine)
	}
	if theirs.RequestedByName != nil {
		t.Fatal("an unknown requester must stay unnamed")
	}
	if mine.ReceiptNumber == nil || *mine.ReceiptNumber != "TRK-1" || theirs.ReceiptNumber != nil {
		t.Fatalf("receipt numbers = %v, %v", mine.ReceiptNumber, theirs.ReceiptNumber)
	}
}

// brokenRoles knows who is signed in but cannot list role members.
type brokenRoles struct{ staffRoles }

func (brokenRoles) MembersWithRole(context.Context, string) ([]value.ID, error) {
	return nil, errors.New("directory down")
}

type unknownCaller struct{ staffRoles }

func (unknownCaller) CurrentStaff(context.Context) (value.ID, error) {
	return value.ID{}, errors.New("directory down")
}

type brokenNames struct{}

func (brokenNames) StudentsByIDs(context.Context, []people.StudentID) ([]people.StudentInfo, error) {
	return nil, errors.New("directory down")
}

func (brokenNames) Staff(context.Context, people.StaffID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{}, errors.New("directory down")
}

// A withdrawal that is already recorded stays readable when the optional facts cannot be looked up.
func TestWithdrawalsSurviveFailedLookups(t *testing.T) {
	me := value.NewID()
	rows := []application.Deduction{{ID: value.NewID(), StudentID: value.NewID(), RequestedBy: me, RequestedAt: time.Unix(0, 0)}}

	h := &Savings{Names: brokenNames{}}
	h.Requests.Roles = brokenRoles{staffRoles{staff: me}}
	got := h.withdrawals(t.Context(), rows)
	if got[0].ID != rows[0].ID || got[0].StudentName != nil || got[0].RequestedByName != nil {
		t.Fatalf("row = %+v", got[0])
	}
	if got[0].RequestedByYou == nil || !*got[0].RequestedByYou {
		t.Fatal("the requester must be recognised without the role lists")
	}

	h.Requests.Roles = unknownCaller{}
	got = h.withdrawals(t.Context(), rows)
	if got[0].RequestedByYou != nil {
		t.Fatal("an unknown caller must not read as not the requester")
	}
}

type readLog struct {
	audit.Service
	reads []audit.Read
	err   error
}

func (l *readLog) RecordRead(_ context.Context, r audit.Read) error {
	l.reads = append(l.reads, r)
	return l.err
}

// Names leave the server only after the read is on record (audit FR-010).
func TestWithdrawalReadsAreRecorded(t *testing.T) {
	me, student := value.NewID(), value.NewID()
	rows := []application.Deduction{{ID: value.NewID(), StudentID: student, RequestedBy: me, RequestedAt: time.Unix(0, 0)}}
	log := &readLog{}
	h := &Savings{Names: deskNames{student: student, staff: me}}
	h.Requests.Roles = staffRoles{staff: me}
	h.Receipts.Audit = log

	got := h.viewedWithdrawals(t.Context(), "listWithdrawals", rows)
	if got[0].StudentName == nil || got[0].RequestedByName == nil {
		t.Fatalf("row = %+v", got[0])
	}
	if len(log.reads) != 1 || log.reads[0].Operation != "listWithdrawals" || log.reads[0].TargetCount != 1 || log.reads[0].TargetIDs[0] != rows[0].ID {
		t.Fatalf("reads = %+v", log.reads)
	}

	log.err = errors.New("audit down")
	got = h.viewedWithdrawals(t.Context(), "getWithdrawal", rows)
	if got[0].StudentName != nil || got[0].RequestedByName != nil {
		t.Fatal("an unrecorded read must not carry names")
	}
}
