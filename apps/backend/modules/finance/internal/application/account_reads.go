package application

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// AccountView includes the matching card even if it has been replaced.
type AccountView struct {
	domain.Account
	Pending          value.Rupiah
	Name, CardStatus string
	Class, CardID    value.ID
	CardVersion      int32
}

// AccountFilter limits accounts before sorting and paging.
type AccountFilter struct {
	ID, Student, Class value.ID
	Status, CardCode   string
}

// ReadStore supplies only ledger-backed accounts and postings.
type ReadStore interface {
	FindAccounts(context.Context, AccountFilter) ([]AccountView, error)
	History(context.Context, value.ID, value.Date, value.Date, ledger.Page) (ledger.MovementPage, error)
}

// AccountReads applies the same access filter to detail, lists and history.
type AccountReads struct {
	Store   ReadStore
	Access  access.Service
	Audit   audit.Service
	Roster  roster.Service
	People  people.Service
	Clock   value.Clock
	Details MovementDetails
}

// MovementDetails resolves the receipt and recorder in the owning deposit store.
type MovementDetails func(context.Context, ledger.Movement) (staff value.ID, receipt, channel string, err error)

func (q AccountFilter) allowsClass(filter access.Filter, group value.ID) bool {
	if q.Class != (value.ID{}) && q.Class != group {
		return false
	}
	return filter.All || (group != (value.ID{}) && slices.Contains(filter.ClassGroups, group))
}

// Visible returns accounts ordered by student name and account ID.
func (s AccountReads) Visible(ctx context.Context, q AccountFilter, permission string) ([]AccountView, error) {
	day := value.Today(s.Clock)
	filter, err := s.Access.Filter(ctx, permission, day)
	if err != nil {
		return nil, err
	}
	if !filter.All && (len(filter.ClassGroups) == 0 || q.Class != (value.ID{}) && !slices.Contains(filter.ClassGroups, q.Class)) {
		return nil, nil
	}
	rows, err := s.Store.FindAccounts(ctx, q)
	if err != nil {
		return nil, err
	}
	visible := make([]AccountView, 0, len(rows))
	for _, a := range rows {
		group, err := s.Roster.ClassGroupOf(ctx, a.StudentID, day)
		if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
			group = value.ID{}
		} else if err != nil {
			return nil, err
		}
		if !q.allowsClass(filter, group) {
			continue
		}
		a.Class = group
		visible = append(visible, a)
	}
	if err = s.names(ctx, visible); err != nil {
		return nil, err
	}
	slices.SortFunc(visible, func(a, b AccountView) int {
		if n := strings.Compare(a.Name, b.Name); n != 0 {
			return n
		}
		return bytes.Compare(a.ID[:], b.ID[:])
	})
	return visible, nil
}

func (s AccountReads) names(ctx context.Context, rows []AccountView) error {
	scope, _ := tenancy.From(ctx)
	for chunk := range slices.Chunk(rows, 500) {
		ids := make([]value.ID, len(chunk))
		for i, a := range chunk {
			ids[i] = a.StudentID
		}
		students, err := s.People.StudentsByIDs(ctx, ids)
		if err != nil {
			return err
		}
		names := make(map[value.ID]string, len(chunk))
		for _, student := range students {
			if student.UnitID == scope.Unit {
				names[student.ID] = student.FullName
			}
		}
		for i, a := range chunk {
			if names[a.StudentID] == "" {
				return domain.ErrAccountNotFound
			}
			chunk[i].Name = names[a.StudentID]
		}
	}
	return nil
}

// Detail conceals a student outside the caller's class.
func (s AccountReads) Detail(ctx context.Context, id value.ID, permission string) (AccountView, error) {
	if id == (value.ID{}) {
		return AccountView{}, domain.ErrAccountNotFound
	}
	rows, err := s.Visible(ctx, AccountFilter{ID: id}, permission)
	if err != nil {
		return AccountView{}, err
	}
	if len(rows) != 1 {
		return AccountView{}, domain.ErrAccountNotFound
	}
	return rows[0], nil
}

// AccountPage uses the last visible ID so the cursor contains no student name.
func AccountPage(rows []AccountView, limit int32, cursor string) ([]AccountView, string, error) {
	if limit < 1 || limit > 200 {
		return nil, "", ledger.ErrInvalidCursor
	}
	if cursor != "" {
		i := slices.IndexFunc(rows, func(a AccountView) bool { return base64.RawURLEncoding.EncodeToString(a.ID[:]) == cursor })
		if i < 0 {
			return nil, "", ledger.ErrInvalidCursor
		}
		rows = rows[i+1:]
	}
	if len(rows) <= int(limit) {
		return rows, "", nil
	}
	return rows[:limit], base64.RawURLEncoding.EncodeToString(rows[limit-1].ID[:]), nil
}

// RecordView logs only the accounts returned on this page.
func (s AccountReads) RecordView(ctx context.Context, op string, rows []AccountView) error {
	if len(rows) > 200 || s.Audit == nil {
		return domain.ErrAccountForbidden
	}
	var count int32
	ids := make([]value.ID, len(rows))
	for i, row := range rows {
		count++
		ids[i] = row.ID
	}
	return s.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "finance.savings_account", TargetIDs: ids, TargetCount: count})
}
