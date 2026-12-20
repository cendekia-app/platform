package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
)

func (d Debits) Receipt(ctx context.Context, r domain.DebitRequest) ([]byte, error) {
	if r.Status != "approved" || r.Approval == nil || r.PostingDate == nil {
		return nil, domain.Refusal("not-approved")
	}
	if d.People == nil || r.Approval.DeskStaffID == nil {
		return nil, domain.ErrUnavailable
	}
	student, err := d.People.Student(ctx, r.StudentID)
	if err != nil {
		return nil, err
	}
	staff, err := d.People.Staff(ctx, *r.Approval.DeskStaffID, *r.PostingDate)
	if err != nil {
		return nil, err
	}
	label := "Penarikan"
	if r.PurposeName != nil {
		label = *r.PurposeName
	}
	var p page
	p.text(42, 780, 18, "Bukti transaksi tabungan")
	p.text(42, 745, 10, r.ID.String())
	for i, line := range []string{"Siswa: " + student.FullName, "Tujuan: " + label, "Jumlah: " + r.Amount.String(), "Tanggal: " + r.PostingDate.String(), "Persetujuan: PIN di loket", "Petugas: " + staff.FullName} {
		p.text(42, 696-30*i, 12, line)
	}
	return savingsPDF([]page{p}), nil
}
