package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// submissions reads what families sent. The office and the family use the same columns; the role and its policies
// decide which rows answer.
const submissions = `SELECT s.id,s.intake_id,s.state,coalesce(s.child_name,''),coalesce(s.gender,''),s.birth_date,coalesce(s.birth_place,''),coalesce(s.nisn,''),
 coalesce(s.previous_school,''),coalesce(s.guardian_name,''),coalesce(s.relationship,''),s.consent_at,s.sent_at,s.reason,s.application_id,s.version,s.erased_at IS NOT NULL,s.from_unit_id,s.from_unit_name,
 ARRAY(SELECT p.document FROM admission.submission_document p WHERE (p.unit_id,p.submission_id)=(s.unit_id,s.id) ORDER BY p.document) FROM admission.submission s`

func scanSubmission(row pgx.CollectableRow) (d.Submission, error) {
	var x d.Submission
	var born *value.Date
	var from *value.ID
	var fromName *string
	err := row.Scan(&x.ID, &x.Intake, &x.State, &x.Child.Name, &x.Child.Gender, &born, &x.Child.BirthPlace, &x.Child.NISN,
		&x.Child.From, &x.Guardian.Name, &x.Guardian.Relationship, &x.ConsentAt, &x.SentAt, &x.Reason, &x.Application, &x.Version, &x.Erased, &from, &fromName, &x.Photos)
	if born != nil {
		x.Child.BirthDate = *born
	}
	if from != nil && fromName != nil {
		x.From = &d.Origin{Unit: *from, Name: *fromName}
	}
	return x, failed("scan submission", err)
}

func (s session) Portal(ctx context.Context) (d.Portal, error) {
	var p d.Portal
	err := s.tx.QueryRow(ctx, `SELECT unit_id,address,unit_name,published FROM admission.portal WHERE unit_id=`+readable).Scan(&p.Unit, &p.Address, &p.UnitName, &p.Published)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, nil
	}
	return p, failed("read portal", err)
}

func (s session) SavePortal(ctx context.Context, p d.Portal) error {
	err := s.exec(ctx, "save portal", `INSERT INTO admission.portal(address,unit_name,published) VALUES($1,$2,$3)
 ON CONFLICT (unit_id) DO UPDATE SET address=excluded.address,unit_name=excluded.unit_name,published=excluded.published`, p.Address, p.UnitName, p.Published)
	var taken *pgconn.PgError
	if errors.As(err, &taken) && taken.Code == "23505" {
		return d.ErrAddressTaken
	}
	return err
}

// maxSubmissions is far above what 0039/BR-003 lets wait in an ordinary wave.
const maxSubmissions = 500

func (s session) Submissions(ctx context.Context, intake value.ID) ([]d.Submission, error) {
	rows, err := s.tx.Query(ctx, submissions+` WHERE s.unit_id=`+readable+` AND s.intake_id=$1 AND s.state<>'draft'
 ORDER BY s.state<>'waiting',s.sent_at,s.id LIMIT $2`, intake, maxSubmissions)
	if err != nil {
		return nil, failed("list submissions", err)
	}
	out, err := pgx.CollectRows(rows, scanSubmission)
	return out, failed("list submissions", err)
}

func (s session) Submission(ctx context.Context, id value.ID) (d.Submission, error) {
	return s.submission(ctx, id, false)
}

func (s session) HoldSubmission(ctx context.Context, id value.ID) (d.Submission, error) {
	return s.submission(ctx, id, true)
}

func (s session) submission(ctx context.Context, id value.ID, hold bool) (d.Submission, error) {
	query := submissions + ` WHERE s.unit_id=` + readable + ` AND s.id=$1 AND s.state<>'draft'`
	if hold {
		query += ` FOR UPDATE OF s`
	}
	rows, err := s.tx.Query(ctx, query, id)
	if err != nil {
		return d.Submission{}, failed("read submission", err)
	}
	x, err := pgx.CollectExactlyOneRow(rows, scanSubmission)
	if err != nil || x.Erased {
		return x, failed("read submission", err)
	}
	x.Guardian.Phone, err = submissionPhone(ctx, s.tx, s.Store, id)
	return x, err
}

func submissionPhone(ctx context.Context, tx pgx.Tx, store Store, id value.ID) (string, error) {
	var sealed []byte
	var version int16
	if err := tx.QueryRow(ctx, `SELECT phone_ciphertext,phone_key_version FROM admission.submission WHERE id=$1`, id).Scan(&sealed, &version); err != nil {
		return "", failed("read phone", err)
	}
	return openPhoneOf(ctx, store.People, id, sealed, version)
}

func (s session) Twin(ctx context.Context, x d.Submission) (bool, error) {
	var twin bool
	err := s.tx.QueryRow(ctx, `SELECT EXISTS (SELECT FROM admission.submission WHERE unit_id=`+readable+` AND name_key=$1 AND birth_date=$2 AND id<>$3
 AND state IN ('waiting','returned'))`, d.NameKey(x.Child.Name), x.Child.BirthDate, x.ID).Scan(&twin)
	return twin, failed("find twin submission", err)
}

func (s session) SaveSubmission(ctx context.Context, x d.Submission) error {
	return s.exec(ctx, "save submission", `UPDATE admission.submission SET state=$2,reason=$3,application_id=$4,version=version+1
 WHERE unit_id=tenancy.current_unit() AND id=$1`, x.ID, x.State, x.Reason, x.Application)
}

func (s session) RenewCode(ctx context.Context, id value.ID, code d.Digest) error {
	return s.exec(ctx, "renew code", `UPDATE admission.submission SET code_digest=$2,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1`, id, code[:])
}
