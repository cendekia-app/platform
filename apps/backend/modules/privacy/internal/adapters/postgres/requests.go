package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

const requestFields = "id,subject_type,subject_id,relation,kind,identity_check,description,received_at,due_at,status,outcome,closed_at,version"

func scanRequest(row pgx.Row) (r a.Request, err error) {
	err = row.Scan(&r.ID, &r.SubjectType, &r.SubjectID, &r.RequesterRelation, &r.Type, &r.IdentityCheck, &r.Description, &r.ReceivedAt, &r.DueAt, &r.Status, &r.Outcome, &r.ClosedAt, &r.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		err = a.NotFound
	}
	return r, err
}

func (s Register) subject(ctx context.Context, r a.Request) error {
	if s.People == nil {
		return a.Unavailable
	}
	var err error
	switch r.SubjectType {
	case "student":
		_, err = s.People.Student(ctx, r.SubjectID)
	case "guardian":
		_, err = s.People.Guardian(ctx, r.SubjectID)
	case "staff":
		_, err = s.People.Staff(ctx, r.SubjectID, value.Today(s.Clock))
	default:
		return a.Invalid
	}
	if errors.Is(err, people.ErrNotFound) {
		return a.UnknownSubject
	}
	if err != nil {
		return a.Unavailable
	}
	return nil
}
func (s Register) transition(ctx context.Context, tx pgx.Tx, r a.Request, actor, action string) error {
	if _, err := tx.Exec(ctx, `INSERT INTO request_transition(request_id,version,actor,status,note) VALUES($1,$2,$3,$4,$5)`, r.ID, r.Version, actor, r.Status, r.Outcome); err != nil {
		return fmt.Errorf("request history: %w", err)
	}
	return s.record(ctx, tx, action, "request", r.ID)
}

func (s Register) Receive(ctx context.Context, key string, r a.Request) (out a.Request, err error) {
	actor, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return out, a.Unavailable
	}
	if err = r.Receive(s.Clock.Now(), s.Hours[r.Type]); err != nil {
		return out, err
	}
	if err = s.subject(ctx, r); err != nil {
		return out, err
	}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		tag, e := tx.Exec(ctx, `INSERT INTO subject_request(id,subject_type,subject_id,relation,kind,identity_check,description,received_at,due_at,created_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT(unit_id,created_by,submission_key) DO NOTHING`,
			value.NewID(), r.SubjectType, r.SubjectID, r.RequesterRelation, r.Type, r.IdentityCheck, r.Description, r.ReceivedAt, r.DueAt, actor, key)
		if e != nil {
			return fmt.Errorf("receive: %w", e)
		}
		out, e = scanRequest(tx.QueryRow(ctx, "SELECT "+requestFields+" FROM subject_request WHERE created_by=$1 AND submission_key=$2", actor, key))
		if e != nil {
			return e
		}
		if tag.RowsAffected() == 0 {
			if !sameSubmission(r, out) {
				return a.Replay
			}
			return nil
		}
		return s.transition(ctx, tx, out, actor, "request.create")
	})
	if err != nil {
		return out, fmt.Errorf("receive: %w", err)
	}
	return out, nil
}
func sameSubmission(a, b a.Request) bool {
	return a.SubjectType == b.SubjectType && a.SubjectID == b.SubjectID && a.RequesterRelation == b.RequesterRelation && a.Type == b.Type && a.IdentityCheck == b.IdentityCheck && a.Description == b.Description && a.ReceivedAt.UnixMicro() == b.ReceivedAt.UnixMicro()
}

func (s Register) Move(ctx context.Context, id value.ID, to, note string) (out a.Request, err error) {
	actor, ok := tenancy.SubjectFrom(ctx)
	if !ok {
		return out, a.Unavailable
	}
	err = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		r, e := scanRequest(tx.QueryRow(ctx, "SELECT "+requestFields+" FROM subject_request WHERE id=$1 FOR UPDATE", id))
		if e != nil {
			return e
		}
		if !r.CanMove(to, note) {
			return a.Transition
		}
		out, e = scanRequest(tx.QueryRow(ctx, `UPDATE subject_request SET status=$2,outcome=$3,version=version+1,
 closed_at=CASE WHEN $2 IN ('completed','refused') THEN $4::timestamptz END WHERE id=$1 RETURNING `+requestFields, id, to, note, s.Clock.Now()))
		if e != nil {
			return e
		}
		action := "request.update"
		if to == "refused" {
			action = "request.refuse"
		}
		return s.transition(ctx, tx, out, actor, action)
	})
	if err != nil {
		return out, fmt.Errorf("move: %w", err)
	}
	return out, nil
}
func (s Register) ReadRequests(ctx context.Context, q a.Search, id *value.ID) (out []a.Request, err error) {
	var due *time.Time
	if q.Due != "" {
		t, e := time.Parse(time.RFC3339, q.Due)
		if e != nil {
			return nil, a.Invalid
		}
		due = &t
	}
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("SELECT "+requestFields+` FROM subject_request WHERE ($1::uuid IS NULL OR id=$1) AND ($2='' OR status=$2)
 AND ($3::timestamptz IS NULL OR due_at<$3) ORDER BY due_at,id LIMIT $4 OFFSET $5`, id, q.Status, due, q.Limit+1, q.Offset).Query(func(rows pgx.Rows) error {
			var e error
			out, e = pgx.CollectRows(rows, pgx.RowToStructByPos[a.Request])
			if e != nil {
				return fmt.Errorf("read requests: %w", e)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	if s.Audit == nil {
		return nil, a.Unavailable
	}
	op := "listDataSubjectRequests"
	if id != nil {
		if len(out) == 0 {
			return nil, a.NotFound
		}
		op = "getDataSubjectRequest"
	}
	ids := make([]value.ID, min(int(q.Limit), len(out)))
	for i := range ids {
		ids[i] = out[i].ID
	}
	if err := s.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "privacy.request", TargetIDs: ids}); err != nil {
		return nil, a.Problem("audit-unavailable")
	}
	return out, nil
}

// Due uses column-level privileges and the reconcile policy. The job never
// receives subject identifiers or request text.
func Due(ctx context.Context, pool *pgxpool.Pool, at time.Time) error {
	_, err := pool.Exec(ctx, `INSERT INTO privacy.outbox(id,name,unit_id,occurred_at,payload)
 SELECT uuidv7(),'privacy.request_due_soon',unit_id,$1,jsonb_build_object('unit_id',unit_id,'request_id',id,'due_at',due_at,'overdue',due_at<=$1)
 FROM privacy.subject_request WHERE status IN ('received','in_progress') AND due_at<=$1::timestamptz+interval '48 hours'
 ON CONFLICT DO NOTHING`, at)
	if err != nil {
		return fmt.Errorf("publish due reminders: %w", err)
	}
	return nil
}
