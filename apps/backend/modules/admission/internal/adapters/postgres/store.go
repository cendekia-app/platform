// Package postgres keeps waves, applications and decisions under the caller's tenant scope.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// phonePurpose binds a sealed phone number to the application it belongs to.
const phonePurpose = "admission.phone"

// Trail records a write in the caller's transaction.
type Trail interface {
	Record(context.Context, pgx.Tx, audit.Entry) error
}

type Store struct {
	Pool   *pgxpool.Pool
	Audit  Trail
	People people.Admissions
}

type session struct {
	Store
	tx pgx.Tx
}

func (s Store) Within(ctx context.Context, write bool, fn func(a.Session) error) error {
	if s.People == nil || write && s.Audit == nil {
		return d.ErrUnavailable
	}
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(session{s, tx})
	})
	if err != nil {
		return fmt.Errorf("admission transaction: %w", err)
	}
	return nil
}

func failed(what string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return d.ErrNotFound
	}
	return fmt.Errorf("%s: %w", what, err)
}

// readable names the caller's unit in a read, where tenancy.current_unit() is NULL for a read-only scope.
const readable = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

// An offer whose last day passed holds no seat, whatever its stored status says.
const intakes = `SELECT i.id,i.name,i.school_year_id,i.school_year_name,i.grade_level_id,i.grade_level_name,i.first_grade,i.untested,i.steps,i.step_weights,i.opens_on,i.ends_on,i.seats,
 i.ranking,i.audience,i.documents,i.later_documents,i.track,i.form,i.language,i.information,i.status,i.version,i.made_by,i.made_staff,i.made_at,i.opened_by,i.opened_staff,i.opened_at,i.closed_by,i.closed_staff,i.closed_at,
 EXISTS (SELECT FROM admission.selection s WHERE (s.unit_id,s.intake_id)=(i.unit_id,i.id) AND s.status='waiting'),
 c.registered,c.ready,c.offered,c.reserve,c.accepted,c.enrolled,c.expired,c.withdrawn,c.declined
 FROM admission.intake i CROSS JOIN LATERAL (SELECT
  count(*) FILTER (WHERE a.status='registered')::int registered,
  count(*) FILTER (WHERE a.status='registered' AND a.erased_at IS NULL AND a.documents_seen@>i.documents AND a.steps_settled@>i.steps AND (i.ranking<>'score' OR a.score IS NOT NULL))::int ready,
  count(*) FILTER (WHERE a.status='offered' AND a.offer_until>=$1)::int offered,
  count(*) FILTER (WHERE a.status='reserve')::int reserve,
  count(*) FILTER (WHERE a.status='accepted')::int accepted,
  count(*) FILTER (WHERE a.status='enrolled')::int enrolled,
  count(*) FILTER (WHERE a.status='offered' AND a.offer_until<$1)::int expired,
  count(*) FILTER (WHERE a.status='withdrawn')::int withdrawn,
  count(*) FILTER (WHERE a.status='declined')::int declined
  FROM admission.application a WHERE (a.unit_id,a.intake_id)=(i.unit_id,i.id)) c
 WHERE i.unit_id=` + readable + ` AND ($2::uuid IS NULL OR i.id=$2) ORDER BY i.id DESC LIMIT 200`

func person(account, staff *value.ID, at *time.Time) *d.Person {
	if account == nil || staff == nil || at == nil {
		return nil
	}
	return &d.Person{Account: *account, Staff: *staff, At: *at}
}

func scanIntake(row pgx.CollectableRow) (d.Intake, error) {
	var i d.Intake
	var openedBy, openedStaff, closedBy, closedStaff *value.ID
	var openedAt, closedAt *time.Time
	var kinds []string
	var weights []int32
	c := &i.Counts
	err := row.Scan(&i.ID, &i.Name, &i.Year.ID, &i.Year.Name, &i.Year.Grade, &i.Year.GradeName, &i.Year.FirstGrade, &i.Year.Untested, &kinds, &weights, &i.OpensOn, &i.EndsOn, &i.Seats,
		&i.Order, &i.Audience, &i.Documents, &i.LaterDocuments, &i.Track, &i.Form, &i.Language, &i.Information, &i.Status, &i.Version, &i.Made.Account, &i.Made.Staff, &i.Made.At, &openedBy, &openedStaff, &openedAt, &closedBy, &closedStaff, &closedAt,
		&i.WaitingSelection, &c.Registered, &c.Ready, &c.Offered, &c.Reserve, &c.Accepted, &c.Enrolled, &c.Expired, &c.Withdrawn, &c.Declined)
	i.Steps = stepsOf(kinds, weights)
	i.Opened, i.Closed = person(openedBy, openedStaff, openedAt), person(closedBy, closedStaff, closedAt)
	return i, failed("scan intake", err)
}

func optional(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

func (s session) Intakes(ctx context.Context, id value.ID, today value.Date) ([]d.Intake, error) {
	rows, err := s.tx.Query(ctx, intakes, today, optional(id))
	if err != nil {
		return nil, failed("list intakes", err)
	}
	out, err := pgx.CollectRows(rows, scanIntake)
	if err != nil || id == (value.ID{}) || len(out) == 0 {
		return out, failed("list intakes", err)
	}
	out[0].Moves, err = s.seatMoves(ctx, id)
	return out, err
}

func (s session) Hold(ctx context.Context, id value.ID, today value.Date) (d.Intake, error) {
	var held value.ID
	if err := s.tx.QueryRow(ctx, `SELECT id FROM admission.intake WHERE unit_id=tenancy.current_unit() AND id=$1 FOR UPDATE`, id).Scan(&held); err != nil {
		return d.Intake{}, failed("hold intake", err)
	}
	rows, err := s.Intakes(ctx, id, today)
	if err != nil {
		return d.Intake{}, err
	}
	if len(rows) == 0 {
		return d.Intake{}, d.ErrNotFound
	}
	return rows[0], nil
}

func (s session) Replay(ctx context.Context, table string, account value.ID, key, hash string) (*value.ID, error) {
	column := "request_by"
	if table == "application" {
		column = "made_by"
	}
	// Two retries at once wait for each other here, so the second one finds what the first one made.
	if _, err := s.tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text||$1||$2::text||$3,0))`, table, account, key); err != nil {
		return nil, failed("hold request", err)
	}
	var id value.ID
	var stored string
	err := s.tx.QueryRow(ctx, `SELECT id,fingerprint FROM admission.`+table+` WHERE unit_id=tenancy.current_unit() AND `+column+`=$1 AND request_key=$2`, account, key).Scan(&id, &stored)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, failed("read request", err)
	}
	if stored != hash {
		return nil, d.ErrReused
	}
	return &id, nil
}

func (s session) exec(ctx context.Context, what, query string, args ...any) error {
	_, err := s.tx.Exec(ctx, query, args...)
	return failed(what, err)
}

func (s session) AddIntake(ctx context.Context, i d.Intake, key, hash string) error {
	kinds, weights := stepColumns(i.Steps)
	return s.exec(ctx, "add intake", `INSERT INTO admission.intake(id,name,school_year_id,school_year_name,grade_level_id,grade_level_name,first_grade,opens_on,ends_on,seats,ranking,documents,
 made_by,made_staff,made_at,request_by,request_key,fingerprint,audience,later_documents,track,form,language,information,untested,steps,step_weights) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$13,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26)`,
		i.ID, i.Name, i.Year.ID, i.Year.Name, i.Year.Grade, i.Year.GradeName, i.Year.FirstGrade, i.OpensOn, i.EndsOn, i.Seats, i.Order, i.Documents,
		i.Made.Account, i.Made.Staff, i.Made.At, key, hash, i.Audience, i.LaterDocuments, i.Track, i.Form, i.Language, i.Information, i.Year.Untested, kinds, weights)
}

func parts(p *d.Person) (account, staff *value.ID, at *time.Time) {
	if p == nil {
		return nil, nil, nil
	}
	return &p.Account, &p.Staff, &p.At
}

func (s session) SaveIntake(ctx context.Context, i d.Intake) error {
	openedBy, openedStaff, openedAt := parts(i.Opened)
	closedBy, closedStaff, closedAt := parts(i.Closed)
	kinds, weights := stepColumns(i.Steps)
	return s.exec(ctx, "save intake", `UPDATE admission.intake SET name=$2,school_year_id=$3,school_year_name=$4,grade_level_id=$5,grade_level_name=$6,first_grade=$7,opens_on=$8,ends_on=$9,
 seats=$10,ranking=$11,documents=$12,status=$13,made_by=$14,made_staff=$15,made_at=$16,opened_by=$17,opened_staff=$18,opened_at=$19,closed_by=$20,closed_staff=$21,closed_at=$22,audience=$23,later_documents=$24,track=$25,form=$26,language=$27,information=$28,untested=$29,steps=$30,step_weights=$31,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1`,
		i.ID, i.Name, i.Year.ID, i.Year.Name, i.Year.Grade, i.Year.GradeName, i.Year.FirstGrade, i.OpensOn, i.EndsOn, i.Seats, i.Order, i.Documents, i.Status,
		i.Made.Account, i.Made.Staff, i.Made.At, openedBy, openedStaff, openedAt, closedBy, closedStaff, closedAt, i.Audience, i.LaterDocuments, i.Track, i.Form, i.Language, i.Information, i.Year.Untested, kinds, weights)
}

func (s session) Record(ctx context.Context, c a.Change) error {
	e := audit.Entry{Action: c.Action, TargetType: c.Target, TargetID: c.ID}
	for _, field := range slices.Sorted(maps.Keys(c.Fields)) {
		v, err := json.Marshal(c.Fields[field])
		if err != nil {
			return fmt.Errorf("audit admission: %w", err)
		}
		e.Changes = append(e.Changes, audit.Change{Field: field, New: v})
	}
	return failed("audit admission", s.Audit.Record(ctx, s.tx, e))
}

func (s session) Enrol(ctx context.Context, i d.Intake, app d.Application, confirmed bool) (value.ID, *a.Refusal, error) {
	scope, _ := tenancy.From(ctx)
	by, err := value.ParseID(scope.Subject)
	if err != nil {
		return value.ID{}, nil, d.ErrUnavailable
	}
	in := people.Applicant{
		Name: app.Child.Name, Gender: app.Child.Gender, BirthDate: app.Child.BirthDate, BirthPlace: app.Child.BirthPlace, NISN: app.Child.NISN,
		Guardian: app.Guardian.Name, Relationship: app.Guardian.Relationship, Phone: app.Guardian.Phone, Confirmed: confirmed, By: by,
	}
	if !i.Year.FirstGrade {
		in.PreviousSchool = app.Child.From
	}
	answers, err := s.Answers(ctx, app.Owner())
	if err != nil {
		return value.ID{}, nil, err
	}
	in.Biodata = biodataOf(app, answers)
	student, refusal, err := s.People.Admit(ctx, s.tx, in)
	if refusal != nil {
		return value.ID{}, &a.Refusal{Code: refusal.Code, Message: refusal.Message}, nil
	}
	return student, nil, failed("enrol application", err)
}

// biodataOf picks the parts that people keeps (0059/FR-021). The rest stays with the application.
func biodataOf(app d.Application, answers []d.Answers) map[string]map[string]string {
	out := map[string]map[string]string{}
	for _, p := range people.BiodataParts() {
		if i := slices.IndexFunc(answers, func(x d.Answers) bool { return x.Part == p.Key }); i >= 0 {
			out[p.Key] = answers[i].Values
		}
	}
	// The first step of the form asks for the name of the previous school.
	if app.Child.From != "" {
		if out["previous_school"] == nil {
			out["previous_school"] = map[string]string{}
		}
		out["previous_school"]["name"] = app.Child.From
	}
	return out
}
