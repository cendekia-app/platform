package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/library/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

func (s session) Rules(ctx context.Context, lock bool) (d.Rules, error) {
	query := `SELECT pupil_books,pupil_days,pupil_renewals,staff_books,staff_days,staff_renewals,version FROM library.lending_rules WHERE unit_id=` + db.ReadableUnit
	if lock {
		query += " FOR UPDATE"
	}
	r := d.Rules{}
	err := s.tx.QueryRow(ctx, query).Scan(&r.Pupils.Books, &r.Pupils.Days, &r.Pupils.Renewals, &r.Staff.Books, &r.Staff.Days, &r.Staff.Renewals, &r.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return d.StartingRules(), nil
	}
	return r, db.Doing("read lending rules", err)
}

func (s session) SaveRules(ctx context.Context, r d.Rules) error {
	n, err := s.tx.Run(ctx, "save lending rules", `INSERT INTO library.lending_rules AS r (pupil_books,pupil_days,pupil_renewals,staff_books,staff_days,staff_renewals,version)
 VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (unit_id) DO UPDATE SET (pupil_books,pupil_days,pupil_renewals,staff_books,staff_days,staff_renewals,version)=
 (excluded.pupil_books,excluded.pupil_days,excluded.pupil_renewals,excluded.staff_books,excluded.staff_days,excluded.staff_renewals,excluded.version) WHERE r.version=excluded.version-1`,
		r.Pupils.Books, r.Pupils.Days, r.Pupils.Renewals, r.Staff.Books, r.Staff.Days, r.Staff.Renewals, r.Version)
	return saved(n, err, r.Version)
}

// lent reads loans with their title and code. A loan locks no other table.
func (s session) lent(ctx context.Context, condition string, args ...any) ([]a.Lent, error) {
	return db.List(ctx, s.tx, "read loans", `SELECT l.id,l.copy_id,l.book_id,l.student_id,l.staff_id,l.borrowed_on,l.due_on,l.renewals,l.lent_by,l.ended_at,coalesce(l.outcome,''),l.version,b.title,c.code
 FROM library.loan l JOIN library.copy c ON (c.unit_id,c.id)=(l.unit_id,l.copy_id) JOIN library.book b ON (b.unit_id,b.id)=(l.unit_id,l.book_id)
 WHERE l.unit_id=`+db.ReadableUnit+` AND `+condition, args, func(row pgx.CollectableRow) (a.Lent, error) {
		var l a.Lent
		var student, staff *value.ID
		var ended *time.Time
		err := row.Scan(&l.ID, &l.Copy, &l.Book, &student, &staff, &l.BorrowedOn, &l.DueOn, &l.Renewals, &l.LentBy, &ended, &l.Outcome, &l.Version, &l.Title, &l.Code)
		if student != nil {
			l.Borrower.Student = *student
		}
		if staff != nil {
			l.Borrower.Staff = *staff
		}
		if ended != nil {
			l.EndedAt = *ended
		}
		return l, db.Doing("scan loan", err)
	})
}

func (s session) OpenLoans(ctx context.Context, b d.Borrower, lock bool) ([]a.Lent, error) {
	if lock {
		if _, err := s.tx.Run(ctx, "lock borrower", `SELECT pg_advisory_xact_lock(hashtextextended('library.borrower:'||tenancy.current_unit()::text||':'||$1::uuid::text||$2::uuid::text,0))`, b.Student, b.Staff); err != nil {
			return nil, err
		}
	}
	return s.lent(ctx, `l.ended_at IS NULL AND (l.student_id=$1 OR l.staff_id=$2) ORDER BY l.due_on,l.id LIMIT 200`, optional(b.Student), optional(b.Staff))
}

func (s session) Loans(ctx context.Context, f a.LoanFilter) ([]a.Lent, error) {
	var before *value.Date
	if !f.LateOn.IsZero() {
		before = &f.LateOn
	}
	return s.lent(ctx, `l.ended_at IS NULL AND ($1::date IS NULL OR l.due_on<$1) AND ($2::uuid[] IS NULL OR l.student_id=ANY($2)) AND (NOT $3 OR l.staff_id IS NOT NULL)
 AND ($4::uuid IS NULL OR (l.due_on,l.id)>(SELECT p.due_on,p.id FROM library.loan p WHERE p.unit_id=l.unit_id AND p.id=$4)) ORDER BY l.due_on,l.id LIMIT $5`,
		before, f.Students, f.OnlyStaff, optional(f.After), f.Limit)
}

func (s session) CountLoans(ctx context.Context, on value.Date) (d.Standing, error) {
	var n d.Standing
	err := s.tx.QueryRow(ctx, `SELECT count(*)::int,(count(*) FILTER (WHERE due_on<$1))::int FROM library.loan WHERE unit_id=`+db.ReadableUnit+` AND ended_at IS NULL`, on).Scan(&n.Out, &n.Late)
	return n, db.Doing("count loans", err)
}

// only expects one loan.
func only(rows []a.Lent, err error) (a.Lent, error) {
	if err == nil && len(rows) == 0 {
		err = d.ErrNotFound
	}
	if err != nil {
		return a.Lent{}, err
	}
	return rows[0], nil
}

func (s session) Loan(ctx context.Context, id value.ID) (a.Lent, error) {
	return only(s.lent(ctx, `l.id=$1 FOR UPDATE OF l`, id))
}

func (s session) LoanRecorded(ctx context.Context, by value.ID, request a.Submission) (bool, error) {
	// A retry must see the first loan before checking whether its copy is already out.
	_, err := s.tx.Run(ctx, "lock loan request", `SELECT pg_advisory_xact_lock(hashtextextended(
 'library.loan:'||tenancy.current_unit()::text||':'||$1::uuid::text||':'||$2,0))`, by, request.Key)
	if err != nil {
		return false, err
	}
	var same bool
	err = s.tx.QueryRow(ctx, `SELECT coalesce(request_digest=$3,false) FROM library.loan
 WHERE unit_id=tenancy.current_unit() AND lent_by=$1 AND submission_key=$2`, by, request.Key, request.Digest).Scan(&same)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, db.Doing("read loan request", err)
	}
	if !same {
		return false, d.ErrKeyReused
	}
	return true, nil
}

func (s session) AddLoan(ctx context.Context, l d.Loan, request a.Submission) error {
	_, err := s.tx.Run(ctx, "add loan", `INSERT INTO library.loan(id,copy_id,book_id,student_id,staff_id,borrowed_on,due_on,lent_by,submission_key,request_digest)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		l.ID, l.Copy, l.Book, optional(l.Borrower.Student), optional(l.Borrower.Staff), l.BorrowedOn, l.DueOn, l.LentBy, request.Key, request.Digest)
	return unless(err, "loan_open_copy", d.ErrCopyOut)
}

func (s session) SaveLoan(ctx context.Context, l d.Loan) error {
	var ended *time.Time
	var outcome *string
	if l.Outcome != "" {
		ended, outcome = &l.EndedAt, &l.Outcome
	}
	n, err := s.tx.Run(ctx, "save loan", `UPDATE library.loan SET due_on=$2,renewals=$3,ended_at=$4,outcome=$5,version=$6 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$6-1 AND ended_at IS NULL`,
		l.ID, l.DueOn, l.Renewals, ended, outcome, l.Version)
	return saved(n, err, l.Version)
}
