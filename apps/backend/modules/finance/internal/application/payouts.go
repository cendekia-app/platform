package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// PayoutFilter selects payouts and payments. Scope is what the caller may read.
type PayoutFilter struct {
	Scope      access.Filter
	ID, Batch  value.ID
	Status     []string
	DueBy      *value.Date
	Before     value.ID
	Limit      int32
	Query      string
	Class      value.ID
	OnlyLeaver bool
	Offset     int
}

// maxRunningPayouts bounds one read of a unit's running payouts; a unit has at most a few at a time.
const maxRunningPayouts = 200

// EveryPayout reads the unit's payouts without a class limit, for rules that hold for the whole unit.
func EveryPayout() PayoutFilter {
	return PayoutFilter{Scope: access.Filter{All: true}, Limit: maxRunningPayouts}
}

// Sees reports whether the caller may read a row of class.
func (q PayoutFilter) Sees(class *value.ID) bool {
	return q.Scope.All || class != nil && slices.Contains(q.Scope.ClassGroups, *class)
}

type PayoutStore interface {
	PayoutBatches(context.Context, PayoutFilter) ([]domain.PayoutBatch, error)
	PlanPayout(context.Context, domain.CashActor, domain.PayoutPlan) (domain.PayoutBatch, bool, error)
	DecidePayout(context.Context, domain.CashActor, domain.PayoutDecision) (domain.PayoutBatch, error)
	DuePayouts(context.Context, PayoutFilter) ([]domain.DuePayout, error)
	Payouts(context.Context, PayoutFilter) ([]domain.Payout, error)
	PayPayout(context.Context, domain.CashActor, domain.PayCommand, string) (domain.Payout, bool, error)
}

// Payouts hands savings back to guardians (0029).
type Payouts struct {
	Store   PayoutStore
	Roles   access.Service
	People  StudentNames
	Classes roster.ClassNames
	Clock   value.Clock
}

// StudentNames is the part of people.Service that names pupils.
type StudentNames interface {
	StudentsByIDs(ctx context.Context, ids []people.StudentID) ([]people.StudentInfo, error)
}

// DuePage is one page of the desk list with the totals of the whole list the caller may see.
type DuePage struct {
	Items []domain.DuePayout
	Count int32
	Total value.Rupiah
	Next  int
}

func (s Payouts) scope(ctx context.Context) (access.Filter, error) {
	if s.Roles == nil || s.Clock == nil {
		return access.Filter{}, domain.ErrUnavailable
	}
	return readScope(ctx, s.Roles, s.Clock, "payout.read")
}

// Batches lists the payouts of the classes the caller may read.
func (s Payouts) Batches(ctx context.Context, q PayoutFilter) ([]domain.PayoutBatch, error) {
	var err error
	if q.Scope, err = s.scope(ctx); err != nil {
		return nil, err
	}
	return s.Store.PayoutBatches(ctx, q)
}

// Paid lists payments, newest first.
func (s Payouts) Paid(ctx context.Context, q PayoutFilter) ([]domain.Payout, error) {
	var err error
	if q.Scope, err = s.scope(ctx); err != nil {
		return nil, err
	}
	return s.Store.Payouts(ctx, q)
}

// Plan saves a payout for the principal to approve. Every class must exist in the unit.
func (s Payouts) Plan(ctx context.Context, p domain.PayoutPlan) (domain.PayoutBatch, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.PayoutBatch{}, false, err
	}
	if s.Classes == nil {
		return domain.PayoutBatch{}, false, domain.ErrUnavailable
	}
	for _, class := range p.Classes {
		if _, err = s.Classes.ClassName(ctx, class); errors.Is(err, roster.ErrNotFound) {
			return domain.PayoutBatch{}, false, domain.ErrPayoutClassAbsent
		} else if err != nil {
			return domain.PayoutBatch{}, false, fmt.Errorf("check payout class: %w", err)
		}
	}
	return s.Store.PlanPayout(ctx, a, p)
}

func (s Payouts) Decide(ctx context.Context, d domain.PayoutDecision) (domain.PayoutBatch, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.PayoutBatch{}, err
	}
	return s.Store.DecidePayout(ctx, a, d)
}

func (s Payouts) Pay(ctx context.Context, c domain.PayCommand, pin string) (domain.Payout, bool, error) {
	a, err := CashCaller(ctx, s.Roles, true)
	if err != nil {
		return domain.Payout{}, false, err
	}
	return s.Store.PayPayout(ctx, a, c, pin)
}

// Due lists who may be paid today, by name (FR-003, FR-004). Pupils who left come with the others.
func (s Payouts) Due(ctx context.Context, q PayoutFilter) (DuePage, error) {
	var err error
	if q.Scope, err = s.scope(ctx); err != nil {
		return DuePage{}, err
	}
	due, err := s.Store.DuePayouts(ctx, q)
	if err != nil {
		return DuePage{}, err
	}
	if due, err = s.named(ctx, due); err != nil {
		return DuePage{}, err
	}
	return duePage(due, q)
}

// named fills in the pupils' names. A pupil without one stays on the list: their money must not disappear from it.
func (s Payouts) named(ctx context.Context, due []domain.DuePayout) ([]domain.DuePayout, error) {
	if s.People == nil {
		return nil, domain.ErrUnavailable
	}
	names := make(map[value.ID]string, len(due))
	for chunk := range slices.Chunk(due, 500) {
		ids := make([]value.ID, len(chunk))
		for i, d := range chunk {
			ids[i] = d.Student
		}
		students, err := s.People.StudentsByIDs(ctx, ids)
		if err != nil {
			return nil, fmt.Errorf("name payout pupils: %w", err)
		}
		for _, p := range students {
			names[p.ID] = p.FullName
		}
	}
	for i := range due {
		due[i].Name = names[due[i].Student]
	}
	return due, nil
}

func duePage(due []domain.DuePayout, q PayoutFilter) (DuePage, error) {
	words := strings.Fields(strings.ToLower(q.Query))
	due = slices.DeleteFunc(due, func(d domain.DuePayout) bool {
		if q.Class != (value.ID{}) && (d.Class == nil || *d.Class != q.Class) || q.OnlyLeaver && !d.Left() {
			return true
		}
		name := strings.ToLower(d.Name)
		return slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(name, w) })
	})
	slices.SortFunc(due, func(a, b domain.DuePayout) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Account.String(), b.Account.String())
	})
	page := DuePage{Items: []domain.DuePayout{}}
	for _, d := range due {
		page.Count++
		sum, err := ledger.ExactSum(page.Total, d.Balance)
		if err != nil {
			return page, fmt.Errorf("total due savings: %w", err)
		}
		page.Total = sum
	}
	if q.Offset >= len(due) {
		return page, nil
	}
	end := min(len(due), q.Offset+int(q.Limit))
	page.Items = due[q.Offset:end]
	if end < len(due) {
		page.Next = end
	}
	return page, nil
}
