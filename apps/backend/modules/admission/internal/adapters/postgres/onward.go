package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Onward runs fn as the office of the pupil's school, or as a guardian of the one child in scope.
func (s Store) Onward(ctx context.Context, write bool, fn func(a.OnwardSession) error) error {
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
		return fmt.Errorf("onward transaction: %w", err)
	}
	return nil
}

// maxOnward is more than a school sends in two years.
const maxOnward = 1000

// Onwards leaves the unit to the policies, because staff and a guardian name it differently.
func (s session) Onwards(ctx context.Context, students ...value.ID) ([]d.Onward, error) {
	rows, err := s.tx.Query(ctx, `SELECT id,student_id,school_id,intake_id,submission_id,attempt,guardian_id,sent_by,request_key,sent_at FROM admission.onward
 WHERE cardinality($1::uuid[])=0 OR student_id=ANY($1) ORDER BY sent_at DESC,id LIMIT $2`, append([]value.ID{}, students...), maxOnward)
	if err != nil {
		return nil, failed("list onward", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Onward, error) {
		var o d.Onward
		err := row.Scan(&o.ID, &o.Student, &o.School, &o.Intake, &o.Submission, &o.Attempt, &o.Guardian, &o.By, &o.Key, &o.SentAt)
		return o, failed("scan onward", err)
	})
	return out, failed("list onward", err)
}

func (s session) AddOnward(ctx context.Context, o d.Onward) (bool, error) {
	unit := "tenancy.current_unit()"
	if o.Guardian != nil {
		unit = "tenancy.family_unit()"
	}
	tag, err := s.tx.Exec(ctx, `INSERT INTO admission.onward(unit_id,id,student_id,school_id,intake_id,submission_id,attempt,guardian_id,sent_by,request_key,sent_at)
 VALUES(`+unit+`,$1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT DO NOTHING`, o.ID, o.Student, o.School, o.Intake, o.Submission, o.Attempt, o.Guardian, o.By, o.Key, o.SentAt)
	return tag.RowsAffected() > 0, failed("add onward", err)
}

func (s session) CentralPage(ctx context.Context) (d.FoundationPage, error) {
	var p d.FoundationPage
	err := s.tx.QueryRow(ctx, `SELECT unit_id,address,name,published FROM admission.central_page WHERE unit_id=`+readable).Scan(&p.Office, &p.Address, &p.Name, &p.Published)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, failed("read central page", err)
}

func (s session) SaveCentralPage(ctx context.Context, p d.FoundationPage) error {
	err := s.exec(ctx, "save central page", `INSERT INTO admission.central_page(address,name,published) VALUES($1,$2,$3)
 ON CONFLICT (unit_id) DO UPDATE SET address=excluded.address,name=excluded.name,published=excluded.published`, p.Address, p.Name, p.Published)
	var taken *pgconn.PgError
	if errors.As(err, &taken) && taken.Code == "23505" {
		return d.ErrAddressTaken
	}
	return err
}

func (s session) SharedForms(ctx context.Context) ([]value.ID, error) {
	rows, err := s.tx.Query(ctx, `SELECT intake_id FROM admission.shared_form WHERE unit_id=tenancy.current_unit() ORDER BY shared_at DESC LIMIT 200`)
	if err != nil {
		return nil, failed("list shared forms", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	return out, failed("list shared forms", err)
}

func (s session) ShareForm(ctx context.Context, school, intake value.ID, by d.Person, shared bool) error {
	if !shared {
		return s.exec(ctx, "stop sharing form", `DELETE FROM admission.shared_form WHERE unit_id=tenancy.current_unit() AND intake_id=$1`, intake)
	}
	return s.exec(ctx, "share form", `INSERT INTO admission.shared_form(school_id,intake_id,shared_by,shared_staff,shared_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING`, school, intake, by.Account, by.Staff, by.At)
}

// Standings reads no name, phone or score of the other school (0057/BR-003).
func (s Store) Standings(ctx context.Context, submissions []value.ID) (map[value.ID]d.Standing, error) {
	out := make(map[value.ID]d.Standing, len(submissions))
	err := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT s.id,s.version,s.state,s.reason,s.erased_at IS NOT NULL,a.id,a.version,a.status,a.offer_until,a.reserve_place FROM admission.submission s
 LEFT JOIN admission.application a ON (a.unit_id,a.id)=(s.unit_id,s.application_id) WHERE s.unit_id=`+readable+` AND s.id=ANY($1)`, submissions).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var id value.ID
				var x d.Standing
				var application *value.ID
				var version *int32
				var status *d.Status
				var app d.Application
				if err := rows.Scan(&id, &x.Version, &x.Submission, &x.Reason, &x.Erased, &application, &version, &status, &app.OfferUntil, &app.ReservePlace); err != nil {
					return failed("scan standing", err)
				}
				if application != nil && version != nil && status != nil {
					app.ID, app.Version, app.Status = *application, *version, *status
					x.Application = &app
				}
				out[id] = x
			}
			return failed("read standings", rows.Err())
		})
	})
	return out, failed("read standings", err)
}

func (s Store) Inflow(ctx context.Context) (map[value.ID]d.Inflow, error) {
	out := map[value.ID]d.Inflow{}
	err := db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue(`SELECT intake_id,count(*) FILTER (WHERE state='waiting')::int,count(*) FILTER (WHERE from_unit_id IS NOT NULL AND state<>'withdrawn')::int
 FROM admission.submission WHERE unit_id=` + readable + ` GROUP BY intake_id`).Query(func(rows pgx.Rows) error {
			for rows.Next() {
				var id value.ID
				var x d.Inflow
				if err := rows.Scan(&id, &x.Waiting, &x.Own); err != nil {
					return failed("scan inflow", err)
				}
				out[id] = x
			}
			return failed("count inflow", rows.Err())
		})
	})
	return out, failed("count inflow", err)
}
