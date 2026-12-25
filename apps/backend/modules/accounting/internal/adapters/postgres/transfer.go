package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// Row-level security leaves the transfers and contributions in which the unit is one of the two sides.
const (
	transferQuery     = `SELECT id,unit_id,receiver_id,day,amount,memo,proof,contribution_id,month,entry_id,state,received_on,received_entry_id,reason,version FROM accounting.unit_transfer`
	contributionQuery = `SELECT id,unit_id,school_id,name,coalesce(amount,0),coalesce(share,0),first_month,last_month,version FROM accounting.contribution`
)

func scanTransfer(row pgx.CollectableRow) (d.Transfer, error) {
	var t d.Transfer
	var contribution *value.ID
	var month *value.Date
	err := row.Scan(&t.ID, &t.From, &t.To, &t.Day, &t.Amount, &t.Memo, &t.Proof, &contribution, &month, &t.SentEntry, &t.State, &t.ReceivedOn, &t.ReceivedEntry, &t.Reason, &t.Version)
	if contribution != nil && month != nil {
		t.Pays = &d.ContributionMonth{Contribution: *contribution, Month: *month}
	}
	return t, db.Doing("scan transfer", err)
}

func (s session) Transfers(ctx context.Context, f a.TransferFilter) ([]d.Transfer, error) {
	return db.List(ctx, s.tx, "read transfers", transferQuery+` WHERE ($1::uuid='00000000-0000-0000-0000-000000000000' OR id<$1)
 AND (NOT $2 OR (state='sent' AND receiver_id=tenancy.current_unit()) OR (state='refused' AND unit_id=tenancy.current_unit())) ORDER BY id DESC LIMIT $3`,
		[]any{f.Before, f.Waiting, f.Limit}, scanTransfer)
}

func (s session) Transfer(ctx context.Context, id value.ID) (d.Transfer, error) {
	rows, err := db.List(ctx, s.tx, "read transfer", transferQuery+` WHERE id=$1`, []any{id}, scanTransfer)
	return first(rows, err, d.ErrNotFound)
}

func (s session) TransferOf(ctx context.Context, entry value.ID) (d.Transfer, error) {
	rows, err := db.List(ctx, s.tx, "find the transfer of an entry", transferQuery+` WHERE entry_id=$1 AND unit_id=tenancy.current_unit()`, []any{entry}, scanTransfer)
	return first(rows, err, d.ErrNotFound)
}

func (s session) OfTransfer(ctx context.Context, entry value.ID) (bool, error) {
	var linked bool
	err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM accounting.unit_transfer WHERE $1 IN (entry_id,received_entry_id))`, entry).Scan(&linked)
	return linked, db.Doing("find the transfer of an entry", err)
}

func (s session) AddTransfer(ctx context.Context, t d.Transfer) error {
	var contribution *value.ID
	var month *value.Date
	if t.Pays != nil {
		contribution, month = &t.Pays.Contribution, &t.Pays.Month
	}
	_, err := s.tx.Run(ctx, "add transfer", `INSERT INTO accounting.unit_transfer(id,receiver_id,day,amount,memo,proof,contribution_id,month,entry_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		t.ID, t.To, t.Day, t.Amount, t.Memo, t.Proof, contribution, month, t.SentEntry)
	return err
}

func (s session) SaveTransfer(ctx context.Context, t d.Transfer) error {
	n, err := s.tx.Run(ctx, "save transfer", `UPDATE accounting.unit_transfer SET state=$2,received_on=$3,received_entry_id=$4,reason=$5,version=$6 WHERE id=$1 AND version=$6-1`,
		t.ID, t.State, t.ReceivedOn, t.ReceivedEntry, t.Reason, t.Version)
	return saved(n, err, t.Version)
}

func scanContribution(row pgx.CollectableRow) (d.Contribution, error) {
	var c d.Contribution
	err := row.Scan(&c.ID, &c.Office, &c.School, &c.Name, &c.Fixed, &c.Share, &c.First, &c.Last, &c.Version)
	return c, db.Doing("scan contribution", err)
}

func (s session) Contributions(ctx context.Context) ([]d.Contribution, error) {
	return db.List(ctx, s.tx, "read contributions", contributionQuery+` WHERE last_month IS NULL OR last_month>=first_month ORDER BY id DESC LIMIT 500`, nil, scanContribution)
}

func (s session) Contribution(ctx context.Context, id value.ID) (d.Contribution, error) {
	rows, err := db.List(ctx, s.tx, "read contribution", contributionQuery+` WHERE id=$1`, []any{id}, scanContribution)
	return first(rows, err, d.ErrNotFound)
}

// HoldContribution locks by name, because a school may not update the row and so cannot lock it.
func (s session) HoldContribution(ctx context.Context, id value.ID) (d.Contribution, error) {
	if err := s.hold(ctx, "accounting.contribution:"+id.String()); err != nil {
		return d.Contribution{}, err
	}
	return s.Contribution(ctx, id)
}

func (s session) LastSent(ctx context.Context, id value.ID) (*value.Date, error) {
	var last *value.Date
	err := s.tx.QueryRow(ctx, `SELECT max(month) FROM accounting.unit_transfer WHERE contribution_id=$1 AND state<>'cancelled'`, id).Scan(&last)
	return last, db.Doing("find the last month that was sent", err)
}

func (s session) Paid(ctx context.Context) ([]a.Paid, error) {
	return db.List(ctx, s.tx, "sum contributions", `SELECT contribution_id,month,sum(amount)::bigint,(coalesce(sum(amount) FILTER (WHERE state='received'),0))::bigint
 FROM accounting.unit_transfer WHERE contribution_id IS NOT NULL AND state IN ('sent','received') GROUP BY 1,2`, nil, func(row pgx.CollectableRow) (a.Paid, error) {
		var p a.Paid
		err := row.Scan(&p.Contribution, &p.Month, &p.Sent, &p.Received)
		return p, db.Doing("scan a paid month", err)
	})
}

func (s session) AddContribution(ctx context.Context, c d.Contribution, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add contribution", `INSERT INTO accounting.contribution(id,school_id,name,amount,share,first_month,submission_key) VALUES($1,$2,$3,nullif($4::bigint,0),nullif($5::integer,0),$6,$7)
 ON CONFLICT ON CONSTRAINT contribution_key DO NOTHING`, c.ID, c.School, c.Name, c.Fixed, c.Share, c.First, key)
	if err != nil || n > 0 {
		return c.ID, err == nil, err
	}
	return s.keyed(ctx, `SELECT id FROM accounting.contribution WHERE unit_id=tenancy.current_unit() AND submission_key=$1`, key)
}

func (s session) SaveContribution(ctx context.Context, c d.Contribution) error {
	n, err := s.tx.Run(ctx, "save contribution", `UPDATE accounting.contribution SET last_month=$2,version=$3 WHERE id=$1 AND unit_id=tenancy.current_unit() AND version=$3-1`, c.ID, c.Last, c.Version)
	return saved(n, err, c.Version)
}
