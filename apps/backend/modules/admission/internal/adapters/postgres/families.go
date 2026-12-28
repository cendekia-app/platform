package postgres

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Files keeps photos in private storage.
type Files interface {
	Stage(ctx context.Context, tx pgx.Tx, key string, data []byte) error
	Delete(ctx context.Context, key string) error
	DownloadURL(ctx context.Context, key string) (string, error)
}

// photoKey is the fixed place of a photo, so replacing or erasing it needs no list.
func photoKey(unit, submission value.ID, document string) string {
	return "units/" + unit.String() + "/admission." + document + "/" + submission.String()
}

// Photos opens stored photos for the office.
type Photos struct{ Files Files }

func (p Photos) Link(ctx context.Context, unit, submission value.ID, document string) (string, error) {
	link, err := p.Files.DownloadURL(ctx, photoKey(unit, submission, document))
	return link, failed("open photo", err)
}

// Families serves people without an account as cendekia_applicant, which sees one page or one submission.
type Families struct {
	Store
	Files Files // nil without storage
}

// applicantScope closes every staff setting and names what the caller proved.
const applicantScope = `SELECT set_config('app.unit_id','',true),set_config('app.unit_ids','',true),set_config('app.foundation_id','',true),
 set_config('app.tenant_foundation_id','',true),set_config('app.applicant_page',$1,true),set_config('app.applicant_code',$2,true),
 set_config('app.applicant_request',$3,true),set_config('role','cendekia_applicant',true)`

func (f Families) as(ctx context.Context, page, code, request string, fn func(pgx.Tx) error) error {
	err := pgx.BeginFunc(ctx, f.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, applicantScope, page, code, request); err != nil {
			return failed("scope applicant", err)
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("applicant transaction: %w", err)
	}
	return nil
}

// ownIntakes are the columns of a wave that a family may read.
const ownIntakes = `SELECT i.id,i.name,i.school_year_id,i.school_year_name,i.grade_level_name,i.opens_on,i.ends_on,i.seats,i.documents,i.later_documents,i.track,i.form,i.language,i.information,i.status,i.steps FROM admission.intake i`

func scanOwnIntake(row pgx.CollectableRow) (d.Intake, error) {
	var i d.Intake
	var kinds []string
	err := row.Scan(&i.ID, &i.Name, &i.Year.ID, &i.Year.Name, &i.Year.GradeName, &i.OpensOn, &i.EndsOn, &i.Seats, &i.Documents, &i.LaterDocuments, &i.Track, &i.Form, &i.Language, &i.Information, &i.Status, &kinds)
	i.Steps = stepsOf(kinds, nil)
	return i, failed("scan open wave", err)
}

func readPortal(ctx context.Context, tx pgx.Tx) (d.Portal, error) {
	var p d.Portal
	err := tx.QueryRow(ctx, `SELECT unit_id,address,unit_name,published FROM admission.portal`).Scan(&p.Unit, &p.Address, &p.UnitName, &p.Published)
	return p, failed("read page", err)
}

func (f Families) Page(ctx context.Context, address string) (d.Portal, []d.Intake, error) {
	var portal d.Portal
	var waves []d.Intake
	err := f.as(ctx, address, "", "", func(tx pgx.Tx) error {
		var err error
		if portal, err = readPortal(ctx, tx); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, ownIntakes+` ORDER BY i.ends_on,i.id`)
		if err != nil {
			return failed("list open waves", err)
		}
		waves, err = pgx.CollectRows(rows, scanOwnIntake)
		return failed("list open waves", err)
	})
	if errors.Is(err, d.ErrNotFound) {
		return portal, nil, d.ErrNoPage
	}
	return portal, waves, err
}

// inUnit gives the vault and the count their unit. It never reaches a response.
func inUnit(ctx context.Context, unit value.ID) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Unit: unit})
}

const waitingSubmissions = `SELECT count(*) FROM admission.submission WHERE unit_id=` + db.ReadableUnit + ` AND intake_id=$1 AND state IN ('draft','waiting','returned')`

func (f Families) Waiting(ctx context.Context, unit, intake value.ID) (int, error) {
	var n int
	err := db.InTenantBatch(inUnit(ctx, unit), f.Pool, func(b *pgx.Batch) {
		b.Queue(waitingSubmissions, intake).QueryRow(func(row pgx.Row) error { return row.Scan(&n) })
	})
	return n, failed("count submissions", err)
}

func (f Families) Send(ctx context.Context, unit value.ID, s d.Submission, code, request d.Digest, limit int) (value.ID, error) {
	if f.People == nil {
		return s.ID, d.ErrUnavailable
	}
	id := s.ID
	err := db.InTenantTx(inUnit(ctx, unit), f.Pool, "submit online form", func(tx db.TenantTx) error {
		// Count under the wave's lock, then give up the office scope before touching a form (0039/NFR-001).
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1,0))`, s.Intake.String()); err != nil {
			return failed("hold online queue", err)
		}
		var waiting int
		if err := tx.QueryRow(ctx, waitingSubmissions, s.Intake).Scan(&waiting); err != nil {
			return failed("count submissions", err)
		}
		if _, err := tx.Exec(ctx, applicantScope, "", hex.EncodeToString(code[:]), hex.EncodeToString(request[:])); err != nil {
			return failed("scope applicant", err)
		}
		err := tx.QueryRow(ctx, `UPDATE admission.submission SET code_digest=$2 WHERE request_digest=$1 RETURNING id`, request[:], code[:]).Scan(&id)
		if !errors.Is(err, pgx.ErrNoRows) {
			return failed("renew code", err)
		}
		if waiting >= limit {
			return d.ErrOnlineClosed
		}
		return f.insert(ctx, tx, unit, s, code, request)
	})
	return id, err
}

func (f Families) insert(ctx context.Context, tx pgx.Tx, unit value.ID, s d.Submission, code, request d.Digest) error {
	sealed, version, err := f.People.SealText(inUnit(ctx, unit), phonePurpose, s.ID, s.Guardian.Phone)
	if err != nil {
		return failed("seal phone", err)
	}
	var from *value.ID
	var fromName *string
	if s.From != nil {
		from, fromName = &s.From.Unit, &s.From.Name
	}
	_, err = tx.Exec(ctx, `INSERT INTO admission.submission(id,unit_id,intake_id,code_digest,request_digest,child_name,name_key,gender,birth_date,birth_place,nisn,previous_school,
 guardian_name,relationship,phone_ciphertext,phone_key_version,consent_at,sent_at,from_unit_id,from_unit_name,state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21)`,
		s.ID, unit, s.Intake, code[:], request[:], s.Child.Name, d.NameKey(s.Child.Name), s.Child.Gender, s.Child.BirthDate, empty(s.Child.BirthPlace), empty(s.Child.NISN), empty(s.Child.From),
		s.Guardian.Name, s.Guardian.Relationship, sealed, version, s.ConsentAt, s.SentAt, from, fromName, s.State)
	// Its request is known, but no policy lets a decided form renew its code.
	var known *pgconn.PgError
	if errors.As(err, &known) && known.Code == "23505" {
		return d.ErrSubmission
	}
	return failed("save submission", err)
}

func (f Families) FoundationPage(ctx context.Context, address string) (d.FoundationPage, error) {
	p := d.FoundationPage{Published: true}
	err := f.as(ctx, address, "", "", func(tx pgx.Tx) error {
		return failed("read foundation page", tx.QueryRow(ctx, `SELECT unit_id,address,name FROM admission.central_page`).Scan(&p.Office, &p.Address, &p.Name))
	})
	if errors.Is(err, d.ErrNotFound) {
		return p, d.ErrNoPage
	}
	return p, err
}

func (f Families) Own(ctx context.Context, code d.Digest, fn func(a.Own, a.OwnWork) error) error {
	if f.People == nil {
		return d.ErrUnavailable
	}
	return f.as(ctx, "", hex.EncodeToString(code[:]), "", func(tx pgx.Tx) error {
		own, err := f.readOwn(ctx, tx)
		if errors.Is(err, d.ErrNotFound) {
			return d.ErrNoOwn
		}
		if err != nil {
			return err
		}
		return fn(own, ownWork{f, tx, own.Portal.Unit})
	})
}

func (f Families) readOwn(ctx context.Context, tx pgx.Tx) (a.Own, error) {
	var out a.Own
	// The policies leave one row in each table. The row lock makes two tabs of one family take turns. A decided submission
	// is not locked: the family can still read it, but no policy lets it change.
	if _, err := tx.Exec(ctx, `SELECT FROM admission.submission FOR UPDATE`); err != nil {
		return out, failed("hold submission", err)
	}
	rows, err := tx.Query(ctx, submissions)
	if err != nil {
		return out, failed("read submission", err)
	}
	if out.Submission, err = pgx.CollectExactlyOneRow(rows, scanSubmission); err != nil {
		return out, failed("read submission", err)
	}
	if out.Portal, err = readPortal(ctx, tx); err != nil {
		return out, err
	}
	if out.Submission.Guardian.Phone, err = submissionPhone(inUnit(ctx, out.Portal.Unit), tx, f.Store, out.Submission.ID); err != nil {
		return out, err
	}
	rows, err = tx.Query(ctx, ownIntakes)
	if err != nil {
		return out, failed("read wave", err)
	}
	if out.Intake, err = pgx.CollectExactlyOneRow(rows, scanOwnIntake); err != nil {
		return out, failed("read wave", err)
	}
	of := d.Owner{Submission: &out.Submission.ID}
	if err := holdAnswers(ctx, tx, of); err != nil {
		return out, err
	}
	if out.Answers, err = readAnswers(inUnit(ctx, out.Portal.Unit), tx, f.Store, of); err != nil {
		return out, err
	}
	if out.Submission.Application == nil {
		return out, nil
	}
	x := d.Application{}
	if err := tx.QueryRow(ctx, `SELECT id,number,status,offer_until,reserve_place,steps_settled,decided_on,version FROM admission.application`).Scan(&x.ID, &x.Number, &x.Status, &x.OfferUntil, &x.ReservePlace, &x.Settled, &x.DecidedOn, &x.Version); err != nil {
		return out, failed("read outcome", err)
	}
	agreed, err := readAgreements(ctx, tx, []value.ID{x.ID})
	if err != nil {
		return out, err
	}
	x.Agreed = agreed[x.ID]
	out.Sittings, x.Sittings, err = ownSittings(ctx, tx)
	out.Application = &x
	return out, err
}

type ownWork struct {
	Families
	tx   pgx.Tx
	unit value.ID
}

func (w ownWork) Save(ctx context.Context, s d.Submission) error {
	sealed, version, err := w.People.SealText(inUnit(ctx, w.unit), phonePurpose, s.ID, s.Guardian.Phone)
	if err != nil {
		return failed("seal phone", err)
	}
	_, err = w.tx.Exec(ctx, `UPDATE admission.submission SET state=$2,reason=$3,child_name=$4,name_key=$5,gender=$6,birth_date=$7,birth_place=$8,nisn=$9,previous_school=$10,
 guardian_name=$11,relationship=$12,phone_ciphertext=$13,phone_key_version=$14,sent_at=$15,version=version+1 WHERE id=$1`,
		s.ID, s.State, s.Reason, s.Child.Name, d.NameKey(s.Child.Name), s.Child.Gender, s.Child.BirthDate, empty(s.Child.BirthPlace), empty(s.Child.NISN), empty(s.Child.From),
		s.Guardian.Name, s.Guardian.Relationship, sealed, version, s.SentAt)
	return failed("correct submission", err)
}

func (w ownWork) SaveAnswers(ctx context.Context, s d.Submission, x d.Answers, now time.Time) error {
	return saveAnswers(inUnit(ctx, w.unit), w.tx, w.Store, w.unit, d.Owner{Submission: &s.ID}, x, now)
}

func (w ownWork) PutPhoto(ctx context.Context, s d.Submission, document string, data []byte) error {
	if w.Files == nil {
		return d.ErrUnavailable
	}
	if _, err := w.tx.Exec(ctx, `INSERT INTO admission.submission_document(unit_id,submission_id,document,size_bytes,added_at) VALUES($1,$2,$3,$4,now())
 ON CONFLICT (unit_id,submission_id,document) DO UPDATE SET size_bytes=excluded.size_bytes,added_at=excluded.added_at`, w.unit, s.ID, document, len(data)); err != nil {
		return failed("save photo", err)
	}
	return failed("store photo", w.Files.Stage(ctx, w.tx, photoKey(w.unit, s.ID, document), data))
}

func (w ownWork) RemovePhoto(ctx context.Context, s d.Submission, document string) error {
	tag, err := w.tx.Exec(ctx, `DELETE FROM admission.submission_document WHERE submission_id=$1 AND document=$2`, s.ID, document)
	if err != nil || tag.RowsAffected() == 0 {
		return failed("remove photo", err)
	}
	if w.Files == nil {
		return d.ErrUnavailable
	}
	return failed("delete photo", w.Files.Delete(ctx, photoKey(w.unit, s.ID, document)))
}
