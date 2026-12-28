package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type Tickets struct {
	Console db.ConsolePool
	Audit   audit.Service
	Org     org.ConsoleTargets
	Clock   value.Clock
}

const ticketSelect = `SELECT id,foundation_id,unit_id,channel,category,reporter_role,summary,status,incident_id,received_at,
 responded_at,resolved_at,first_response_working_minutes,created_by,version,coalesce(page,'') FROM billing.support_ticket `

func scanTicket(row pgx.Row) (domain.SupportTicket, error) {
	var r domain.SupportTicket
	err := row.Scan(&r.ID, &r.FoundationID, &r.UnitID, &r.Channel, &r.Category, &r.ReporterRole, &r.Summary, &r.Status, &r.IncidentID, &r.ReceivedAt, &r.RespondedAt, &r.ResolvedAt, &r.FirstResponseWorkingMinutes, &r.CreatedBy, &r.Version, &r.Page)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, domain.ErrTicketMissing
	}
	if err != nil {
		return r, fmt.Errorf("read support ticket: %w", err)
	}
	return r, nil
}

func (s *Tickets) Get(ctx context.Context, id value.ID) (domain.SupportTicket, error) {
	var r domain.SupportTicket
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var err error
		r, err = scanTicket(tx.QueryRow(ctx, ticketSelect+"WHERE id=$1", id))
		return err
	})
	return r, err
}

func (s *Tickets) List(ctx context.Context, q application.TicketFilter) (domain.SupportTicketPage, error) {
	page := domain.SupportTicketPage{Items: []domain.SupportTicket{}}
	var foundation, at, id any
	if q.Foundation != (value.ID{}) {
		foundation = q.Foundation
	}
	if q.Cursor != "" {
		c, err := decodeTimeIDCursor(q.Cursor)
		if err != nil {
			return page, err
		}
		at, id = c.ts, c.id
	}
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, ticketSelect+`WHERE ($1::uuid IS NULL OR foundation_id=$1) AND ($2='' OR status=$2)
 AND ($3::timestamptz IS NULL OR received_at >= $3) AND ($4::timestamptz IS NULL OR received_at < $4)
 AND ($5::timestamptz IS NULL OR (received_at,id)<($5,$6))
 ORDER BY received_at DESC,id DESC LIMIT $7`, foundation, q.Status, q.From, q.Until, at, id, q.Limit+1)
		if err != nil {
			return fmt.Errorf("list support tickets: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(page.Items) == q.Limit {
				last := page.Items[q.Limit-1]
				page.NextCursor = encodeTimeIDCursor(last.ReceivedAt, last.ID)
				break
			}
			r, err := scanTicket(rows)
			if err != nil {
				return err
			}
			page.Items = append(page.Items, r)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate ticket page: %w", err)
		}
		return nil
	})
	return page, err
}

func (s *Tickets) target(ctx context.Context, tx pgx.Tx, r domain.SupportTicket) error {
	if s.Org == nil || s.Audit == nil {
		return db.ErrNoConsole
	}
	ok, err := s.Org.CheckTarget(ctx, tx, r.FoundationID, r.UnitID)
	if err != nil {
		return fmt.Errorf("validate ticket: %w", err)
	}
	if !ok {
		return domain.ErrTicketUnit
	}
	return nil
}

func (s *Tickets) Create(ctx context.Context, actor value.ID, key string, in domain.CreateSupportTicketRequest) (domain.SupportTicket, bool, error) {
	var r domain.SupportTicket
	var replay bool
	in.ReceivedAt = in.ReceivedAt.UTC()
	data, err := json.Marshal(in)
	if err != nil {
		return r, false, fmt.Errorf("encode support request: %w", err)
	}
	digest := sha256.Sum256(data)
	err = db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		if _, e := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "ticket:"+actor.String()+":"+key); e != nil {
			return fmt.Errorf("lock ticket key: %w", e)
		}
		now := s.Clock.Now()
		if _, e := tx.Exec(ctx, `DELETE FROM billing.console_idempotency WHERE actor=$1 AND key=$2 AND created_at <= $3::timestamptz - interval '7 days'`, actor, key, now); e != nil {
			return fmt.Errorf("expire ticket key: %w", e)
		}
		var old, body []byte
		e := tx.QueryRow(ctx, `SELECT request_sha,response FROM billing.console_idempotency WHERE actor=$1 AND key=$2`, actor, key).Scan(&old, &body)
		if e == nil {
			if !bytes.Equal(old, digest[:]) {
				return domain.ErrTicketKey
			}
			replay = true
			if err := json.Unmarshal(body, &r); err != nil {
				return fmt.Errorf("decode ticket replay: %w", err)
			}
			return nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return fmt.Errorf("read ticket key: %w", e)
		}
		if e = in.Validate(now); e != nil {
			return e
		}
		r = domain.SupportTicket{TicketContact: in.TicketContact, Channel: in.Channel, ID: value.NewID(), CreatedBy: actor, Status: "open", Version: 1}
		if e = s.target(ctx, tx, r); e != nil {
			return e
		}
		_, e = tx.Exec(ctx, `INSERT INTO billing.support_ticket(id,foundation_id,unit_id,channel,category,reporter_role,summary,incident_id,received_at,created_by,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, r.ID, r.FoundationID, r.UnitID, r.Channel, r.Category, r.ReporterRole, r.Summary, r.IncidentID, r.ReceivedAt, actor, now)
		if e != nil {
			return fmt.Errorf("save ticket: %w", e)
		}
		_, e = tx.Exec(ctx, `INSERT INTO billing.console_idempotency(actor,key,request_sha,resource_id,response,created_at) VALUES($1,$2,$3,$4,$5,$6)`, actor, key, digest[:], r.ID, r, now)
		if e != nil {
			return fmt.Errorf("save ticket key: %w", e)
		}
		return s.record(ctx, tx, r, actor, "create", now)
	})
	return r, replay, err
}

func (s *Tickets) Change(ctx context.Context, actor, id value.ID, version int32, c domain.TicketChange) (domain.SupportTicket, error) {
	var r domain.SupportTicket
	err := db.InConsoleTx(ctx, s.Console.Pool, func(tx pgx.Tx) error {
		var e error
		r, e = scanTicket(tx.QueryRow(ctx, ticketSelect+"WHERE id=$1 FOR UPDATE", id))
		if e != nil {
			return e
		}
		if r.Version != version {
			return domain.VersionConflictError{CurrentVersion: r.Version}
		}
		now := s.Clock.Now()
		if c.Since, e = waitingSince(ctx, tx, r); e != nil {
			return e
		}
		if e = r.Apply(c, now); e != nil {
			return e
		}
		if e = s.target(ctx, tx, r); e != nil {
			return e
		}
		if e = s.save(ctx, tx, r, actor, c, now); e != nil {
			return e
		}
		if r.Channel != domain.ChannelApp || c.Action != "resolve" {
			return nil
		}
		return s.tell(ctx, tx, r, actor, fmt.Sprintf("resolve-%d", r.Version), c.Resolution, now)
	})
	return r, err
}

func (s *Tickets) save(ctx context.Context, tx pgx.Tx, r domain.SupportTicket, actor value.ID, c domain.TicketChange, now time.Time) error {
	_, err := tx.Exec(ctx, `UPDATE billing.support_ticket SET unit_id=$2,category=$3,summary=$4,incident_id=$5,status=$6,
 responded_at=$7,resolved_at=$8,first_response_working_minutes=$9,version=$10,
 resolution=CASE WHEN $6='resolved' THEN $11 ELSE NULL END WHERE id=$1`, r.ID, r.UnitID, r.Category, r.Summary, r.IncidentID, r.Status, r.RespondedAt, r.ResolvedAt, r.FirstResponseWorkingMinutes, r.Version, c.Resolution)
	if err != nil {
		return fmt.Errorf("change support ticket: %w", err)
	}
	return s.record(ctx, tx, r, actor, c.Action, now)
}

func (s *Tickets) record(ctx context.Context, tx pgx.Tx, r domain.SupportTicket, actor value.ID, action string, now time.Time) error {
	_, err := tx.Exec(ctx, `INSERT INTO billing.support_transition(ticket_id,version,actor,action,occurred_at,responded_at,resolved_at)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, r.ID, r.Version, actor, action, now, r.RespondedAt, r.ResolvedAt)
	if err != nil {
		return fmt.Errorf("record ticket history: %w", err)
	}
	permission := "billing.support_ticket.update"
	if action == "create" {
		permission = "billing.support_ticket.create"
	}
	if err = s.Audit.Record(ctx, tx, audit.Entry{Action: permission, TargetType: "billing.support_ticket", TargetID: r.ID, Note: action}); err != nil {
		return fmt.Errorf("audit support ticket: %w", err)
	}
	return nil
}

func ExpireTicketKeys(ctx context.Context, pool db.ConsolePool, clock value.Clock) error {
	ctx = tenancy.WithConsole(ctx)
	return db.InConsoleTx(ctx, pool.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "DELETE FROM billing.console_idempotency WHERE created_at<=$1", clock.Now().Add(-7*24*time.Hour)); err != nil {
			return fmt.Errorf("expire ticket replay keys: %w", err)
		}
		return nil
	})
}
