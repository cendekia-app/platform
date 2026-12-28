package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

// These queries see rows only inside Store.Confidential, and only of the unit the caller works in.
const noteColumns = "n.id,n.student_id,n.counsellor_id,n.held_on,n.field,n.note,n.follow_up,n.follow_up_on,n.created_at,n.version"

func intoNote(n *d.Note) []any {
	return []any{&n.ID, &n.Student, &n.Counsellor, &n.HeldOn, &n.Field, &n.Text, &n.FollowUp, &n.FollowUpOn, &n.CreatedAt, &n.Version}
}

func scanNote(row pgx.CollectableRow) (d.Note, error) {
	var n d.Note
	return n, db.Doing("scan note", row.Scan(intoNote(&n)...))
}

func (s session) Counselled(ctx context.Context) ([]a.Counselled, error) {
	return db.List(ctx, s.tx, "read counselled pupils", `SELECT * FROM (SELECT DISTINCT ON (n.student_id) `+noteColumns+`,(count(*) OVER (PARTITION BY n.student_id))::int
 FROM affairs.counselling_note n WHERE n.unit_id=tenancy.current_unit() ORDER BY n.student_id,n.held_on DESC,n.id DESC) x ORDER BY held_on DESC,id DESC LIMIT 500`, nil,
		func(row pgx.CollectableRow) (a.Counselled, error) {
			var c a.Counselled
			err := row.Scan(append(intoNote(&c.Latest), &c.Notes)...)
			return c, db.Doing("scan counselled pupil", err)
		})
}

func (s session) Notes(ctx context.Context, student value.ID) ([]d.Note, error) {
	return db.List(ctx, s.tx, "read notes", `SELECT `+noteColumns+` FROM affairs.counselling_note n WHERE n.unit_id=tenancy.current_unit() AND n.student_id=$1
 ORDER BY n.held_on DESC,n.id DESC LIMIT 200`, []any{student}, scanNote)
}

func (s session) Note(ctx context.Context, id value.ID, lock bool) (d.Note, error) {
	query := `SELECT ` + noteColumns + ` FROM affairs.counselling_note n WHERE n.unit_id=tenancy.current_unit() AND n.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	return first(db.List(ctx, s.tx, "read note", query, []any{id}, scanNote))
}

func (s session) AddNote(ctx context.Context, n d.Note, key value.Submission) (value.ID, bool, error) {
	added, err := s.tx.Run(ctx, "add note", `INSERT INTO affairs.counselling_note(id,student_id,counsellor_id,held_on,field,note,follow_up,follow_up_on,submission_key,request_hash,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (unit_id,counsellor_id,submission_key) DO NOTHING`,
		n.ID, n.Student, n.Counsellor, n.HeldOn, n.Field, n.Text, n.FollowUp, n.FollowUpOn, key.Key, key.Hash[:], n.CreatedAt)
	if err != nil {
		return n.ID, false, err
	}
	return s.added(ctx, added, n.ID, `SELECT id,request_hash FROM affairs.counselling_note WHERE unit_id=tenancy.current_unit() AND counsellor_id=$1 AND submission_key=$2`, n.Counsellor, key)
}

func (s session) SaveNote(ctx context.Context, n d.Note) error {
	done, err := s.tx.Run(ctx, "save note", `UPDATE affairs.counselling_note SET held_on=$2,field=$3,note=$4,follow_up=$5,follow_up_on=$6,version=$7
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$7-1`, n.ID, n.HeldOn, n.Field, n.Text, n.FollowUp, n.FollowUpOn, n.Version)
	return saved(done, err, n.Version)
}
