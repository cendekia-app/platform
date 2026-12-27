package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

type Register struct {
	Hours         map[string]int
	Pool, Console *pgxpool.Pool
	Audit         audit.Service
	People        people.Service
	Org           org.Service
	Clock         value.Clock
}

func (s Register) foundation(ctx context.Context, id value.ID) error {
	if s.Org == nil {
		return a.Unavailable
	}
	_, err := s.Org.FoundationContacts(ctx, id)
	if errors.Is(err, org.ErrNotFound) {
		return a.Foundation
	}
	if err != nil {
		return a.Unavailable
	}
	return nil
}
func (s Register) record(ctx context.Context, tx pgx.Tx, action, kind string, id value.ID) error {
	if s.Audit == nil {
		return a.Unavailable
	}
	return s.Audit.Record(ctx, tx, audit.Entry{Action: "privacy." + action, TargetType: "privacy." + kind, TargetID: id, Changes: []audit.Change{{Field: "record", Secret: true}}})
}
func lock(ctx context.Context, tx pgx.Tx, key string) error {
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", key); err != nil {
		return fmt.Errorf("lock submission: %w", err)
	}
	return nil
}

const noticeCols = "id,foundation_id,version,effective_from,title,body,published_at"

func (s Register) Current(ctx context.Context) (n a.Notice, err error) {
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("SELECT "+noticeCols+" FROM notice WHERE effective_from<=$1 ORDER BY effective_from DESC,version DESC LIMIT 1", value.Today(s.Clock)).QueryRow(func(r pgx.Row) error {
			return r.Scan(&n.ID, &n.FoundationID, &n.Version, &n.EffectiveFrom, &n.Title, &n.Body, &n.PublishedAt)
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = a.Missing
	}
	return n, err
}
func (s Register) Notices(ctx context.Context, id value.ID, q a.Search) (out []a.Notice, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT "+noticeCols+" FROM privacy.notice WHERE foundation_id=$1 ORDER BY version DESC LIMIT $2 OFFSET $3", id, q.Limit+1, q.Offset)
		if e != nil {
			return fmt.Errorf("notices: %w", e)
		}
		out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Notice])
		if e != nil {
			return fmt.Errorf("notices: %w", e)
		}
		return nil
	})
	return out, err
}
func (s Register) Publish(ctx context.Context, key string, n a.Notice) (out a.Notice, err error) {
	if err = s.foundation(ctx, n.FoundationID); err != nil {
		return out, err
	}
	actor, _ := tenancy.SubjectFrom(ctx)
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, n.FoundationID.String()); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, "SELECT "+noticeCols+" FROM privacy.notice WHERE foundation_id=$1 AND submission_key=$2", n.FoundationID, key).Scan(&out.ID, &out.FoundationID, &out.Version, &out.EffectiveFrom, &out.Title, &out.Body, &out.PublishedAt)
		if err == nil {
			if out.Title != n.Title || out.Body != n.Body || out.EffectiveFrom != n.EffectiveFrom {
				return a.Replay
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("publish: %w", err)
		}
		if n.EffectiveFrom.Before(value.Today(s.Clock)) {
			return a.Past
		}
		out = n
		out.ID = value.NewID()
		err = tx.QueryRow(ctx, `INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key)
 SELECT $1,$2,coalesce(max(version),0)+1,$3,$4,$5,$6,$7 FROM privacy.notice WHERE foundation_id=$2 RETURNING version,published_at`, out.ID, n.FoundationID, n.EffectiveFrom, n.Title, n.Body, actor, key).Scan(&out.Version, &out.PublishedAt)
		if err != nil {
			return fmt.Errorf("publish: %w", err)
		}
		return s.record(ctx, tx, "notice.manage", "notice", out.ID)
	})
	return out, err
}
func (s Register) AddPurpose(ctx context.Context, key string, f value.ID, p a.Purpose) (out a.Purpose, err error) {
	if err = s.foundation(ctx, f); err != nil {
		return out, err
	}
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		out = p
		out.ID = value.NewID()
		out.Active = true
		tag, e := tx.Exec(ctx, `INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key)
 VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT DO NOTHING`, out.ID, f, p.Code, p.Title, p.Description, key)
		if e != nil {
			return fmt.Errorf("add purpose: %w", e)
		}
		if tag.RowsAffected() == 0 {
			e = tx.QueryRow(ctx, "SELECT id,code,title,description,active FROM privacy.consent_purpose WHERE foundation_id=$1 AND submission_key=$2", f, key).Scan(&out.ID, &out.Code, &out.Title, &out.Description, &out.Active)
			if errors.Is(e, pgx.ErrNoRows) {
				return a.Taken
			}
			if e != nil {
				return fmt.Errorf("add purpose: %w", e)
			}
			if out.Code != p.Code || out.Title != p.Title || out.Description != p.Description {
				return a.Replay
			}
			return nil
		}
		return s.record(ctx, tx, "purpose.manage", "consent_purpose", out.ID)
	})
	return out, err
}
func (s Register) FoundationPurposes(ctx context.Context, f value.ID, q a.Search) (out []a.Purpose, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT id,code,title,description,active FROM privacy.consent_purpose WHERE foundation_id=$1 ORDER BY code LIMIT $2 OFFSET $3", f, q.Limit+1, q.Offset)
		if e != nil {
			return fmt.Errorf("foundation purposes: %w", e)
		}
		out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Purpose])
		if e != nil {
			return fmt.Errorf("foundation purposes: %w", e)
		}
		return nil
	})
	return out, err
}
func (s Register) Deactivate(ctx context.Context, id value.ID) (p a.Purpose, err error) {
	err = db.InConsoleTx(ctx, s.Console, func(tx pgx.Tx) error {
		if err := lock(ctx, tx, id.String()); err != nil {
			return err
		}
		e := tx.QueryRow(ctx, "UPDATE privacy.consent_purpose SET active=false,version=version+1 WHERE id=$1 AND active RETURNING id,code,title,description,active", id).Scan(&p.ID, &p.Code, &p.Title, &p.Description, &p.Active)
		if errors.Is(e, pgx.ErrNoRows) {
			return a.Disabled
		}
		if e != nil {
			return fmt.Errorf("deactivate: %w", e)
		}
		return s.record(ctx, tx, "purpose.manage", "consent_purpose", id)
	})
	return p, err
}
func (s Register) Purposes(ctx context.Context, q a.Search) (out []a.Purpose, err error) {
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("SELECT id,code,title,description,active FROM consent_purpose WHERE ($1::bool IS NULL OR active=$1) ORDER BY code LIMIT $2 OFFSET $3", q.Active, q.Limit+1, q.Offset).Query(func(rows pgx.Rows) error {
			var e error
			out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Purpose])
			if e != nil {
				return fmt.Errorf("purposes: %w", e)
			}
			return nil
		})
	})
	return out, err
}
func (s Register) Decisions(ctx context.Context, q a.Search) (out []a.Decision, err error) {
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`WITH ranked AS (SELECT *,row_number() OVER (PARTITION BY student_id,guardian_id,purpose_id ORDER BY decided_on DESC,recorded_at DESC,id DESC) AS rn
 FROM consent_decision WHERE ($1::text='' OR student_id=nullif($1,'')::uuid) AND ($2::text='' OR guardian_id=nullif($2,'')::uuid) AND ($3::text='' OR purpose_id=nullif($3,'')::uuid))
 SELECT id,student_id,guardian_id,authority_id,purpose_id,decision,notice_id,evidence,upload_id,decided_on,recorded_at FROM ranked
 WHERE (NOT $4 OR rn=1) ORDER BY decided_on DESC,recorded_at DESC,id DESC LIMIT $5 OFFSET $6`, q.Student, q.Guardian, q.Purpose, q.Latest, q.Limit+1, q.Offset).Query(func(rows pgx.Rows) error {
			var e error
			out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Decision])
			if e != nil {
				return fmt.Errorf("decisions: %w", e)
			}
			return nil
		})
	})
	if err == nil {
		ids := make([]value.ID, min(len(out), int(q.Limit)))
		for j := range ids {
			ids[j] = out[j].ID
		}
		if s.Audit == nil {
			return nil, a.Unavailable
		}
		err = s.Audit.RecordRead(ctx, audit.Read{Operation: "listConsentDecisions", Purpose: "view", TargetType: "privacy.consent_decision", TargetIDs: ids})
	}
	return out, err
}
