package postgres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// An erased application has no details, only its number, dates and outcome.
const applications = `SELECT a.id,a.intake_id,a.number,a.status,coalesce(a.child_name,''),coalesce(a.gender,''),a.birth_date,coalesce(a.birth_place,''),coalesce(a.nisn,''),
 coalesce(a.previous_school,''),coalesce(a.guardian_name,''),coalesce(a.relationship,''),a.consent_at,a.documents_seen,a.steps_settled,a.score,a.reserve_place,a.offer_until,a.decided_on,a.student_id,a.version,
 a.made_by,a.made_staff,a.made_at,a.applied_at,a.erased_at IS NOT NULL,
 (SELECT s.id FROM admission.submission s WHERE (s.unit_id,s.application_id)=(a.unit_id,a.id)) FROM admission.application a WHERE a.unit_id=` + readable

func scanApplication(row pgx.CollectableRow) (d.Application, error) {
	var x d.Application
	var born *value.Date
	err := row.Scan(&x.ID, &x.Intake, &x.Number, &x.Status, &x.Child.Name, &x.Child.Gender, &born, &x.Child.BirthPlace, &x.Child.NISN,
		&x.Child.From, &x.Guardian.Name, &x.Guardian.Relationship, &x.ConsentAt, &x.Seen, &x.Settled, &x.Score, &x.ReservePlace, &x.OfferUntil, &x.DecidedOn, &x.Student, &x.Version,
		&x.Made.Account, &x.Made.Staff, &x.Made.At, &x.Applied, &x.Erased, &x.Submission)
	if born != nil {
		x.Child.BirthDate = *born
	}
	return x, failed("scan application", err)
}

func (s session) Applications(ctx context.Context, f a.Filter) ([]d.Application, error) {
	status := make([]string, len(f.Status))
	for n, v := range f.Status {
		status[n] = string(v)
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(d.NameKey(f.Query))
	rows, err := s.tx.Query(ctx, applications+` AND a.intake_id=$1 AND a.number>$2
 AND (cardinality($3::text[])=0 OR (CASE WHEN a.status='offered' AND a.offer_until<$4 THEN 'expired' ELSE a.status END)=ANY($3))
 AND ($5='' OR a.name_key LIKE '%'||$5||'%' OR a.number::text=$5) ORDER BY a.number LIMIT $6`, f.Intake, f.After, status, f.Today, escaped, f.Limit)
	if err != nil {
		return nil, failed("list applications", err)
	}
	out, err := pgx.CollectRows(rows, scanApplication)
	return out, failed("list applications", err)
}

func (s session) Application(ctx context.Context, id value.ID) (d.Application, error) {
	rows, err := s.tx.Query(ctx, applications+` AND a.id=$1`, id)
	if err != nil {
		return d.Application{}, failed("read application", err)
	}
	x, err := pgx.CollectExactlyOneRow(rows, scanApplication)
	if err != nil {
		return x, failed("read application", err)
	}
	if !x.Erased {
		if x.Guardian.Phone, err = s.phone(ctx, id); err != nil {
			return x, err
		}
	}
	rows, err = s.tx.Query(ctx, `SELECT from_status,to_status,actor_id,actor_staff,reason,at FROM admission.application_event WHERE unit_id=`+readable+` AND application_id=$1 ORDER BY id`, id)
	if err != nil {
		return x, failed("read application history", err)
	}
	if x.History, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Event, error) {
		var e d.Event
		var account, staff *value.ID // nil when the family did it
		err := row.Scan(&e.From, &e.To, &account, &staff, &e.Reason, &e.By.At)
		if account != nil && staff != nil {
			e.By.Account, e.By.Staff = *account, *staff
		}
		return e, failed("scan application history", err)
	}); err != nil {
		return x, failed("read application history", err)
	}
	return x, s.progress(ctx, &x)
}

func (s session) phone(ctx context.Context, id value.ID) (string, error) {
	var sealed []byte
	var version int16
	if err := s.tx.QueryRow(ctx, `SELECT phone_ciphertext,phone_key_version FROM admission.application WHERE unit_id=`+readable+` AND id=$1`, id).Scan(&sealed, &version); err != nil {
		return "", failed("read phone", err)
	}
	return openPhoneOf(ctx, s.People, id, sealed, version)
}

func openPhoneOf(ctx context.Context, vault people.Admissions, record value.ID, sealed []byte, version int16) (string, error) {
	plain, err := vault.OpenText(ctx, phonePurpose, record, sealed, version)
	return plain, failed("open phone", err)
}

// Known holds the child's year first, so that two desks cannot register the same child in two waves at once.
func (s session) Known(ctx context.Context, i d.Intake, x d.Application, today value.Date) (bool, error) {
	if err := s.exec(ctx, "hold children", `SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text||'admission.child'||$1::text,0))`, i.Year.ID); err != nil {
		return false, err
	}
	var known bool
	err := s.tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM admission.application WHERE unit_id=tenancy.current_unit() AND school_year_id=$1 AND name_key=$2 AND birth_date=$3 AND id<>$4
 AND status NOT IN ('declined','withdrawn') AND NOT (status='offered' AND offer_until<$5))`, i.Year.ID, d.NameKey(x.Child.Name), x.Child.BirthDate, x.ID, today).Scan(&known)
	return known, failed("find child", err)
}

func empty(v string) *string {
	if v == "" {
		return nil
	}
	return &v
}

func (s session) AddApplication(ctx context.Context, i d.Intake, x *d.Application, key, hash string) error {
	sealed, version, err := s.People.SealText(ctx, phonePurpose, x.ID, x.Guardian.Phone)
	if err != nil {
		return failed("seal phone", err)
	}
	if err := s.tx.QueryRow(ctx, `UPDATE admission.intake SET last_number=last_number+1 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING last_number`, i.ID).Scan(&x.Number); err != nil {
		return failed("number application", err)
	}
	return s.exec(ctx, "add application", `INSERT INTO admission.application(id,intake_id,school_year_id,number,child_name,name_key,gender,birth_date,birth_place,nisn,previous_school,
 guardian_name,relationship,phone_ciphertext,phone_key_version,consent_at,documents_seen,score,made_by,made_staff,made_at,request_key,fingerprint,applied_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24)`,
		x.ID, i.ID, i.Year.ID, x.Number, x.Child.Name, d.NameKey(x.Child.Name), x.Child.Gender, x.Child.BirthDate, empty(x.Child.BirthPlace), empty(x.Child.NISN), empty(x.Child.From),
		x.Guardian.Name, x.Guardian.Relationship, sealed, version, x.ConsentAt, x.Seen, x.Score, x.Made.Account, x.Made.Staff, x.Made.At, key, hash, x.Applied)
}

func (s session) SaveApplication(ctx context.Context, x d.Application) error {
	sealed, version, err := s.People.SealText(ctx, phonePurpose, x.ID, x.Guardian.Phone)
	if err != nil {
		return failed("seal phone", err)
	}
	return s.exec(ctx, "save application", `UPDATE admission.application SET child_name=$2,name_key=$3,gender=$4,birth_date=$5,birth_place=$6,nisn=$7,previous_school=$8,
 guardian_name=$9,relationship=$10,phone_ciphertext=$11,phone_key_version=$12,documents_seen=$13,score=$14,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`,
		x.ID, x.Child.Name, d.NameKey(x.Child.Name), x.Child.Gender, x.Child.BirthDate, empty(x.Child.BirthPlace), empty(x.Child.NISN), empty(x.Child.From),
		x.Guardian.Name, x.Guardian.Relationship, sealed, version, x.Seen, x.Score)
}

func (s session) Touch(ctx context.Context, id value.ID) error {
	return s.exec(ctx, "touch application", `UPDATE admission.application SET version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, id)
}

func (s session) Move(ctx context.Context, x d.Application, e d.Event) error {
	if err := s.exec(ctx, "move application", `UPDATE admission.application SET status=$2,reserve_place=$3,offer_until=$4,student_id=$5,decided_on=$6,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1`, x.ID, x.Status, x.ReservePlace, x.OfferUntil, x.Student, x.DecidedOn); err != nil {
		return err
	}
	return s.exec(ctx, "record application event", `INSERT INTO admission.application_event(id,application_id,from_status,to_status,actor_id,actor_staff,reason,at) VALUES($1,$2,$3,$4,$5,$6,$7,$8)`,
		value.NewID(), x.ID, e.From, e.To, optional(e.By.Account), optional(e.By.Staff), e.Reason, e.By.At)
}
