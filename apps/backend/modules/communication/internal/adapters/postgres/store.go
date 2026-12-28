// Package postgres keeps announcements under the caller's tenant scope.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Pool  *pgxpool.Pool
	Audit Trail
}

type session struct {
	Store
	tx pgx.Tx
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if write && s.Audit == nil {
		return d.ErrUnavailable
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
	if err != nil {
		return fmt.Errorf("communication transaction: %w", err)
	}
	return nil
}

func failed(what string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", what, err)
}

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

const columns = "id,title,body,audience,class_group_id,class_name,status,author_id,published_by,published_at,withdrawn_by,withdrawn_at,withdrawn_note,version,created_at"

func scan(row pgx.CollectableRow) (d.Announcement, error) {
	var x d.Announcement
	err := row.Scan(&x.ID, &x.Title, &x.Body, &x.Audience, &x.Class, &x.ClassName, &x.Status, &x.Author, &x.PublishedBy, &x.PublishedAt,
		&x.WithdrawnBy, &x.WithdrawnAt, &x.Note, &x.Version, &x.CreatedAt)
	return x, failed("scan announcement", err)
}

// List repeats domain.Announcement.Visible in SQL, so that a page is full.
func (s session) List(ctx context.Context, q a.Query) ([]d.Announcement, error) {
	var at, id any
	if q.After != nil {
		at, id = q.After.At, q.After.ID
	}
	rows, err := s.tx.Query(ctx, `SELECT `+columns+` FROM communication.announcement
 WHERE unit_id=`+readable+` AND ($1='' OR status=$1)
 AND ($2 OR author_id=$3 OR class_group_id=ANY($4::uuid[]) OR (status='published' AND audience<>'class'))
 AND ($5::timestamptz IS NULL OR (coalesce(published_at,created_at),id)<($5,$6::uuid))
 ORDER BY coalesce(published_at,created_at) DESC,id DESC LIMIT $7`, q.Status, q.Reach.All, q.Reader, q.Reach.Classes, at, id, q.Limit)
	if err != nil {
		return nil, failed("list announcements", err)
	}
	out, err := pgx.CollectRows(rows, scan)
	return out, failed("list announcements", err)
}

func (s session) one(ctx context.Context, where string, args ...any) (d.Announcement, error) {
	rows, err := s.tx.Query(ctx, `SELECT `+columns+` FROM communication.announcement WHERE unit_id=`+readable+` AND `+where, args...)
	if err != nil {
		return d.Announcement{}, failed("read announcement", err)
	}
	x, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return x, d.ErrNotFound
	}
	return x, failed("read announcement", err)
}

func (s session) Get(ctx context.Context, id value.ID, lock bool) (d.Announcement, error) {
	if lock {
		return s.one(ctx, "id=$1 FOR UPDATE", id)
	}
	return s.one(ctx, "id=$1", id)
}

func (s session) Add(ctx context.Context, x d.Announcement, key string) (d.Announcement, bool, error) {
	tag, err := s.tx.Exec(ctx, `INSERT INTO communication.announcement(id,title,body,audience,class_group_id,class_name,author_id,submission_key,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9) ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`,
		x.ID, x.Title, x.Body, x.Audience, x.Class, x.ClassName, x.Author, key, x.CreatedAt)
	if err != nil {
		return x, false, failed("add announcement", err)
	}
	if tag.RowsAffected() == 1 {
		return x, false, nil
	}
	x, err = s.one(ctx, "author_id=$1 AND submission_key=$2", x.Author, key)
	return x, true, err
}

func (s session) Save(ctx context.Context, x d.Announcement) error {
	_, err := s.tx.Exec(ctx, `UPDATE communication.announcement SET title=$2,body=$3,audience=$4,class_group_id=$5,class_name=$6,status=$7,
 published_by=$8,published_at=$9,withdrawn_by=$10,withdrawn_at=$11,withdrawn_note=$12,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`,
		x.ID, x.Title, x.Body, x.Audience, x.Class, x.ClassName, x.Status, x.PublishedBy, x.PublishedAt, x.WithdrawnBy, x.WithdrawnAt, x.Note)
	return failed("save announcement", err)
}

func (s session) Openings(ctx context.Context, id value.ID) (n int32, err error) {
	err = s.tx.QueryRow(ctx, `SELECT count(*) FROM communication.announcement_opening WHERE unit_id=`+readable+` AND announcement_id=$1`, id).Scan(&n)
	return n, failed("count openings", err)
}

func (s session) Record(ctx context.Context, c a.Change) error {
	e := audit.Entry{Action: c.Action, TargetType: "communication.announcement", TargetID: c.Row.ID}
	for _, f := range [...]struct{ name, value string }{{"audience", c.Row.Audience}, {"status", c.Row.Status}} {
		v, err := json.Marshal(f.value)
		if err != nil {
			return fmt.Errorf("audit announcement: %w", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: f.name, New: v})
	}
	return failed("audit announcement", s.Audit.Record(ctx, s.tx, e))
}
