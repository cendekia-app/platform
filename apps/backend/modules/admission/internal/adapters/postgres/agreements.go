package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

func (s session) Agreements(ctx context.Context, applications []value.ID) (map[value.ID][]d.Agreement, error) {
	return readAgreements(ctx, s.tx, applications)
}

func (s session) Agree(ctx context.Context, application value.ID, rows []d.Agreement) error {
	scope, _ := tenancy.From(ctx)
	return addAgreements(ctx, s.tx, scope.Unit, application, rows)
}

func (w ownWork) Agree(ctx context.Context, application value.ID, rows []d.Agreement) error {
	return addAgreements(ctx, w.tx, w.unit, application, rows)
}

// readAgreements leaves the unit to the policies, like readAnswersOf.
func readAgreements(ctx context.Context, tx pgx.Tx, applications []value.ID) (map[value.ID][]d.Agreement, error) {
	rows, err := tx.Query(ctx, `SELECT application_id,statement,text_version,agreed_by,agreed_at,recorded_by,recorded_staff FROM admission.agreement WHERE application_id=ANY($1) ORDER BY statement`, applications)
	if err != nil {
		return nil, failed("read agreements", err)
	}
	out := make(map[value.ID][]d.Agreement, len(applications))
	var of value.ID
	var x d.Agreement
	var version []byte
	var account, staff *value.ID // nil when the family agreed online
	_, err = pgx.ForEachRow(rows, []any{&of, &x.Statement, &version, &x.Name, &x.By.At, &account, &staff}, func() error {
		next := x
		copy(next.Version[:], version)
		if account != nil && staff != nil {
			next.By.Account, next.By.Staff = *account, *staff
		}
		out[of] = append(out[of], next)
		return nil
	})
	return out, failed("read agreements", err)
}

func addAgreements(ctx context.Context, tx pgx.Tx, unit, application value.ID, rows []d.Agreement) error {
	for _, x := range rows {
		// Two windows of one family may agree at once. The first one counts.
		if _, err := tx.Exec(ctx, `INSERT INTO admission.agreement(unit_id,application_id,statement,text_version,agreed_by,agreed_at,recorded_by,recorded_staff) VALUES($1,$2,$3,$4,$5,$6,$7,$8)
 ON CONFLICT DO NOTHING`, unit, application, x.Statement, x.Version[:], x.Name, x.By.At, optional(x.By.Account), optional(x.By.Staff)); err != nil {
			return failed("save agreement", err)
		}
	}
	return nil
}
