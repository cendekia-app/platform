package postgres

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// Questions is the side of the school of the tickets that come from the app. Row security shows a person their own only.
type Questions struct {
	Pool  *pgxpool.Pool
	Audit audit.Service
}

var _ application.QuestionStore = (*Questions)(nil)

// inOwn runs fn in the caller's unit and tells the database who asks.
func (r *Questions) inOwn(ctx context.Context, what string, fn func(db.TenantTx, string) error) error {
	scope, _ := tenancy.From(ctx)
	return db.InTenantTx(ctx, r.Pool, what, func(tx db.TenantTx) error {
		if _, err := tx.Run(ctx, "name the person", "SELECT set_config('app.subject',$1,true)", scope.Subject); err != nil {
			return err
		}
		return fn(tx, scope.Subject)
	})
}

const questionColumns = `SELECT id,summary,coalesce(page,''),status,received_at FROM billing.support_ticket `

func scanQuestion(row pgx.CollectableRow) (domain.Question, error) {
	var q domain.Question
	err := row.Scan(&q.ID, &q.Subject, &q.Page, &q.Status, &q.AskedAt)
	return q, err //nolint:wrapcheck // The callers say what they were reading.
}

func scanSupportMessage(row pgx.CollectableRow) (domain.SupportMessage, error) {
	var m domain.SupportMessage
	err := row.Scan(&m.ID, &m.FromSchool, &m.Text, &m.SentAt)
	return m, err //nolint:wrapcheck // The callers say what they were reading.
}

// messagesOf reads the newest 200 messages of a ticket, oldest first. Both sides use it, each under its own policies.
const messagesOf = `SELECT id,from_school,body,sent_at FROM (SELECT id,from_school,body,sent_at FROM billing.support_message
 WHERE ticket_id=$1 ORDER BY sent_at DESC,id DESC LIMIT 200) m ORDER BY sent_at,id`

func (r *Questions) Mine(ctx context.Context) ([]domain.Question, error) {
	var out []domain.Question
	err := r.inOwn(ctx, "list questions", func(tx db.TenantTx, _ string) error {
		var err error
		out, err = db.List(ctx, tx, "list questions", questionColumns+"ORDER BY id DESC LIMIT 100", nil, scanQuestion)
		return err
	})
	return out, err
}

func (r *Questions) Get(ctx context.Context, id value.ID) (domain.Question, error) {
	var out domain.Question
	err := r.inOwn(ctx, "read question", func(tx db.TenantTx, _ string) error {
		found, err := db.List(ctx, tx, "read question", questionColumns+"WHERE id=$1", []any{id}, scanQuestion)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return domain.ErrTicketMissing
		}
		out = found[0]
		out.Messages, err = db.List(ctx, tx, "read messages", messagesOf, []any{id}, scanSupportMessage)
		return err
	})
	return out, err
}

// before takes the person's lock, so two requests at once cannot both pass the limits, and returns the ticket an earlier
// request with this key wrote to.
func before(ctx context.Context, tx db.TenantTx, account, key string, m domain.SupportMessage, asks bool) (value.ID, bool, error) {
	var ticket value.ID
	if _, err := tx.Run(ctx, "lock questions", "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "questions:"+account); err != nil {
		return ticket, false, err
	}
	var text string
	err := tx.QueryRow(ctx, "SELECT ticket_id,body FROM billing.support_message WHERE from_school AND submission_key=$1", key).Scan(&ticket, &text)
	switch {
	case err == nil && text != m.Text:
		return ticket, false, domain.ErrTicketKey
	case !errors.Is(err, pgx.ErrNoRows):
		return ticket, err == nil, db.Doing("find request key", err)
	}
	var lastHour, unsolved int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM billing.support_message WHERE from_school AND sent_at>$1),
 (SELECT count(*) FROM billing.support_ticket WHERE status<>'resolved')`, m.SentAt.Add(-time.Hour)).Scan(&lastHour, &unsolved); err != nil {
		return ticket, false, db.Doing("count questions", err)
	}
	return ticket, false, domain.MaySend(lastHour, unsolved, asks)
}

func (r *Questions) Ask(ctx context.Context, q domain.Question, key string) (value.ID, bool, error) {
	id, again := q.ID, false
	err := r.inOwn(ctx, "ask question", func(tx db.TenantTx, account string) error {
		first, found, err := before(ctx, tx, account, key, q.Messages[0], true)
		if found {
			id, again = first, true
		}
		if err != nil || found {
			return err
		}
		role := "other"
		if actor, _ := tenancy.ActorFrom(ctx); actor.Role != "" {
			role, _, _ = strings.Cut(actor.Role, ",")
		}
		if _, err := tx.Run(ctx, "save question", `INSERT INTO billing.support_ticket(id,foundation_id,unit_id,channel,category,reporter_role,summary,page,asked_by,received_at,created_by,created_at)
 VALUES($1,tenancy.current_foundation(),tenancy.current_unit(),'app','question',$2,$3,nullif($4,''),$5::uuid,$6,$5::uuid,$6)`, id, role, q.Subject, q.Page, account, q.AskedAt); err != nil {
			return err
		}
		return r.write(ctx, tx, account, id, key, q.Messages[0])
	})
	return id, again, err
}

func (r *Questions) Add(ctx context.Context, id value.ID, m domain.SupportMessage, key string) (again bool, err error) {
	err = r.inOwn(ctx, "add to question", func(tx db.TenantTx, account string) error {
		first, found, err := before(ctx, tx, account, key, m, false)
		if err != nil {
			return err
		}
		if found && first != id {
			return domain.ErrTicketKey
		}
		if again = found; again {
			return nil
		}
		// A solved question starts over: its next answer is a first response again.
		rows, err := tx.Run(ctx, "open question", `UPDATE billing.support_ticket SET status='open',version=version+1 WHERE id=$1 AND status<>'resolved'`, id)
		if err == nil && rows == 0 {
			rows, err = tx.Run(ctx, "open question again", `UPDATE billing.support_ticket SET status='open',version=version+1,responded_at=NULL,
 first_response_working_minutes=NULL,resolved_at=NULL,resolution=NULL WHERE id=$1`, id)
		}
		if err != nil {
			return err
		}
		if rows == 0 {
			return domain.ErrTicketMissing
		}
		return r.write(ctx, tx, account, id, key, m)
	})
	return again, err
}

func (r *Questions) write(ctx context.Context, tx db.TenantTx, account string, ticket value.ID, key string, m domain.SupportMessage) error {
	if _, err := tx.Run(ctx, "save message", `INSERT INTO billing.support_message(id,ticket_id,unit_id,from_school,account_id,body,submission_key,sent_at)
 VALUES($1,$2,tenancy.current_unit(),true,$3::uuid,$4,$5,$6)`, m.ID, ticket, account, m.Text, key, m.SentAt); err != nil {
		return err
	}
	return db.Doing("audit question", r.Audit.Record(ctx, tx.Tx, audit.Entry{Action: application.AskQuestions, TargetType: "billing.support_ticket", TargetID: ticket}))
}
