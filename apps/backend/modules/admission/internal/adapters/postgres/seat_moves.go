package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// seatMoves lists the seats that came to or left one wave, newest first, with the track on the other side.
func (s session) seatMoves(ctx context.Context, intake value.ID) ([]d.SeatMove, error) {
	rows, err := s.tx.Query(ctx, `SELECT m.id,m.from_intake_id,m.to_intake_id,m.seats,m.reason,m.moved_by,m.moved_staff,m.moved_at,i.track FROM admission.seat_move m
 JOIN admission.intake i ON (i.unit_id,i.id)=(m.unit_id,CASE WHEN m.from_intake_id=$1 THEN m.to_intake_id ELSE m.from_intake_id END)
 WHERE m.unit_id=`+readable+` AND $1 IN (m.from_intake_id,m.to_intake_id) ORDER BY m.moved_at DESC,m.id LIMIT 100`, intake)
	if err != nil {
		return nil, failed("list seat moves", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.SeatMove, error) {
		var m d.SeatMove
		err := row.Scan(&m.ID, &m.From, &m.To, &m.Seats, &m.Reason, &m.By.Account, &m.By.Staff, &m.By.At, &m.Track)
		return m, failed("scan seat move", err)
	})
	return out, failed("list seat moves", err)
}

func (s session) AddSeatMove(ctx context.Context, m d.SeatMove) error {
	return s.exec(ctx, "add seat move", `INSERT INTO admission.seat_move(id,from_intake_id,to_intake_id,seats,reason,moved_by,moved_staff,moved_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		m.ID, m.From, m.To, m.Seats, m.Reason, m.By.Account, m.By.Staff, m.By.At)
}
