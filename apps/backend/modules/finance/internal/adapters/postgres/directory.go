package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// StaffRoles is the part of access.Service the deposit directory needs.
type StaffRoles interface {
	CurrentStaff(ctx context.Context) (value.ID, error)
	MembersWithRole(ctx context.Context, role string) ([]value.ID, error)
	Filter(ctx context.Context, permission string, on value.Date) (access.Filter, error)
}

// Placements is the part of roster.Service the deposit directory needs.
type Placements interface {
	ClassGroupOf(ctx context.Context, s people.StudentID, on value.Date) (roster.ClassGroupID, error)
	StudentsIn(ctx context.Context, c roster.ClassGroupID, on value.Date) ([]people.StudentID, error)
}

// StudentNames is the part of people.Service the deposit directory needs.
type StudentNames interface {
	StudentsByIDs(ctx context.Context, ids []people.StudentID) ([]people.StudentInfo, error)
}

// ClassDirectory answers who may deposit and for which accounts, from the access,
// roster and people contracts. It reads only finance's own tables in the
// caller's transaction.
type ClassDirectory struct {
	Access StaffRoles
	Roster Placements
	People StudentNames
}

const depositPermission = "finance.deposit.create"

// Authorize resolves the recorder, their role and the classes they may take a
// deposit for on day. A homeroom teacher asking for a class outside their own
// gets access.ErrNotFound (BR-005); a teller desk reads the account's single
// current placement.
func (d ClassDirectory) Authorize(ctx context.Context, tx pgx.Tx, day value.Date, q domain.Selection, _ bool) (application.Access, error) {
	staff, err := d.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || errors.Is(err, access.ErrNotFound) {
		return application.Access{}, domain.ErrForbidden
	}
	if err != nil {
		return application.Access{}, fmt.Errorf("find recorder: %w", err)
	}
	granted, err := d.grant(ctx, staff, day, q.Class)
	if err != nil {
		return application.Access{}, err
	}
	if q.Account == (value.ID{}) {
		return granted, nil
	}
	// The teller path names an account, so it must not tell a homeroom teacher whether the account exists.
	if granted.Role != "teller" && granted.Role != "treasurer" {
		return application.Access{}, domain.ErrForbidden
	}
	student, err := accountStudent(ctx, tx, q.Account)
	if err != nil {
		return application.Access{}, err
	}
	class, err := d.Roster.ClassGroupOf(ctx, student, day)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return application.Access{}, domain.ErrNotRegistered
	}
	if err != nil {
		return application.Access{}, fmt.Errorf("find placement: %w", err)
	}
	granted.Classes = []value.ID{class}
	return granted, nil
}

// grant maps the caller's deposit relation to a role and the classes it covers.
func (d ClassDirectory) grant(ctx context.Context, staff value.ID, day value.Date, class value.ID) (application.Access, error) {
	filter, err := d.Access.Filter(ctx, depositPermission, day)
	if errors.Is(err, access.ErrForbidden) {
		return application.Access{}, domain.ErrForbidden
	}
	if err != nil {
		return application.Access{}, fmt.Errorf("filter deposit relation: %w", err)
	}
	granted := application.Access{Staff: staff}
	switch {
	case filter.All:
		granted.Role = "teller"
		treasurers, err := d.Access.MembersWithRole(ctx, "treasurer")
		if err != nil {
			return application.Access{}, fmt.Errorf("find treasurers: %w", err)
		}
		if slices.Contains(treasurers, staff) {
			granted.Role = "treasurer"
		}
	case len(filter.ClassGroups) > 0:
		granted.Role = "homeroom_teacher"
		granted.Classes = filter.ClassGroups
		if class != (value.ID{}) && !slices.Contains(filter.ClassGroups, class) {
			return application.Access{}, access.ErrNotFound
		}
	default:
		return application.Access{}, domain.ErrForbidden
	}
	return granted, nil
}

func accountStudent(ctx context.Context, tx pgx.Tx, account value.ID) (value.ID, error) {
	var student value.ID
	err := tx.QueryRow(ctx, "SELECT student_id FROM savings_account WHERE id=$1", account).Scan(&student)
	if errors.Is(err, pgx.ErrNoRows) {
		return value.ID{}, domain.ErrNotRegistered
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("find account student: %w", err)
	}
	return student, nil
}

// Members lists the accounts of the selected class or desk account that
// are placed there on day, ordered by student name then account ID. A write
// takes FOR SHARE on every account row in ascending ID so a concurrent close
// waits for the deposit (FR-003); a read pages by offset.
func (d ClassDirectory) Members(ctx context.Context, tx pgx.Tx, day value.Date, q domain.Selection, write bool) ([]domain.Candidate, string, error) {
	students, class, err := d.placed(ctx, tx, day, q)
	if err != nil || len(students) == 0 {
		return nil, "", err
	}
	// A write also sees closed accounts so ValidateLines can refuse them; a read lists only open ones.
	lock := ""
	if write {
		lock = " FOR SHARE OF a"
	}
	rows, err := tx.Query(ctx, `SELECT a.id,a.student_id,a.status,l.balance,
 (SELECT coalesce(sum(dl.amount),0)::bigint FROM deposit_line dl WHERE dl.account_id=a.id AND dl.status='pending')
 FROM savings_account a JOIN ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 WHERE a.student_id = ANY($1) AND ($2::uuid IS NULL OR a.id=$2) AND (a.status IN ('active','frozen') OR ($3 AND a.status='closed'))
 ORDER BY a.id`+lock, students, optionalID(q.Account), write)
	if err != nil {
		return nil, "", fmt.Errorf("list class accounts: %w", err)
	}
	members, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (domain.Candidate, error) {
		m := domain.Candidate{Class: class}
		if err := r.Scan(&m.Account, &m.Student, &m.Status, &m.Balance, &m.Pending); err != nil {
			return m, fmt.Errorf("scan class member: %w", err)
		}
		if _, err := ledger.ExactSum(0, m.Balance); err != nil {
			return m, err
		}
		_, err := ledger.ExactSum(0, m.Pending)
		return m, err
	})
	if err != nil {
		return nil, "", fmt.Errorf("scan class accounts: %w", err)
	}
	if err := d.name(ctx, members); err != nil {
		return nil, "", err
	}
	if write {
		return members, "", nil
	}
	return page(members, q)
}

// placed returns the students whose placement matches the selection and the
// class they share.
func (d ClassDirectory) placed(ctx context.Context, tx pgx.Tx, day value.Date, q domain.Selection) ([]value.ID, value.ID, error) {
	if q.Account != (value.ID{}) {
		student, err := accountStudent(ctx, tx, q.Account)
		if err != nil {
			return nil, value.ID{}, err
		}
		class, err := d.Roster.ClassGroupOf(ctx, student, day)
		if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
			return nil, value.ID{}, nil
		}
		if err != nil {
			return nil, value.ID{}, fmt.Errorf("find placement: %w", err)
		}
		return []value.ID{student}, class, nil
	}
	students, err := d.Roster.StudentsIn(ctx, q.Class, day)
	if errors.Is(err, roster.ErrNotFound) || errors.Is(err, roster.ErrNoCurrentSemester) {
		return nil, value.ID{}, nil
	}
	if err != nil {
		return nil, value.ID{}, fmt.Errorf("list class students: %w", err)
	}
	return students, q.Class, nil
}

// name fills in student names and drops accounts of students outside the unit.
func (d ClassDirectory) name(ctx context.Context, members []domain.Candidate) error {
	scope, _ := tenancy.From(ctx)
	names := make(map[value.ID]string, len(members))
	for chunk := range slices.Chunk(members, 500) {
		ids := make([]value.ID, len(chunk))
		for i, m := range chunk {
			ids[i] = m.Student
		}
		students, err := d.People.StudentsByIDs(ctx, ids)
		if err != nil {
			return fmt.Errorf("find student names: %w", err)
		}
		for _, s := range students {
			if s.UnitID == scope.Unit {
				names[s.ID] = s.FullName
			}
		}
	}
	for i := range members {
		members[i].Name = names[members[i].Student]
	}
	return nil
}

func page(members []domain.Candidate, q domain.Selection) ([]domain.Candidate, string, error) {
	members = slices.DeleteFunc(members, func(m domain.Candidate) bool { return m.Name == "" })
	slices.SortFunc(members, func(a, b domain.Candidate) int {
		if n := strings.Compare(a.Name, b.Name); n != 0 {
			return n
		}
		return strings.Compare(a.Account.String(), b.Account.String())
	})
	start := 0
	if q.Cursor != "" {
		n, err := strconv.Atoi(q.Cursor)
		if err != nil || n < 0 || n > len(members) {
			return nil, "", domain.ErrCursor
		}
		start = n
	}
	end := len(members)
	next := ""
	if q.Limit > 0 && start+int(q.Limit) < end {
		end = start + int(q.Limit)
		next = strconv.Itoa(end)
	}
	return members[start:end], next, nil
}

// LockCard reads the card under a share lock until the deposit commits, so a
// block cannot slip between the card check and the posting.
func (r *SavingsRepository) LockCard(ctx context.Context, tx pgx.Tx, id value.ID) (domain.Card, error) {
	var c domain.Card
	err := tx.QueryRow(ctx, "SELECT id,account_id,status,version FROM savings_card WHERE id=$1 FOR SHARE", id).Scan(&c.ID, &c.Account, &c.Status, &c.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Card{}, domain.ErrCardBlocked
	}
	if err != nil {
		return domain.Card{}, fmt.Errorf("lock card: %w", err)
	}
	return c, nil
}
