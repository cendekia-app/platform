package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/consolidation/internal/domain"
)

const policyQuery = `SELECT id,unit_id,title,number,body,starts_on,state,issued_on,reason,version FROM consolidation.policy`

func scanPolicy(row pgx.CollectableRow) (d.Policy, error) {
	var p d.Policy
	err := row.Scan(&p.ID, &p.Office, &p.Title, &p.Number, &p.Body, &p.StartsOn, &p.State, &p.IssuedOn, &p.Reason, &p.Version)
	return p, db.Doing("scan policy", err)
}

func (s session) Policies(ctx context.Context) ([]d.Policy, error) {
	rows, err := db.List(ctx, s.tx, "read policies", policyQuery+` ORDER BY id DESC LIMIT 200`, nil, scanPolicy)
	if err != nil {
		return nil, err
	}
	return rows, s.receipts(ctx, rows)
}

func (s session) Policy(ctx context.Context, id value.ID) (d.Policy, error) {
	rows, err := db.List(ctx, s.tx, "read policy", policyQuery+` WHERE id=$1`, []any{id}, scanPolicy)
	if err == nil {
		err = s.receipts(ctx, rows)
	}
	return one(rows, err)
}

// receipts adds to each policy the units it went to.
func (s session) receipts(ctx context.Context, policies []d.Policy) error {
	at := make(map[value.ID]int, len(policies))
	ids := make([]value.ID, len(policies))
	for i, p := range policies {
		at[p.ID], ids[i] = i, p.ID
	}
	type row struct {
		policy value.ID
		d.Receipt
	}
	rows, err := db.List(ctx, s.tx, "read receipts", `SELECT policy_id,school_id,confirmed_on FROM consolidation.policy_unit WHERE policy_id=ANY($1) ORDER BY school_id`, []any{ids},
		func(r pgx.CollectableRow) (row, error) {
			var one row
			err := r.Scan(&one.policy, &one.School, &one.ConfirmedOn)
			return one, db.Doing("scan receipt", err)
		})
	for _, r := range rows {
		p := &policies[at[r.policy]]
		p.Receipts = append(p.Receipts, r.Receipt)
	}
	return err
}

func (s session) AddPolicy(ctx context.Context, p d.Policy, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add policy", `INSERT INTO consolidation.policy(id,title,number,body,starts_on,submission_key) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT ON CONSTRAINT policy_key DO NOTHING`,
		p.ID, p.Title, p.Number, p.Body, p.StartsOn, key)
	return s.added(ctx, n, err, p.ID, `SELECT id FROM consolidation.policy WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) SavePolicy(ctx context.Context, p d.Policy) error {
	n, err := s.tx.Run(ctx, "save policy", `UPDATE consolidation.policy SET title=$2,number=$3,body=$4,starts_on=$5,state=$6,issued_on=$7,reason=$8,version=$9
 WHERE id=$1 AND unit_id=tenancy.current_unit() AND version=$9-1`, p.ID, p.Title, p.Number, p.Body, p.StartsOn, p.State, p.IssuedOn, p.Reason, p.Version)
	return saved(n, err, p.Version)
}

func (s session) AddReceipts(ctx context.Context, p d.Policy) error {
	schools := make([]value.ID, len(p.Receipts))
	for i, r := range p.Receipts {
		schools[i] = r.School
	}
	_, err := s.tx.Run(ctx, "send policy", `INSERT INTO consolidation.policy_unit(policy_id,school_id) SELECT $1,unnest($2::uuid[])`, p.ID, schools)
	return err
}

// Confirm leaves an earlier confirmation as it is.
func (s session) Confirm(ctx context.Context, policy, account value.ID, on value.Date) (bool, error) {
	n, err := s.tx.Run(ctx, "confirm policy", `UPDATE consolidation.policy_unit SET confirmed_on=$2,confirmed_by=$3 WHERE policy_id=$1 AND school_id=tenancy.current_unit() AND confirmed_on IS NULL`, policy, on, account)
	return n > 0, err
}
