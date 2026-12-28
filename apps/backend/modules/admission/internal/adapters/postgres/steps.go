package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// notePurpose binds a sealed note to its result.
const notePurpose = "admission.step_note"

const sittingColumns = `x.id,x.intake_id,x.step,x.day,x.starts_at,x.ends_at,x.place,x.room,x.taken,x.family_picks`

func sittingTargets(s *d.Sitting) []any {
	return []any{&s.ID, &s.Intake, &s.Step, &s.Day, &s.Starts, &s.Ends, &s.Place, &s.Room, &s.Taken, &s.FamilyPicks}
}

func scanSitting(row pgx.CollectableRow) (d.Sitting, error) {
	var s d.Sitting
	return s, failed("scan session", row.Scan(append(sittingTargets(&s), &s.Examiner, &s.Version)...))
}

func (s session) Sittings(ctx context.Context, f a.SittingFilter) ([]d.Sitting, error) {
	var from *value.Date
	if !f.From.IsZero() {
		from = &f.From
	}
	rows, err := s.tx.Query(ctx, `SELECT `+sittingColumns+`,x.examiner_staff,x.version FROM admission.session x WHERE x.unit_id=`+readable+`
 AND ($1::uuid IS NULL OR x.intake_id=$1) AND ($2::uuid IS NULL OR x.id=$2) AND ($3::uuid IS NULL OR x.examiner_staff=$3) AND ($4::date IS NULL OR x.day>=$4)
 ORDER BY x.day,x.starts_at,x.id`, optional(f.Intake), optional(f.ID), optional(f.Examiner), from)
	if err != nil {
		return nil, failed("list sessions", err)
	}
	out, err := pgx.CollectRows(rows, scanSitting)
	return out, failed("list sessions", err)
}

func (s session) AddSitting(ctx context.Context, x d.Sitting, account value.ID, key, hash string) error {
	return s.exec(ctx, "add session", `INSERT INTO admission.session(id,intake_id,step,day,starts_at,ends_at,place,room,family_picks,examiner_staff,request_by,request_key,fingerprint)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`, x.ID, x.Intake, x.Step, x.Day, x.Starts, x.Ends, x.Place, x.Room, x.FamilyPicks, x.Examiner, account, key, hash)
}

func (s session) SaveSitting(ctx context.Context, x d.Sitting) error {
	return s.exec(ctx, "save session", `UPDATE admission.session SET day=$2,starts_at=$3,ends_at=$4,place=$5,room=$6,family_picks=$7,examiner_staff=$8,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1`, x.ID, x.Day, x.Starts, x.Ends, x.Place, x.Room, x.FamilyPicks, x.Examiner)
}

func (s session) RemoveSitting(ctx context.Context, id value.ID) error {
	tag, err := s.tx.Exec(ctx, `DELETE FROM admission.session WHERE unit_id=tenancy.current_unit() AND id=$1 AND taken=0`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return d.ErrSessionUsed
	}
	return failed("remove session", err)
}

func (s session) Placed(ctx context.Context, sittings []value.ID) ([]a.Placed, error) {
	rows, err := s.tx.Query(ctx, `SELECT t.session_id,t.application_id,p.number,coalesce(p.child_name,'') FROM admission.session_seat t
 JOIN admission.application p ON (p.unit_id,p.id)=(t.unit_id,t.application_id) WHERE t.unit_id=`+readable+` AND t.session_id=ANY($1) ORDER BY p.number`, sittings)
	if err != nil {
		return nil, failed("list places", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.Placed, error) {
		var p a.Placed
		return p, failed("scan place", row.Scan(&p.Sitting, &p.Application, &p.Number, &p.Name))
	})
	if err != nil {
		return nil, failed("list places", err)
	}
	results, err := s.results(ctx, `EXISTS (SELECT FROM admission.session_seat t WHERE (t.unit_id,t.application_id,t.step)=(r.unit_id,r.application_id,r.step) AND t.session_id=ANY($1))`, sittings)
	if err != nil {
		return nil, err
	}
	steps := make(map[value.ID]d.StepKind, len(sittings))
	list, err := s.tx.Query(ctx, `SELECT id,step FROM admission.session WHERE unit_id=`+readable+` AND id=ANY($1)`, sittings)
	if err != nil {
		return nil, failed("list steps", err)
	}
	var id value.ID
	var step d.StepKind
	if _, err := pgx.ForEachRow(list, []any{&id, &step}, func() error { steps[id] = step; return nil }); err != nil {
		return nil, failed("list steps", err)
	}
	for n := range out {
		for i := range results {
			if results[i].Application == out[n].Application && results[i].Step == steps[out[n].Sitting] {
				out[n].Result = &results[i]
			}
		}
	}
	return out, nil
}

// results reads live results with their notes opened. where names what $1 limits them to.
func (s session) results(ctx context.Context, where string, arg any) ([]d.Result, error) {
	type kept struct {
		d.Result
		sealed  []byte
		version *int16
	}
	rows, err := s.tx.Query(ctx, `SELECT r.id,r.application_id,r.step,r.outcome,r.mark,r.verdict,r.note_ciphertext,r.note_key_version,r.recorded_by,r.recorded_staff,r.recorded_at
 FROM admission.step_result r WHERE r.unit_id=`+readable+` AND r.voided_at IS NULL AND `+where+` ORDER BY r.recorded_at,r.id`, arg)
	if err != nil {
		return nil, failed("read results", err)
	}
	found, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (kept, error) {
		var r kept
		return r, failed("scan result", row.Scan(&r.ID, &r.Application, &r.Step, &r.Outcome, &r.Mark, &r.Verdict, &r.sealed, &r.version, &r.By.Account, &r.By.Staff, &r.By.At))
	})
	if err != nil {
		return nil, failed("read results", err)
	}
	out := make([]d.Result, len(found))
	for n, r := range found {
		out[n] = r.Result
		if r.version != nil {
			if out[n].Note, err = openNote(ctx, s.People, r.ID, r.sealed, *r.version); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

func openNote(ctx context.Context, vault people.Admissions, result value.ID, sealed []byte, version int16) (string, error) {
	note, err := vault.OpenText(ctx, notePurpose, result, sealed, version)
	return note, failed("open note", err)
}

// progress reads where one application sits and what was recorded.
func (s session) progress(ctx context.Context, x *d.Application) error {
	rows, err := s.tx.Query(ctx, `SELECT `+sittingColumns+`,x.examiner_staff,x.version FROM admission.session_seat t JOIN admission.session x ON (x.unit_id,x.id)=(t.unit_id,t.session_id)
 WHERE t.unit_id=`+readable+` AND t.application_id=$1 ORDER BY x.day,x.starts_at`, x.ID)
	if err != nil {
		return failed("read places", err)
	}
	if x.Sittings, err = pgx.CollectRows(rows, scanSitting); err != nil {
		return failed("read places", err)
	}
	x.Results, err = s.results(ctx, `r.application_id=$1`, x.ID)
	return err
}

func (s session) Seat(ctx context.Context, application value.ID, step d.StepKind, to *value.ID) error {
	if err := s.exec(ctx, "leave session", `WITH gone AS (DELETE FROM admission.session_seat WHERE unit_id=tenancy.current_unit() AND application_id=$1 AND step=$2 RETURNING unit_id,session_id)
 UPDATE admission.session x SET taken=taken-1,version=version+1 FROM gone WHERE (x.unit_id,x.id)=(gone.unit_id,gone.session_id)`, application, step); err != nil || to == nil {
		return err
	}
	_, err := s.tx.Exec(ctx, `UPDATE admission.session SET taken=taken+1,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, *to)
	var broken *pgconn.PgError
	if errors.As(err, &broken) && broken.ConstraintName == "session_room_left" {
		return d.ErrSessionFull
	}
	if err != nil {
		return failed("take a place", err)
	}
	return s.exec(ctx, "sit in session", `INSERT INTO admission.session_seat(application_id,step,session_id) VALUES($1,$2,$3)`, application, step, *to)
}

func (s session) AddResult(ctx context.Context, r d.Result) error {
	var sealed []byte
	var version *int16
	if r.Note != "" {
		text, v, err := s.People.SealText(ctx, notePurpose, r.ID, r.Note)
		if err != nil {
			return failed("seal note", err)
		}
		sealed, version = text, &v
	}
	return s.exec(ctx, "add result", `INSERT INTO admission.step_result(id,application_id,step,outcome,mark,verdict,note_ciphertext,note_key_version,recorded_by,recorded_staff,recorded_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, r.ID, r.Application, r.Step, r.Outcome, r.Mark, r.Verdict, sealed, version, r.By.Account, r.By.Staff, r.By.At)
}

func (s session) VoidResult(ctx context.Context, id value.ID, by d.Person) error {
	return s.exec(ctx, "void result", `UPDATE admission.step_result SET voided_by=$2,voided_staff=$3,voided_at=$4 WHERE unit_id=tenancy.current_unit() AND id=$1 AND voided_at IS NULL`, id, by.Account, by.Staff, by.At)
}

func (s session) SaveProgress(ctx context.Context, x d.Application) error {
	return s.exec(ctx, "save progress", `UPDATE admission.application SET steps_settled=$2,score=$3,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, x.ID, x.Settled, x.Score)
}

// stepColumns splits the steps of a wave into its two columns.
func stepColumns(steps []d.Step) (kinds []string, weights []int32) {
	kinds, weights = make([]string, len(steps)), make([]int32, len(steps))
	for n, s := range steps {
		kinds[n], weights[n] = string(s.Kind), s.Weight
	}
	return kinds, weights
}

func stepsOf(kinds []string, weights []int32) []d.Step {
	out := make([]d.Step, len(kinds))
	for n, k := range kinds {
		out[n].Kind = d.StepKind(k)
		if n < len(weights) {
			out[n].Weight = weights[n]
		}
	}
	return out
}

// ownSittings reads what a family may see: the sessions families pick, and the ones their child sits in.
func ownSittings(ctx context.Context, tx pgx.Tx) (all, taken []d.Sitting, err error) {
	rows, err := tx.Query(ctx, `SELECT `+sittingColumns+`,EXISTS (SELECT FROM admission.session_seat t WHERE t.session_id=x.id) FROM admission.session x ORDER BY x.day,x.starts_at,x.id`)
	if err != nil {
		return nil, nil, failed("read own sessions", err)
	}
	var s d.Sitting
	var mine bool
	_, err = pgx.ForEachRow(rows, append(sittingTargets(&s), &mine), func() error {
		all = append(all, s)
		if mine {
			taken = append(taken, s)
		}
		return nil
	})
	return all, taken, failed("read own sessions", err)
}
