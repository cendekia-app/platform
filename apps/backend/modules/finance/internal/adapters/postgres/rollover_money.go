package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// OpenMoney is how many pupils still have money open and how much in all.
type OpenMoney struct {
	Pupils int32
	Total  value.Rupiah
}

// OpenSavings adds up the savings the pupils still have, in the caller's transaction and unit. An account that is not in
// the ledger yet keeps its own balance.
func OpenSavings(ctx context.Context, tx pgx.Tx, pupils []value.ID) (OpenMoney, error) {
	var out OpenMoney
	err := tx.QueryRow(ctx, `SELECT count(*)::int,coalesce(sum(coalesce(l.balance,a.balance)),0)::bigint FROM finance.savings_account a
 LEFT JOIN finance.ledger_account l ON (l.unit_id,l.id)=(a.unit_id,a.ledger_account_id)
 WHERE a.unit_id=tenancy.current_unit() AND a.student_id=ANY($1) AND coalesce(l.balance,a.balance)>0`, pupils).Scan(&out.Pupils, &out.Total)
	if err != nil {
		return out, fmt.Errorf("read open savings: %w", err)
	}
	return out, nil
}

// OpenFees adds up the bills the pupils still owe, whatever year they are from.
func OpenFees(ctx context.Context, tx pgx.Tx, pupils []value.ID) (OpenMoney, error) {
	var out OpenMoney
	err := tx.QueryRow(ctx, `SELECT count(DISTINCT i.student_id)::int,coalesce(sum(b.balance),0)::bigint FROM finance.fee_invoice i
 JOIN finance.fee_invoice_balance b ON (b.unit_id,b.invoice_id)=(i.unit_id,i.id)
 WHERE i.unit_id=tenancy.current_unit() AND i.student_id=ANY($1) AND b.balance>0`, pupils).Scan(&out.Pupils, &out.Total)
	if err != nil {
		return out, fmt.Errorf("read open fees: %w", err)
	}
	return out, nil
}
