package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// These queries see rows only inside Store.Aid, and only of the unit the caller works in.
const aidColumns = "id,student_id,source,period,ground,proposed_on,decision,decided_on,amount,active_on,received_on,recorded_by,created_at,version"

func scanAid(row pgx.CollectableRow) (d.AidRecord, error) {
	var a d.AidRecord
	err := row.Scan(&a.ID, &a.Student, &a.Source, &a.Period, &a.Ground, &a.ProposedOn, &a.Decision, &a.DecidedOn, &a.Amount, &a.ActiveOn, &a.Receipt, &a.RecordedBy, &a.CreatedAt, &a.Version)
	return a, db.Doing("scan aid record", err)
}

func (s session) AidPage(ctx context.Context, before value.ID, limit int) ([]d.AidRecord, error) {
	return db.List(ctx, s.tx, "read aid records", `SELECT `+aidColumns+` FROM affairs.aid_record WHERE ($1=`+nobody+`::uuid OR id<$1)
 ORDER BY id DESC LIMIT $2`, []any{before, limit}, scanAid)
}

func (s session) AidRecord(ctx context.Context, id value.ID) (d.AidRecord, error) {
	query := `SELECT ` + aidColumns + ` FROM affairs.aid_record WHERE id=$1 FOR UPDATE`
	return first(db.List(ctx, s.tx, "read aid record", query, []any{id}, scanAid))
}

func (s session) MatchCheckedNISN(ctx context.Context, student value.ID, expected string) (bool, error) {
	return people.MatchCheckedNISN(ctx, s.tx, student, expected)
}

func (s session) AddAidRecord(ctx context.Context, a d.AidRecord, key value.Submission) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add aid record", `INSERT INTO affairs.aid_record(`+aidColumns+`,submission_key,request_hash)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16) ON CONFLICT DO NOTHING`,
		a.ID, a.Student, a.Source, a.Period, a.Ground, a.ProposedOn, a.Decision, a.DecidedOn, a.Amount, a.ActiveOn, a.Receipt, a.RecordedBy, a.CreatedAt, a.Version, key.Key, key.Hash[:])
	if err != nil {
		return a.ID, false, err
	}
	id, added, err := s.added(ctx, n, a.ID, `SELECT id,request_hash FROM affairs.aid_record WHERE recorded_by=$1 AND submission_key=$2`, a.RecordedBy, key)
	// Nothing was added under this key, so the pupil already has a record for this source and period.
	if isNone(err) {
		err = &d.FieldError{Field: "body.period", Message: "Murid ini sudah dicatat untuk sumber dan periode ini"}
	}
	return id, added, err
}

func (s session) SaveAidRecord(ctx context.Context, a d.AidRecord) error {
	done, err := s.tx.Run(ctx, "save aid record", `UPDATE affairs.aid_record SET ground=$2,proposed_on=$3,decision=$4,decided_on=$5,amount=$6,active_on=$7,received_on=$8,version=$9
 WHERE id=$1 AND version=$9-1`, a.ID, a.Ground, a.ProposedOn, a.Decision, a.DecidedOn, a.Amount, a.ActiveOn, a.Receipt, a.Version)
	return saved(done, err, a.Version)
}
