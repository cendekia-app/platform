package application

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

const receiptPermission = "finance.receipt.read"

// ReceiptFilter limits receipts by what the caller may see (All, or the class groups) and by what they asked for.
type ReceiptFilter struct {
	All     bool
	Classes []value.ID

	ID, Deposit, Account, Teller *value.ID
	From, To                     value.Date
	After                        value.ID
	AfterOn                      value.Date
	AfterPosition                byte
	Counter                      value.ID
	Limit                        int32
}

// ReceiptStore reads the receipt snapshots stored with the deposit lines.
type ReceiptStore interface {
	// Receipts returns receipts in the filter, ordered by ID, or by line position within one deposit.
	Receipts(ctx context.Context, f ReceiptFilter) ([]domain.ReceiptSlip, error)
	// MarkPrinted records the first print of every receipt by subject and returns the ones printed before.
	MarkPrinted(ctx context.Context, ids []value.ID, subject string) (before map[value.ID]bool, err error)
}

// Slip is one receipt to print; Copy marks a reprint ("SALINAN").
type Slip struct {
	domain.ReceiptSlip
	Copy bool
}

// Receipts serves receipt reads and prints. Visibility is the receipt's class against the caller's class relation
// (FR-005): a receipt outside it answers like one that does not exist. Every read is logged before it is returned and
// fails closed when the audit log or a directory is missing.
type Receipts struct {
	Classes interface {
		ClassName(context.Context, value.ID) (string, error)
	}
	Store  ReceiptStore
	Access access.Service
	Roles  AccountRoles
	Audit  audit.Service
	People people.Service
	Clock  value.Clock
}

func (r Receipts) ready() bool {
	return r.Store != nil && r.Access != nil && r.Audit != nil && r.People != nil
}

func (r Receipts) scope(ctx context.Context, f ReceiptFilter) (ReceiptFilter, bool, error) {
	if !r.ready() {
		return f, false, domain.ErrUnavailable
	}
	seen, err := r.Access.Filter(ctx, receiptPermission, value.Today(r.Clock))
	if err != nil {
		return f, false, fmt.Errorf("receipt access: %w", err)
	}
	f.All, f.Classes = seen.All, seen.ClassGroups
	if f.Counter, err = CounterStaff(ctx, r.Access, r.Roles); err != nil {
		return f, false, fmt.Errorf("receipt counter: %w", err)
	}
	return f, !seen.IsEmpty(), nil
}

// dayBytes is the length of a YYYY-MM-DD day inside a cursor.
const dayBytes = 10

// setCursor reads where the last page ended. Inside one deposit a cursor is the line position (1 to 60) and the
// receipt ID; otherwise it is the issue day and the receipt ID.
func (f *ReceiptFilter) setCursor(cursor string) error {
	if cursor == "" {
		return nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return ledger.ErrInvalidCursor
	}
	if f.Deposit != nil {
		if len(raw) != 1+len(f.After) || raw[0] < 1 || raw[0] > 60 {
			return ledger.ErrInvalidCursor
		}
		f.AfterPosition, raw = raw[0], raw[1:]
	}
	if f.Deposit == nil {
		if len(raw) != dayBytes+len(f.After) {
			return ledger.ErrInvalidCursor
		}
		on, err := value.ParseDate(string(raw[:dayBytes]))
		if err != nil {
			return ledger.ErrInvalidCursor
		}
		f.AfterOn, raw = on, raw[dayBytes:]
	}
	copy(f.After[:], raw)
	if f.After == (value.ID{}) {
		return ledger.ErrInvalidCursor
	}
	return nil
}

// List pages the receipts the caller may see, by line position within a deposit and newest first otherwise.
func (r Receipts) List(ctx context.Context, f ReceiptFilter, limit int32, cursor string) ([]domain.ReceiptSlip, string, error) {
	if limit < 1 || limit > 200 {
		return nil, "", ledger.ErrInvalidCursor
	}
	if err := f.setCursor(cursor); err != nil {
		return nil, "", err
	}
	f, visible, err := r.scope(ctx, f)
	if err != nil || !visible {
		return nil, "", err
	}
	f.Limit = limit + 1
	rows, err := r.Store.Receipts(ctx, f)
	if err != nil {
		return nil, "", fmt.Errorf("list receipts: %w", err)
	}
	next := ""
	if len(rows) > int(limit) {
		rows = rows[:limit]
		last := rows[limit-1]
		raw := last.ID[:]
		if f.Deposit != nil {
			raw = append([]byte{last.Position}, raw...)
		} else {
			raw = append([]byte(last.On.String()), raw...)
		}
		next = base64.RawURLEncoding.EncodeToString(raw)
	}
	if err := r.read(ctx, "listReceipts", "view", rows); err != nil {
		return nil, "", err
	}
	return rows, next, nil
}

// Get returns one receipt, or domain.ErrReceiptNotFound outside the caller's relation.
func (r Receipts) Get(ctx context.Context, id value.ID) (domain.ReceiptSlip, error) {
	if id == (value.ID{}) {
		return domain.ReceiptSlip{}, domain.ErrReceiptNotFound
	}
	f, visible, err := r.scope(ctx, ReceiptFilter{ID: &id})
	if err != nil {
		return domain.ReceiptSlip{}, err
	}
	if !visible {
		return domain.ReceiptSlip{}, domain.ErrReceiptNotFound
	}
	rows, err := r.Store.Receipts(ctx, f)
	if err != nil {
		return domain.ReceiptSlip{}, fmt.Errorf("get receipt: %w", err)
	}
	if len(rows) != 1 {
		return domain.ReceiptSlip{}, domain.ErrReceiptNotFound
	}
	if err := r.read(ctx, "getReceipt", "view", rows); err != nil {
		return domain.ReceiptSlip{}, err
	}
	return rows[0], nil
}

// Slips returns the slips of one deposit for printing: the first print of a receipt is the original and every later
// one a copy. The print is logged as a read first, so a failed log prints nothing and marks nothing.
func (r Receipts) Slips(ctx context.Context, deposit value.ID) ([]Slip, error) {
	if deposit == (value.ID{}) {
		return nil, domain.ErrReceiptNotFound
	}
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return nil, domain.ErrUnavailable
	}
	f, visible, err := r.scope(ctx, ReceiptFilter{Deposit: &deposit})
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, domain.ErrReceiptNotFound
	}
	rows, err := r.Store.Receipts(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("deposit receipts: %w", err)
	}
	if len(rows) == 0 {
		return nil, domain.ErrReceiptNotFound
	}
	if err := r.read(ctx, "getDepositReceipts", "print", rows); err != nil {
		return nil, err
	}
	ids := make([]value.ID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	before, err := r.Store.MarkPrinted(ctx, ids, subject)
	if err != nil {
		return nil, fmt.Errorf("mark receipts printed: %w", err)
	}
	slips := make([]Slip, len(rows))
	for i, row := range rows {
		slips[i] = Slip{ReceiptSlip: row, Copy: before[row.ID]}
	}
	return slips, nil
}

// read logs the receipts about to be returned, then fills in the student and staff names.
func (r Receipts) read(ctx context.Context, op, purpose string, rows []domain.ReceiptSlip) error {
	ids := make([]value.ID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	if err := r.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: purpose, TargetType: "finance.receipt", TargetIDs: ids, TargetCount: int32(min(len(ids), math.MaxInt32))}); err != nil {
		return fmt.Errorf("record receipt read: %w: %w", domain.ErrAuditUnavailable, err)
	}
	return r.names(ctx, rows)
}

func (r Receipts) names(ctx context.Context, rows []domain.ReceiptSlip) error {
	scope, _ := tenancy.From(ctx)
	students := map[value.ID]string{}
	var ids []value.ID
	for _, row := range rows {
		if row.StudentName != "" {
			continue
		}
		if _, ok := students[row.Student]; !ok {
			students[row.Student] = ""
			ids = append(ids, row.Student)
		}
	}
	for chunk := range slices.Chunk(ids, 500) {
		found, err := r.People.StudentsByIDs(ctx, chunk)
		if err != nil {
			return fmt.Errorf("receipt student names: %w", err)
		}
		for _, s := range found {
			if s.UnitID == scope.Unit {
				students[s.ID] = s.FullName
			}
		}
	}
	return r.fillNames(ctx, rows, students)
}

func (r Receipts) fillNames(ctx context.Context, rows []domain.ReceiptSlip, students map[value.ID]string) error {
	staff := map[value.ID]string{}
	classes := map[value.ID]string{}
	for i, row := range rows {
		if row.StudentName == "" {
			rows[i].StudentName = students[row.Student]
		}
		if row.ClassName == "" && row.Class != (value.ID{}) && r.Classes != nil {
			if _, ok := classes[row.Class]; !ok {
				name, err := r.Classes.ClassName(ctx, row.Class)
				if err != nil {
					return fmt.Errorf("receipt class: %w", err)
				}
				classes[row.Class] = name
			}
			rows[i].ClassName = classes[row.Class]
		}
		if row.StaffName != "" {
			continue
		}
		name, ok := staff[row.Staff]
		if !ok {
			info, err := r.People.Staff(ctx, row.Staff, row.On)
			if err != nil && !errors.Is(err, people.ErrNotFound) {
				return fmt.Errorf("receipt staff name: %w", err)
			}
			name = info.FullName
			staff[row.Staff] = name
		}
		rows[i].StaffName = name
	}
	return nil
}
