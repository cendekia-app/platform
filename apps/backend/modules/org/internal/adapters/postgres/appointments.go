package postgres

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type Officials struct {
	*Directory
	Audit interface {
		RecordOfficial(context.Context, pgx.Tx, string, value.ID, map[string]string, map[string]string) error
	}
	Verify interface {
		VerifyOfficial(context.Context, pgx.Tx, *value.ID, string, string, *value.ID) (bool, error)
	}
	Publish func(context.Context, pgx.Tx, value.ID, domain.Appointment) error
}

const appointmentsSQL = `WITH history AS (
 SELECT a.id,a.position,a.name,a.staff_id,coalesce(a.identifier_kind,''),coalesce(a.identifier,''),
 a.identifier_evidence_ref,a.effective_from,
 CASE WHEN a.status='active' THEN (SELECT min(b.effective_from)-1 FROM official_appointment b
 WHERE b.unit_id=a.unit_id AND b.position=a.position AND b.status='active' AND b.effective_from>a.effective_from) END AS ends,
 a.status,a.version,a.created_at FROM official_appointment a WHERE a.unit_id=$1)
 SELECT * FROM history `

func (d *Directory) Appointments(ctx context.Context, unit value.ID, position string, on *value.Date, cancelled bool) ([]domain.Appointment, error) {
	var out []domain.Appointment
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue(appointmentsSQL+`WHERE ($2='' OR position=$2) AND ($3 OR status='active')
 AND ($4::date IS NULL OR (status='active' AND effective_from<=$4 AND (ends IS NULL OR ends>=$4)))
 ORDER BY position,effective_from DESC,id`, unit, position, cancelled, on).Query(func(rows pgx.Rows) error {
			var err error
			out, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Appointment])
			if err != nil {
				return fmt.Errorf("scan history: %w", err)
			}
			return nil
		})
	})
	return out, err
}

func appointment(ctx context.Context, tx pgx.Tx, unit, id value.ID) (domain.Appointment, error) {
	rows, err := tx.Query(ctx, appointmentsSQL+"WHERE id=$2", unit, id)
	if err != nil {
		return domain.Appointment{}, fmt.Errorf("query appointment: %w", err)
	}
	a, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[domain.Appointment])
	if errors.Is(err, pgx.ErrNoRows) {
		err = domain.ErrMissingOfficial
	}
	return a, err
}

func (o Officials) Save(ctx context.Context, c domain.AppointmentChange) (domain.Appointment, error) {
	var result domain.Appointment
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || o.Audit == nil {
		return result, db.ErrNoUnit
	}
	err := pgx.BeginFunc(ctx, o.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		// Serialize changes even when a position has no appointment yet.
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('official:' || tenancy.current_unit()::text,0))"); err != nil {
			return fmt.Errorf("lock appointments: %w", err)
		}
		var err error
		if c.Key != "" {
			result, err = o.create(ctx, tx, scope.Unit, c)
		} else {
			result, err = o.edit(ctx, tx, scope.Unit, c)
		}
		return err
	})
	if err != nil {
		return domain.Appointment{}, fmt.Errorf("save appointment: %w", err)
	}
	return result, nil
}

func (o Officials) validate(ctx context.Context, tx pgx.Tx, a domain.Appointment) error {
	if strings.TrimSpace(a.Name) == "" || a.Start.IsZero() {
		return domain.ErrInvalidOfficial
	}
	if a.Kind == "nip" || a.Kind == "nuptk" {
		if a.Evidence == nil || a.Staff == nil {
			return domain.ErrInvalidOfficial
		}
	} else if a.Evidence != nil {
		return domain.ErrInvalidOfficial
	}
	if a.Staff == nil {
		return nil
	}
	if o.Verify == nil {
		return domain.ErrInvalidOfficial
	}
	ok, err := o.Verify.VerifyOfficial(ctx, tx, a.Staff, a.Kind, a.Number, a.Evidence)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrInvalidOfficial
	}
	return nil
}

func (o Officials) create(ctx context.Context, tx pgx.Tx, unit value.ID, c domain.AppointmentChange) (domain.Appointment, error) {
	var a domain.Appointment
	actor, ok := tenancy.SubjectFrom(ctx)
	if !ok || actor == "" || c.Name == nil || c.Start == nil {
		return a, domain.ErrInvalidOfficial
	}
	key := sha256.Sum256([]byte(actor + "\x00" + c.Key))
	data, err := json.Marshal(c)
	if err != nil {
		return a, fmt.Errorf("encode submission: %w", err)
	}
	digest := sha256.Sum256(data)
	var same bool
	err = tx.QueryRow(ctx, "SELECT id,request_digest=$2 FROM official_appointment WHERE unit_id=tenancy.current_unit() AND submission_digest=$1", key[:], digest[:]).Scan(&a.ID, &same)
	if err == nil {
		if !same {
			return a, domain.ErrReplay
		}
		return appointment(ctx, tx, unit, a.ID)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return a, fmt.Errorf("check prior submission: %w", err)
	}
	a = domain.Appointment{ID: value.NewID(), Position: c.Position, Name: *c.Name, Start: *c.Start, Staff: c.Staff, Kind: c.Kind, Number: c.Number, Evidence: c.Evidence}
	if err := o.validate(ctx, tx, a); err != nil {
		return a, err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO official_appointment(id,position,name,effective_from,staff_id,identifier_kind,identifier,identifier_evidence_ref,submission_digest,request_digest)
 SELECT $1,$2,$3,$4,$5,nullif($6,''),nullif($7,''),$8,$9,$10
 WHERE NOT EXISTS(SELECT FROM official_appointment WHERE unit_id=tenancy.current_unit() AND position=$2 AND status='active' AND effective_from >= $4)`,
		a.ID, a.Position, a.Name, a.Start, a.Staff, a.Kind, a.Number, a.Evidence, key[:], digest[:])
	if err != nil {
		return a, fmt.Errorf("insert appointment: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return a, domain.ErrOrder
	}
	if err := o.Publish(ctx, tx, unit, a); err != nil {
		return a, err
	}
	return o.finish(ctx, tx, unit, a.ID, "create", nil)
}

func (o Officials) edit(ctx context.Context, tx pgx.Tx, unit value.ID, c domain.AppointmentChange) (domain.Appointment, error) {
	old, err := appointment(ctx, tx, unit, c.ID)
	if err != nil {
		return old, err
	}
	a, err := old.Change(c, value.DayOf(o.Clock.Now()))
	if err != nil {
		return old, err
	}
	if c.Evidence != nil && !c.SetIdentifier {
		return old, domain.ErrInvalidOfficial
	}
	if c.SetIdentifier || c.Name != nil && strings.TrimSpace(*c.Name) == "" {
		if err := o.validate(ctx, tx, a); err != nil {
			return old, err
		}
	}
	if a.Start != old.Start {
		var invalid bool
		err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM official_appointment WHERE unit_id=tenancy.current_unit() AND position=$1 AND status='active' AND id<>$2 AND effective_from>=least($3::date,$4::date))`, a.Position, a.ID, old.Start, a.Start).Scan(&invalid)
		if err != nil {
			return old, fmt.Errorf("check dates: %w", err)
		}
		if invalid {
			return old, domain.ErrOrder
		}
	}
	_, err = tx.Exec(ctx, `UPDATE official_appointment SET name=$2,effective_from=$3,identifier_kind=nullif($4,''),identifier=nullif($5,''),identifier_evidence_ref=$6,status=$7,version=version+1 WHERE id=$1`, a.ID, a.Name, a.Start, a.Kind, a.Number, a.Evidence, a.Status)
	if err != nil {
		return old, fmt.Errorf("update appointment: %w", err)
	}
	action := "update"
	if c.Cancel {
		action = "cancel"
	}
	return o.finish(ctx, tx, unit, a.ID, action, old.Fields())
}

func (o Officials) finish(ctx context.Context, tx pgx.Tx, unit, id value.ID, action string, before map[string]string) (domain.Appointment, error) {
	a, err := appointment(ctx, tx, unit, id)
	if err != nil {
		return a, err
	}
	return a, o.Audit.RecordOfficial(ctx, tx, "org.official."+action, id, before, a.Fields())
}
