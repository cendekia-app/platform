package application

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type DebitStore interface {
	DebitTasks(context.Context, domain.CashActor, int32, string) ([]domain.DebitTask, error)
	Payment(context.Context, domain.CashActor, domain.PaymentCommand) (domain.PurposePayment, bool, error)
	Payments(context.Context, string, string, int32, string) (domain.PurposePaymentPage, error)
	Withdrawal(context.Context, domain.CashActor, string, domain.CreateWithdrawalRequest) (domain.DebitRequest, bool, error)
	Decide(context.Context, domain.CashActor, domain.DeskDecision, string) (domain.DebitRequest, bool, error)
	Deductions(context.Context, domain.CashActor, string, domain.CreateDeductionsRequest) (domain.DeductionBatch, bool, error)
	Requests(context.Context, domain.DebitFilter) ([]domain.DebitRequest, error)
	Cancel(context.Context, domain.CashActor, domain.CancelDebit) (domain.DebitRequest, bool, error)
	Purpose(context.Context, domain.CashActor, domain.PurposeChange) (domain.DeductionPurpose, bool, error)
	Purposes(context.Context, domain.CashActor, []string, int32, string) (domain.DeductionPurposePage, error)
}

type Debits struct {
	People people.Service
	Roster roster.Service
	Store  DebitStore
	Roles  access.Service
	Clock  value.Clock
}

func (d Debits) Caller(ctx context.Context, permission string, write bool) (domain.CashActor, error) {
	if d.Store == nil || d.Roles == nil {
		return domain.CashActor{}, domain.ErrUnavailable
	}
	a, err := CashCaller(ctx, d.Roles, write)
	if err != nil {
		return a, err
	}
	err = d.Roles.Can(ctx, "finance."+permission, access.Target{HolderStaff: &a.Staff})
	if errors.Is(err, access.ErrForbidden) || errors.Is(err, access.ErrNotFound) {
		return a, domain.ErrForbidden
	}
	return a, err
}

func (d Debits) List(ctx context.Context, q domain.DebitFilter) ([]domain.DebitRequest, error) {
	if d.Store == nil || d.Roles == nil {
		return nil, domain.ErrUnavailable
	}
	day := value.Today(d.Clock)
	f, err := d.Roles.Filter(ctx, "finance."+q.Kind+".read", day)
	if errors.Is(err, access.ErrForbidden) {
		return nil, domain.ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	if !f.All {
		if d.Roster == nil {
			return nil, domain.ErrUnavailable
		}
		q.Students = []value.ID{}
		for _, class := range f.ClassGroups {
			ids, err := d.Roster.StudentsIn(ctx, class, day)
			if err != nil {
				return nil, err
			}
			q.Students = append(q.Students, ids...)
		}
	}
	return d.Store.Requests(ctx, q)
}
