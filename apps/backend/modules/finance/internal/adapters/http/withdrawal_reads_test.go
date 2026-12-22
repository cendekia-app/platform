package http

import (
	"context"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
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
	got, err := h.withdrawals(ctx, rows)
	if err != nil {
		t.Fatal(err)
	}
	mine, theirs := got[0], got[1]
	if !mine.RequestedByYou || theirs.RequestedByYou {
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
