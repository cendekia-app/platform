package application_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

type receiptPeople struct{ people.Service }

func (receiptPeople) Student(context.Context, value.ID) (people.StudentInfo, error) {
	return people.StudentInfo{FullName: "Siswa Contoh"}, nil
}

func (receiptPeople) Staff(context.Context, value.ID, value.Date) (people.StaffInfo, error) {
	return people.StaffInfo{FullName: "Petugas Contoh"}, nil
}

func TestDebitReceipt(t *testing.T) {
	service := application.Debits{People: receiptPeople{}}
	d := domain.DebitRequest{ID: value.NewID(), StudentID: value.NewID(), Amount: 25000, Status: "pending_approval"}
	if _, err := service.Receipt(t.Context(), d); !errors.Is(err, domain.Refusal("not-approved")) {
		t.Fatal(err)
	}
	d.Status = "approved"
	d.PostingDate = new(value.Today(value.SystemClock{}))
	d.Approval = &domain.Approval{DeskStaffID: new(value.NewID()), Channel: "teller_pin"}
	for _, label := range []string{"Penarikan", "Atlas"} {
		if label == "Atlas" {
			d.PurposeName = &label
		}
		times := make([]time.Duration, 0, 50)
		for range 50 {
			start := time.Now()
			data, err := service.Receipt(t.Context(), d)
			times = append(times, time.Since(start))
			if err != nil {
				t.Fatal(err)
			}
			for _, part := range []string{"%PDF", "Siswa Contoh", "Petugas Contoh", "PIN di loket", label, "Rp25.000", d.PostingDate.String()} {
				if !bytes.Contains(data, []byte(part)) {
					t.Fatal(part)
				}
			}
		}
		slices.Sort(times)
		if times[47] > 2*time.Second {
			t.Fatal(times[47])
		}
	}
}
