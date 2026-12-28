package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

const runColumns = `r.id,r.month,r.state,r.created_by,r.submitted_by,r.decided_by,r.note,r.paid_on,r.version`

// scanRun reads a run and what follows its columns.
func scanRun(row pgx.CollectableRow, more ...any) (d.Run, error) {
	var r d.Run
	var submitted, decided *value.ID
	var paid *value.Date
	err := row.Scan(append([]any{&r.ID, &r.Month, &r.State, &r.CreatedBy, &submitted, &decided, &r.Note, &paid, &r.Version}, more...)...)
	if submitted != nil {
		r.SubmittedBy = *submitted
	}
	if decided != nil {
		r.DecidedBy = *decided
	}
	if paid != nil {
		r.PaidOn = *paid
	}
	return r, db.Doing("scan run", err)
}

func (s session) runs(ctx context.Context, rest string, args ...any) ([]d.Run, error) {
	return db.List(ctx, s.tx, "read runs", `SELECT `+runColumns+` FROM payroll.run r WHERE r.unit_id=`+db.ReadableUnit+` AND `+rest, args,
		func(row pgx.CollectableRow) (d.Run, error) { return scanRun(row) })
}

func (s session) Runs(ctx context.Context) ([]d.Run, error) {
	return s.runs(ctx, `true ORDER BY r.month DESC,r.id DESC LIMIT 600`)
}

func (s session) Totals(ctx context.Context) ([]a.RunSummary, error) {
	return db.List(ctx, s.tx, "add up runs", `SELECT `+runColumns+`,count(l.staff_id)::int,coalesce(sum(l.net),0)::bigint,coalesce(sum(l.tax),0)::bigint,
 coalesce(sum(l.employer_health+l.employer_accident+l.employer_death+l.employer_old_age+l.employer_pension+l.worker_health+l.worker_old_age+l.worker_pension),0)::bigint
 FROM payroll.run r LEFT JOIN payroll.slip l ON l.unit_id=r.unit_id AND l.run_id=r.id
 WHERE r.unit_id=`+db.ReadableUnit+` GROUP BY r.id ORDER BY r.month DESC,r.id DESC LIMIT 600`, nil, func(row pgx.CollectableRow) (a.RunSummary, error) {
		var t a.RunSummary
		var err error
		t.Run, err = scanRun(row, &t.People, &t.Net, &t.Tax, &t.Contributions)
		return t, err
	})
}

func (s session) Run(ctx context.Context, id value.ID) (d.Run, error) {
	return only(s.runs(ctx, `r.id=$1 FOR UPDATE`, id))
}

func (s session) RunOf(ctx context.Context, by value.ID, key string) (d.Run, error) {
	return only(s.runs(ctx, `r.created_by=$1 AND r.submission_key=$2`, by, key))
}

func (s session) AddRun(ctx context.Context, r d.Run, key string) error {
	_, err := s.tx.Run(ctx, "add run", `INSERT INTO payroll.run(id,month,created_by,submission_key) VALUES($1,$2,$3,$4)`, r.ID, r.Month, r.CreatedBy, key)
	return err
}

func (s session) SaveRun(ctx context.Context, r d.Run) error {
	n, err := s.tx.Run(ctx, "save run", `UPDATE payroll.run SET (state,submitted_by,decided_by,note,paid_on,version)=($2,$3,$4,$5,$6,$7) WHERE unit_id=`+db.ReadableUnit+` AND id=$1 AND version=$7-1`,
		r.ID, r.State, optional(r.SubmittedBy), optional(r.DecidedBy), r.Note, optionalDay(r.PaidOn), r.Version)
	return saved(n, err, r.Version)
}

const slipColumns = `l.staff_id,l.tax_status,l.permanent,l.health,l.accident,l.old_age,l.pension,l.final,l.lines,l.earnings,l.wage,
 l.employer_health,l.employer_accident,l.employer_death,l.employer_old_age,l.employer_pension,l.worker_health,l.worker_old_age,l.worker_pension,
 l.deductions,l.zakat,l.tax_gross,l.tax_rate,l.tax,l.net,l.year`

// scanSlip reads a slip and what follows its columns.
func scanSlip(row pgx.CollectableRow, more ...any) (d.Slip, error) {
	var l d.Slip
	err := row.Scan(append([]any{&l.Staff, &l.TaxStatus, &l.Permanent, &l.Health, &l.Accident, &l.OldAge, &l.Pension, &l.Final, &l.Lines, &l.Earnings, &l.Wage,
		&l.Employer.Health, &l.Employer.Accident, &l.Employer.Death, &l.Employer.OldAge, &l.Employer.Pension, &l.Worker.Health, &l.Worker.OldAge, &l.Worker.Pension,
		&l.Deductions, &l.Zakat, &l.TaxGross, &l.TaxRate, &l.Tax, &l.Net, &l.Year}, more...)...)
	return l, db.Doing("scan slip", err)
}

func (s session) Slips(ctx context.Context, runs ...value.ID) (map[value.ID][]d.Slip, error) {
	out := map[value.ID][]d.Slip{}
	_, err := db.List(ctx, s.tx, "read slips", `SELECT `+slipColumns+`,l.run_id FROM payroll.slip l WHERE l.unit_id=`+db.ReadableUnit+` AND l.run_id=ANY($1) ORDER BY l.run_id,l.staff_id`, []any{runs}, func(row pgx.CollectableRow) (struct{}, error) {
		var run value.ID
		l, err := scanSlip(row, &run)
		out[run] = append(out[run], l)
		return struct{}{}, err
	})
	return out, err
}

func (s session) PaidSlips(ctx context.Context, staff value.ID) ([]a.Payslip, error) {
	return db.List(ctx, s.tx, "read payslips", `SELECT `+slipColumns+`,r.id,r.month,r.paid_on FROM payroll.slip l JOIN payroll.run r ON r.unit_id=l.unit_id AND r.id=l.run_id
 WHERE l.unit_id=`+db.ReadableUnit+` AND l.staff_id=$1 AND r.state='paid' ORDER BY r.month DESC LIMIT 120`, []any{staff}, func(row pgx.CollectableRow) (a.Payslip, error) {
		var p a.Payslip
		var err error
		p.Slip, err = scanSlip(row, &p.Run, &p.Month, &p.PaidOn)
		return p, err
	})
}

func (s session) SoFar(ctx context.Context, month value.Date) (map[value.ID]d.SoFar, error) {
	out := map[value.ID]d.SoFar{}
	_, err := db.List(ctx, s.tx, "add up the year", `SELECT l.staff_id,count(*)::int,sum(l.tax_gross)::bigint,sum(l.worker_old_age+l.worker_pension)::bigint,sum(l.zakat)::bigint,sum(l.tax)::bigint
 FROM payroll.slip l JOIN payroll.run r ON r.unit_id=l.unit_id AND r.id=l.run_id
 WHERE l.unit_id=`+db.ReadableUnit+` AND l.permanent AND r.state IN ('approved','paid') AND r.month>=date_trunc('year',$1::date) AND r.month<$1 GROUP BY l.staff_id`, []any{month}, func(row pgx.CollectableRow) (struct{}, error) {
		var staff value.ID
		var t d.SoFar
		err := row.Scan(&staff, &t.Months, &t.Gross, &t.Pension, &t.Zakat, &t.Tax)
		out[staff] = t
		return struct{}{}, db.Doing("scan year", err)
	})
	return out, err
}

func (s session) PutSlips(ctx context.Context, run value.ID, slips []d.Slip, all bool) error {
	staff := make([]value.ID, len(slips))
	for i, l := range slips {
		staff[i] = l.Staff
	}
	if _, err := s.tx.Run(ctx, "clear slips", `DELETE FROM payroll.slip WHERE unit_id=`+db.ReadableUnit+` AND run_id=$1 AND ($2 OR staff_id=ANY($3))`, run, all, staff); err != nil {
		return err
	}
	batch := &pgx.Batch{}
	for _, l := range slips {
		lines, err := json.Marshal(l.Lines)
		if err != nil {
			return db.Doing("write lines", err)
		}
		batch.Queue(`INSERT INTO payroll.slip(run_id,staff_id,tax_status,permanent,health,accident,old_age,pension,final,lines,earnings,wage,
 employer_health,employer_accident,employer_death,employer_old_age,employer_pension,worker_health,worker_old_age,worker_pension,deductions,zakat,tax_gross,tax_rate,tax,net,year)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27)`,
			run, l.Staff, l.TaxStatus, l.Permanent, l.Health, l.Accident, l.OldAge, l.Pension, l.Final, lines, l.Earnings, l.Wage,
			l.Employer.Health, l.Employer.Accident, l.Employer.Death, l.Employer.OldAge, l.Employer.Pension, l.Worker.Health, l.Worker.OldAge, l.Worker.Pension,
			l.Deductions, l.Zakat, l.TaxGross, l.TaxRate, l.Tax, l.Net, l.Year)
	}
	return db.Doing("write slips", s.tx.SendBatch(ctx, batch).Close())
}
