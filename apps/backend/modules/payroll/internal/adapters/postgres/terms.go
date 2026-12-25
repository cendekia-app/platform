package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
)

const componentColumns = `id,name,kind,archived,version`

func scanComponent(row pgx.CollectableRow) (d.Component, error) {
	var c d.Component
	return c, db.Doing("scan component", row.Scan(&c.ID, &c.Name, &c.Kind, &c.Archived, &c.Version))
}

func (s session) Components(ctx context.Context) ([]d.Component, error) {
	return db.List(ctx, s.tx, "read components", `SELECT `+componentColumns+` FROM payroll.component WHERE unit_id=`+db.ReadableUnit+`
 ORDER BY archived,array_position(ARRAY['fixed','variable','lesson','deduction','zakat'],kind),id`, nil, scanComponent)
}

// taken turns the unique index on names into what the treasurer reads.
func taken(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.ConstraintName == "component_name" {
		return d.ErrNameTaken
	}
	return err
}

func (s session) AddComponent(ctx context.Context, c d.Component, by value.ID, key string) (d.Component, bool, error) {
	n, err := s.tx.Run(ctx, "add component", `INSERT INTO payroll.component(id,name,kind,recorded_by,submission_key) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`, c.ID, c.Name, c.Kind, by, key)
	if err != nil || n == 1 {
		return c, n == 1, taken(err)
	}
	c, err = only(db.List(ctx, s.tx, "read component", `SELECT `+componentColumns+` FROM payroll.component WHERE unit_id=`+db.ReadableUnit+` AND recorded_by=$1 AND submission_key=$2`, []any{by, key}, scanComponent))
	return c, false, err
}

func (s session) SaveComponent(ctx context.Context, c d.Component) error {
	n, err := s.tx.Run(ctx, "save component", `UPDATE payroll.component SET (name,archived,version)=($2,$3,$4) WHERE unit_id=`+db.ReadableUnit+` AND id=$1 AND version=$4-1`, c.ID, c.Name, c.Archived, c.Version)
	return saved(n, taken(err), c.Version)
}

func (s session) Setups(ctx context.Context, staff value.ID) ([]d.Setup, error) {
	return db.List(ctx, s.tx, "read pay setups", `SELECT staff_id,tax_status,permanent,health,accident,old_age,pension,opening_year,opening_months,opening_gross,opening_pension,opening_zakat,opening_tax,version,
 ARRAY(SELECT component_id FROM payroll.setup_amount m WHERE m.unit_id=p.unit_id AND m.staff_id=p.staff_id ORDER BY component_id),
 ARRAY(SELECT amount FROM payroll.setup_amount m WHERE m.unit_id=p.unit_id AND m.staff_id=p.staff_id ORDER BY component_id)
 FROM payroll.setup p WHERE unit_id=`+db.ReadableUnit+` AND ($1::uuid IS NULL OR staff_id=$1) ORDER BY staff_id`, []any{optional(staff)}, func(row pgx.CollectableRow) (d.Setup, error) {
		var p d.Setup
		var components []value.ID
		var amounts []value.Rupiah
		err := row.Scan(&p.Staff, &p.TaxStatus, &p.Permanent, &p.Health, &p.Accident, &p.OldAge, &p.Pension, &p.OpeningYear,
			&p.Opening.Months, &p.Opening.Gross, &p.Opening.Pension, &p.Opening.Zakat, &p.Opening.Tax, &p.Version, &components, &amounts)
		p.Amounts = make(map[value.ID]value.Rupiah, len(components))
		for i, id := range components {
			p.Amounts[id] = amounts[i]
		}
		return p, db.Doing("scan pay setup", err)
	})
}

func (s session) SaveSetup(ctx context.Context, p d.Setup, by value.ID) error {
	n, err := s.tx.Run(ctx, "save pay setup", `INSERT INTO payroll.setup AS p (staff_id,tax_status,permanent,health,accident,old_age,pension,opening_year,opening_months,opening_gross,opening_pension,opening_zakat,opening_tax,recorded_by,version)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
 ON CONFLICT (unit_id,staff_id) DO UPDATE SET (tax_status,permanent,health,accident,old_age,pension,opening_year,opening_months,opening_gross,opening_pension,opening_zakat,opening_tax,recorded_by,version)=
 (excluded.tax_status,excluded.permanent,excluded.health,excluded.accident,excluded.old_age,excluded.pension,excluded.opening_year,excluded.opening_months,excluded.opening_gross,excluded.opening_pension,excluded.opening_zakat,excluded.opening_tax,excluded.recorded_by,excluded.version)
 WHERE p.version=excluded.version-1`, p.Staff, p.TaxStatus, p.Permanent, p.Health, p.Accident, p.OldAge, p.Pension, p.OpeningYear,
		p.Opening.Months, p.Opening.Gross, p.Opening.Pension, p.Opening.Zakat, p.Opening.Tax, by, p.Version)
	if err := saved(n, err, p.Version); err != nil {
		return err
	}
	if _, err := s.tx.Run(ctx, "clear pay amounts", `DELETE FROM payroll.setup_amount WHERE unit_id=`+db.ReadableUnit+` AND staff_id=$1`, p.Staff); err != nil {
		return err
	}
	components, amounts := []value.ID{}, []int64{}
	for id, amount := range p.Amounts {
		if amount > 0 {
			components, amounts = append(components, id), append(amounts, int64(amount))
		}
	}
	_, err = s.tx.Run(ctx, "save pay amounts", `INSERT INTO payroll.setup_amount(staff_id,component_id,amount) SELECT $1,c,a FROM unnest($2::uuid[],$3::bigint[]) AS x(c,a)`, p.Staff, components, amounts)
	return err
}

func (s session) Rates(ctx context.Context, month value.Date) (d.Rates, error) {
	var out d.Rates
	err := s.tx.QueryRow(ctx, `SELECT (SELECT rules FROM payroll.national_rate WHERE kind='income_tax' AND valid_from<=$1 ORDER BY valid_from DESC LIMIT 1),
 (SELECT rules FROM payroll.national_rate WHERE kind='health' AND valid_from<=$1 ORDER BY valid_from DESC LIMIT 1),
 (SELECT rules FROM payroll.national_rate WHERE kind='work' AND valid_from<=$1 ORDER BY valid_from DESC LIMIT 1)`, month).Scan(&out.Tax, &out.Health, &out.Work)
	if err != nil {
		return out, db.Doing("read national rates", err)
	}
	rows, err := s.schoolRates(ctx, `valid_from<=$1 ORDER BY valid_from DESC LIMIT 1`, month)
	if len(rows) == 1 {
		out.School = &rows[0]
	}
	return out, err
}

func (s session) NationalRates(ctx context.Context) ([]d.NationalRate, error) {
	return db.List(ctx, s.tx, "read sources of rates", `SELECT kind,valid_from,source,url FROM payroll.national_rate ORDER BY kind,valid_from DESC`, nil, func(row pgx.CollectableRow) (d.NationalRate, error) {
		var r d.NationalRate
		return r, db.Doing("scan rate", row.Scan(&r.Kind, &r.From, &r.Source, &r.URL))
	})
}

func (s session) schoolRates(ctx context.Context, rest string, args ...any) ([]d.SchoolRates, error) {
	return db.List(ctx, s.tx, "read school rates", `SELECT valid_from,accident_rate,pension_ceiling,minimum_wage,source,version FROM payroll.school_rate WHERE unit_id=`+db.ReadableUnit+` AND `+rest, args, func(row pgx.CollectableRow) (d.SchoolRates, error) {
		var r d.SchoolRates
		return r, db.Doing("scan school rate", row.Scan(&r.From, &r.Accident, &r.PensionCeiling, &r.MinimumWage, &r.Source, &r.Version))
	})
}

func (s session) SchoolRates(ctx context.Context) ([]d.SchoolRates, error) {
	return s.schoolRates(ctx, `true ORDER BY valid_from DESC LIMIT 100`)
}

func (s session) SaveSchoolRates(ctx context.Context, r d.SchoolRates, by value.ID) error {
	n, err := s.tx.Run(ctx, "save school rates", `INSERT INTO payroll.school_rate AS r (valid_from,accident_rate,pension_ceiling,minimum_wage,source,recorded_by,version) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT (unit_id,valid_from) DO UPDATE SET (accident_rate,pension_ceiling,minimum_wage,source,recorded_by,version)=
 (excluded.accident_rate,excluded.pension_ceiling,excluded.minimum_wage,excluded.source,excluded.recorded_by,excluded.version) WHERE r.version=excluded.version-1`,
		r.From, r.Accident, r.PensionCeiling, r.MinimumWage, r.Source, by, r.Version)
	return saved(n, err, r.Version)
}
