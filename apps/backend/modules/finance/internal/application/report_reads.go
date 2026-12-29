package application

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

type ReportStore interface {
	StartExport(context.Context, string, []byte) (Export, bool, error)
	FinishExport(context.Context, value.ID, []byte) error
	ReadExport(context.Context, value.ID, bool) (Export, error)
	Weeks(context.Context, value.ID) ([]Week, error)
	ReportClose(context.Context, value.Date, value.ID) (ReportClose, error)
	LatestReconciliation(context.Context) (domain.Reconciliation, error)
	DormantAccounts(context.Context, value.Date, int32) ([]DormantRow, error)
	ReportAccounts(context.Context, ReportPeriod, value.ID, []value.ID) ([]ReportAccount, error)
	// ReportTotals adds up what ReportAccounts lists for the whole unit, and counts its accounts.
	ReportTotals(context.Context, ReportPeriod) (ReportAmounts, int32, error)
}

type Reports struct {
	Org         org.Service
	Origin      string
	Setting     setting.Service
	Store       ReportStore
	Placements  roster.ReportPlacements
	Roster      roster.Service
	People      people.Service
	Access      access.Service
	Roles       AccountRoles
	Audit       audit.Service
	Entitlement entitlement.Service
	Clock       value.Clock
}

type ReportQuery struct {
	Period             ReportPeriod
	Account, Class     value.ID
	Operation, Purpose string
}

type ReportResult struct {
	Accounts []ReportAccount
	Classes  []roster.ReportSpan
	Totals   ReportAmounts
	ByClass  map[value.ID]ReportAmounts
	Counts   map[value.ID]int32
}

func (r Reports) Scope(ctx context.Context, permission string) (access.Filter, error) {
	unit, ok := tenancy.From(ctx)
	if !ok || unit.Unit == (value.ID{}) || r.Store == nil || r.Audit == nil || r.Access == nil || r.Entitlement == nil || r.Clock == nil {
		return access.Filter{}, domain.ErrUnavailable
	}
	if err := r.Entitlement.Check(ctx, "finance", false); err != nil {
		return access.Filter{}, fmt.Errorf("report entitlement: %w", err)
	}
	filter, err := r.Access.Filter(ctx, permission, value.Today(r.Clock))
	if errors.Is(err, access.ErrNotFound) {
		return access.Filter{}, ErrReportMissing
	}
	if err != nil {
		return access.Filter{}, ErrReportDenied
	}
	if filter.IsEmpty() {
		return access.Filter{}, ErrReportMissing
	}
	return filter, nil
}

func (r Reports) Record(ctx context.Context, q ReportQuery, ids []value.ID) error {
	if q.Purpose == "" {
		q.Purpose = "view"
	}
	if err := r.Audit.RecordRead(ctx, audit.Read{Operation: q.Operation, Purpose: q.Purpose, TargetType: "finance.report", TargetIDs: ids, TargetCount: int32(min(len(ids), math.MaxInt32))}); err != nil {
		return fmt.Errorf("report audit: %w: %w", domain.ErrAuditUnavailable, err)
	}
	return nil
}

func (r Reports) Names(ctx context.Context, rows []ReportAccount) error {
	if r.People == nil {
		return domain.ErrUnavailable
	}
	unit, _ := tenancy.From(ctx)
	for batch := range slices.Chunk(rows, 500) {
		ids := make([]value.ID, len(batch))
		for i, a := range batch {
			ids[i] = a.Student
		}
		peopleRows, err := r.People.StudentsByIDs(ctx, ids)
		if err != nil {
			return fmt.Errorf("report names: %w", err)
		}
		names := map[value.ID]string{}
		for _, student := range peopleRows {
			if student.UnitID == unit.Unit {
				names[student.ID] = student.FullName
			}
		}
		for i := range batch {
			batch[i].Name = names[batch[i].Student]
			if batch[i].Name == "" {
				return ErrReportMissing
			}
		}
	}
	return nil
}

func (q ReportQuery) permission() string {
	if q.Purpose == "export" {
		return "finance.report.export"
	}
	return "finance.report.read"
}

func (r Reports) Statement(ctx context.Context, q ReportQuery) (ReportAccount, *value.ID, error) {
	var none ReportAccount
	f, err := r.Scope(ctx, q.permission())
	if err != nil {
		return none, nil, err
	}
	if err = q.Period.Validate(value.Today(r.Clock)); err != nil {
		return none, nil, err
	}
	if scope, _ := tenancy.From(ctx); !scope.Write {
		return none, nil, ErrReportDenied
	}
	if q.Account == (value.ID{}) || r.Roster == nil {
		return none, nil, ErrReportMissing
	}
	rows, err := r.Store.ReportAccounts(ctx, q.Period, q.Account, nil)
	if err != nil {
		return none, nil, fmt.Errorf("statement: %w", err)
	}
	if len(rows) != 1 {
		return none, nil, ErrReportMissing
	}
	class, err := r.Roster.ClassGroupOf(ctx, rows[0].Student, value.Today(r.Clock))
	if err != nil && !errors.Is(err, roster.ErrNotFound) {
		return none, nil, fmt.Errorf("statement placement: %w", err)
	}
	if !f.All && !slices.Contains(f.ClassGroups, class) {
		return none, nil, ErrReportMissing
	}
	if err = r.Record(ctx, q, []value.ID{q.Account}); err != nil {
		return none, nil, err
	}
	if err = r.Names(ctx, rows); err != nil {
		return none, nil, err
	}
	if class == (value.ID{}) {
		return rows[0], nil, nil
	}
	return rows[0], &class, nil
}

func (r Reports) Summary(ctx context.Context, q ReportQuery) (ReportResult, error) {
	var out ReportResult
	f, err := r.Scope(ctx, q.permission())
	if err != nil {
		return out, err
	}
	if err = q.Period.Validate(value.Today(r.Clock)); err != nil {
		return out, err
	}
	if scope, _ := tenancy.From(ctx); !scope.Write && q.Class != (value.ID{}) {
		return out, ErrReportDenied
	}
	if !reportClassAllowed(f, q.Class) {
		return out, ErrReportMissing
	}
	if r.Placements == nil {
		return out, domain.ErrUnavailable
	}
	spans, err := r.Placements.ReportSpans(ctx, q.Period.From, q.Period.To)
	if err != nil {
		return out, fmt.Errorf("report spans: %w", err)
	}
	students, err := reportStudents(spans, q.Class)
	if err != nil {
		return out, err
	}
	rows, err := r.Store.ReportAccounts(ctx, q.Period, value.ID{}, students)
	if err != nil {
		return out, fmt.Errorf("report accounts: %w", err)
	}
	if err = out.group(rows, spans, q.Class); err != nil {
		return ReportResult{}, err
	}
	ids := make([]value.ID, len(rows))
	for i, a := range rows {
		ids[i] = a.ID
	}
	if err = r.Record(ctx, q, ids); err != nil {
		return ReportResult{}, err
	}
	if q.Class != (value.ID{}) {
		if err = r.Names(ctx, out.Accounts); err != nil {
			return ReportResult{}, err
		}
	}
	return out, nil
}

func reportStudents(spans []roster.ReportSpan, class value.ID) ([]value.ID, error) {
	var students []value.ID
	if class != (value.ID{}) {
		for _, s := range spans {
			if s.Class == class {
				students = append(students, s.Student)
			}
		}
		if len(students) == 0 {
			return nil, ErrReportMissing
		}
	}
	return students, nil
}
func (out *ReportResult) group(rows []ReportAccount, spans []roster.ReportSpan, class value.ID) error {
	byStudent := map[value.ID][]roster.ReportSpan{}
	out.ByClass = map[value.ID]ReportAmounts{}
	out.Counts = map[value.ID]int32{}
	for _, s := range spans {
		byStudent[s.Student] = append(byStudent[s.Student], s)
		if _, ok := out.ByClass[s.Class]; !ok {
			out.Classes = append(out.Classes, s)
			out.ByClass[s.Class] = ReportAmounts{}
		}
	}
	for _, a := range rows {
		parts, err := a.Split(byStudent[a.Student])
		if err != nil {
			return err
		}
		if class != (value.ID{}) {
			a.Totals = parts[class]
			a.Postings = nil
		} else {
			for id, amounts := range parts {
				total := out.ByClass[id]
				if err := total.Add(amounts); err != nil {
					return err
				}
				out.ByClass[id] = total
				out.Counts[id]++
			}
		}
		if err := out.Totals.Add(a.Totals); err != nil {
			return err
		}
		out.Accounts = append(out.Accounts, a)
	}
	if out.Counts[value.ID{}] > 0 {
		out.Classes = append(out.Classes, roster.ReportSpan{Name: "Tanpa kelas"})
	}
	return nil
}

type DormantRow struct {
	ReportAccount
	Class *value.ID
	Days  int32
}

func (r Reports) Dormant(ctx context.Context, days int32, q ReportQuery) ([]DormantRow, error) {
	f, err := r.Scope(ctx, "finance.report.read")
	if err != nil {
		return nil, err
	}
	scope, _ := tenancy.From(ctx)
	if !scope.Write {
		return nil, ErrReportMissing
	}
	if r.Placements == nil {
		return nil, ErrReportDenied
	}
	if !f.All && q.Class != (value.ID{}) && !slices.Contains(f.ClassGroups, q.Class) {
		return nil, ErrReportMissing
	}
	today := value.Today(r.Clock)
	days, err = r.dormantDays(ctx, days, today)
	if err != nil {
		return nil, err
	}
	spans, err := r.Placements.ReportSpans(ctx, today, today)
	if err != nil {
		return nil, fmt.Errorf("dormant placements: %w", err)
	}
	classes := map[value.ID]value.ID{}
	for _, s := range spans {
		classes[s.Student] = s.Class
	}
	rows, err := r.Store.DormantAccounts(ctx, today, days)
	if err != nil {
		return nil, fmt.Errorf("dormant accounts: %w", err)
	}
	return r.filterDormant(ctx, q, f, classes, rows)
}
func (r Reports) dormantDays(ctx context.Context, days int32, today value.Date) (int32, error) {
	if days == 0 {
		if r.Setting == nil {
			return 0, domain.ErrUnavailable
		}
		err := r.Setting.Policy(ctx, "finance.dormant_after_days", today, &days)
		if err != nil {
			return 0, fmt.Errorf("dormant policy: %w", err)
		}
	}
	if days < 30 || days > 730 {
		return 0, ErrReportPeriod
	}
	return days, nil
}
func (r Reports) filterDormant(ctx context.Context, q ReportQuery, f access.Filter, classes map[value.ID]value.ID, rows []DormantRow) ([]DormantRow, error) {
	var ids []value.ID
	var accounts []ReportAccount
	out := make([]DormantRow, 0, len(rows))
	for _, a := range rows {
		class, ok := classes[a.Student]
		if (q.Class != (value.ID{}) && class != q.Class) || (!f.All && (!ok || !slices.Contains(f.ClassGroups, class))) {
			continue
		}
		if ok {
			a.Class = &class
		}
		ids = append(ids, a.ID)
		accounts = append(accounts, a.ReportAccount)
		out = append(out, a)
	}
	if err := r.Record(ctx, q, ids); err != nil {
		return nil, err
	}
	if err := r.Names(ctx, accounts); err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Name = accounts[i].Name
	}
	return out, nil
}
func reportClassAllowed(f access.Filter, class value.ID) bool {
	return f.All || slices.Contains(f.ClassGroups, class)
}
