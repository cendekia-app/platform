package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

func (s session) Selection(ctx context.Context, intake value.ID) (*d.Selection, error) {
	var x d.Selection
	var by, staff *value.ID
	var at *time.Time
	err := s.tx.QueryRow(ctx, `SELECT id,intake_id,status,offer_until,reserves,tie_reason,reason,proposed_by,proposed_staff,proposed_at,decided_by,decided_staff,decided_at,version
 FROM admission.selection WHERE unit_id=`+readable+` AND intake_id=$1 ORDER BY id DESC LIMIT 1`, intake).
		Scan(&x.ID, &x.Intake, &x.Status, &x.OfferUntil, &x.Reserves, &x.TieReason, &x.Reason, &x.Proposed.Account, &x.Proposed.Staff, &x.Proposed.At, &by, &staff, &at, &x.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, failed("read selection", err)
	}
	x.Decided = person(by, staff, at)
	rows, err := s.tx.Query(ctx, `SELECT application_id,place,result,application_version FROM admission.selection_row WHERE unit_id=`+readable+` AND selection_id=$1 ORDER BY place`, x.ID)
	if err != nil {
		return nil, failed("read selection rows", err)
	}
	x.Rows, err = pgx.CollectRows(rows, pgx.RowToStructByPos[d.Row])
	return &x, failed("read selection rows", err)
}

func (s session) AddSelection(ctx context.Context, x d.Selection) error {
	if err := s.exec(ctx, "add selection", `INSERT INTO admission.selection(id,intake_id,offer_until,reserves,tie_reason,proposed_by,proposed_staff,proposed_at,version) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		x.ID, x.Intake, x.OfferUntil, x.Reserves, x.TieReason, x.Proposed.Account, x.Proposed.Staff, x.Proposed.At, x.Version); err != nil {
		return err
	}
	n := len(x.Rows)
	ids, places, results, versions := make([]value.ID, n), make([]int32, n), make([]string, n), make([]int32, n)
	for i, r := range x.Rows {
		ids[i], places[i], results[i], versions[i] = r.Application, r.Place, string(r.Result), r.Version
	}
	return s.exec(ctx, "add selection rows", `INSERT INTO admission.selection_row(selection_id,application_id,place,result,application_version)
 SELECT $1,* FROM unnest($2::uuid[],$3::int[],$4::text[],$5::int[])`, x.ID, ids, places, results, versions)
}

func (s session) DecideSelection(ctx context.Context, x d.Selection) error {
	by, staff, at := parts(x.Decided)
	return s.exec(ctx, "decide selection", `UPDATE admission.selection SET status=$2,reason=$3,decided_by=$4,decided_staff=$5,decided_at=$6,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1`, x.ID, x.Status, x.Reason, by, staff, at)
}
