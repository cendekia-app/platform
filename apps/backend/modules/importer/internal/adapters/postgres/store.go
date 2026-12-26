// Package postgres stages imports and runs validation in a rollback-only savepoint.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type Objects interface {
	OpenImport(context.Context, string) (io.ReadCloser, error)
	DeleteImport(context.Context, string) error
}

type Store struct {
	Authority Authority
	Audit     audit.Service
	DigestKey []byte
	Clock     value.Clock
	People    people.Service
	Roster    roster.Service
	Pool      *pgxpool.Pool
	Claims    document.UploadClaimer
	Objects   Objects
}

func (s Store) run(ctx context.Context, fn func(pgx.Tx, string) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Subject == "" || scope.Unit == (value.ID{}) {
		return a.ErrMissing
	}
	return pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		return fn(tx, scope.Subject)
	})
}

const columns = `id,job_id,file_name,label_supplied,kind,source,semester_id,origin,source_unit_namespace,source_unit_identifier,extracted_on,template_revision,created_at,expires_at,status,version,counts,warnings_count,coalesce(preview_digest,''),request_hash,issues`

func scan(row pgx.Row) (a.Import, error) {
	var i a.Import
	p := &i.Provenance
	err := row.Scan(&i.ID, &i.JobID, &i.Name, &i.LabelSupplied, &i.Kind, &i.Source, &i.SemesterID, &p.Origin, &p.Namespace, &p.Identifier, &p.Extracted, &p.Revision, &i.Created, &i.Expires, &i.Status, &i.Version, &i.Counts, &i.Warnings, &i.Digest, &i.Hash, &i.Issues)
	if errors.Is(err, pgx.ErrNoRows) {
		return i, a.ErrMissing
	}
	return i, err
}

func (s Store) Get(ctx context.Context, id value.ID) (i a.Import, err error) {
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		i, err = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM importer.import WHERE id=$1`, id))
		return err
	})
	return
}

func (s Store) Job(ctx context.Context, id value.ID) (j a.Job, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		e := tx.QueryRow(ctx, `SELECT id,import_id,export_id,kind,status,progress,coalesce(error_code,''),created_at,finished_at FROM importer.job WHERE id=$1 AND subject=$2`, id, subject).Scan(&j.ID, &j.ImportID, &j.ExportID, &j.Kind, &j.Status, &j.Progress, &j.Code, &j.Created, &j.Finished)
		if errors.Is(e, pgx.ErrNoRows) {
			return a.ErrMissing
		}
		return e
	})
	return
}

func (s Store) Create(ctx context.Context, in a.Submission) (i a.Import, err error) {
	scope, _ := tenancy.From(ctx)
	if !in.Provenance.Valid(scope.Unit, value.DayOf(in.Created)) {
		return i, a.ErrProvenance
	}
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		p := in.Provenance
		tag, e := tx.Exec(ctx, `INSERT INTO importer.import(id,job_id,first_job_id,file_name,label_supplied,kind,source,semester_id,origin,source_unit_namespace,source_unit_identifier,extracted_on,template_revision,created_at,expires_at,status,created_by,request_key,request_hash)
 VALUES ($1,$2,$2,$3,$17,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'validating',$14,$15,$16) ON CONFLICT(unit_id,created_by,request_key) DO NOTHING`, in.ID, in.JobID, in.Name, in.Kind, in.Source, in.SemesterID, p.Origin, p.Namespace, p.Identifier, p.Extracted, p.Revision, in.Created, in.Expires, subject, in.Key, in.Hash, in.LabelSupplied)
		if e != nil {
			return e
		}
		i, e = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM importer.import WHERE created_by=$1 AND request_key=$2`, subject, in.Key))
		if e != nil {
			return e
		}
		if i.Hash != in.Hash {
			return a.ErrKeyReused
		}
		if tag.RowsAffected() == 0 {
			// The response contains immutable submission fields and the first job.
			// The request hash binds the original label even after its removal.
			i = a.Import{Submission: i.Submission, Status: "validating", Version: 1, Replayed: true}
			i.Name = in.Name
			return tx.QueryRow(ctx, "SELECT coalesce(first_job_id,job_id) FROM importer.import WHERE id=$1", i.ID).Scan(&i.JobID)
		}
		if s.Objects == nil {
			return a.ErrUpload
		}
		f, e := s.Claims.ClaimUpload(ctx, tx, nil, in.UploadID, "importer.import")
		if errors.Is(e, document.ErrUploadInvalid) || errors.Is(e, document.ErrUploadNotFound) {
			return a.ErrUpload
		}
		if e != nil {
			return e
		}

		rows, parseErr := s.parse(ctx, f, in)
		if e = s.Objects.DeleteImport(ctx, f.Key); e != nil {
			return e
		}
		if parseErr != nil {
			return parseErr
		}
		if e = stage(ctx, tx, i.ID, rows); e != nil {
			return e
		}
		return queue(ctx, tx, i, subject)
	})
	return
}

func stage(ctx context.Context, tx pgx.Tx, id value.ID, rows []a.Row) error {
	return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
		for _, r := range rows {
			b.Queue(`INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,parse_issues,display) VALUES ($1,$2,$3,$4,$5,$6,'{}')`, value.NewID(), id, r.Sheet, r.Number, r.Cells, r.Problems)
		}
	})
}

func queue(ctx context.Context, tx pgx.Tx, i a.Import, subject string) error {
	_, err := tx.Exec(ctx, `INSERT INTO importer.job(id,import_id,kind,status,subject) VALUES ($1,$2,'import_validate','queued',$3)`, i.JobID, i.ID, subject)
	return err
}

func (s Store) Exclude(ctx context.Context, id value.ID, version int32, refs []a.Ref, excluded bool) (i a.Import, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		var e error
		i, e = scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM importer.import WHERE id=$1 FOR UPDATE`, id))
		if e != nil {
			return e
		}
		if i.Version != version {
			return a.ErrVersion
		}
		if i.Status != "ready" && i.Status != "has_errors" {
			return a.ErrConflict
		}
		i, e = scan(tx.QueryRow(ctx, `UPDATE importer.import SET status='validating',version=version+1,job_id=$2,preview_digest=NULL,counts='{}',issues='[]',warnings_count=0,updated_at=now() WHERE id=$1 AND expires_at>now() RETURNING `+columns, id, value.NewID()))
		if errors.Is(e, a.ErrMissing) {
			return a.ErrExpired
		}
		if e != nil {
			return e
		}
		names := make([]string, len(refs))
		nums := make([]int32, len(refs))
		for k, r := range refs {
			names[k] = r.Sheet
			nums[k] = r.Number
		}
		tag, e := tx.Exec(ctx, `UPDATE importer.import_row SET excluded=$2 WHERE import_id=$1 AND (sheet,row_number) IN (SELECT * FROM unnest($3::text[],$4::int[]))`, id, excluded, names, nums)
		if e != nil {
			return e
		}
		if tag.RowsAffected() != int64(len(refs)) {
			return a.ErrMissing
		}
		return queue(ctx, tx, i, subject)
	})
	return
}

func (s Store) Rows(ctx context.Context, id value.ID, f a.Filter) (out []a.Outcome, err error) {
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		var purged bool
		e := tx.QueryRow(ctx, `SELECT purged_at IS NOT NULL FROM importer.import WHERE id=$1`, id).Scan(&purged)
		if errors.Is(e, pgx.ErrNoRows) {
			return a.ErrMissing
		}
		if e != nil {
			return e
		}
		if purged {
			return a.ErrPurged
		}
		rows, e := tx.Query(ctx, `SELECT sheet,row_number,display,action,excluded,record_id,issues,changed_fields FROM importer.import_row WHERE import_id=$1 AND action IS NOT NULL AND EXISTS (SELECT 1 FROM importer.import WHERE id=$1 AND status NOT IN ('validating','failed')) AND ($2='' OR sheet=$2)
 AND ($3='' OR ($3='excluded' AND excluded) OR (NOT excluded AND (action=$3 OR ($3='error' AND action='reject') OR ($3='warning' AND issues @> '[{"Severity":"warning"}]'))))
 ORDER BY array_position(ARRAY['staff','class_groups','students','guardians'],sheet),action='reject' DESC,issues<>'[]' DESC,row_number,id LIMIT $4 OFFSET $5`, id, f.Sheet, f.Outcome, f.Limit, f.Offset)
		if e != nil {
			return e
		}
		out, e = pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.Outcome, error) {
			var o a.Outcome
			e := row.Scan(&o.Sheet, &o.Number, &o.Cells, &o.Action, &o.Excluded, &o.RecordID, &o.Issues, &o.ChangedFields)
			return o, e
		})
		return e
	})
	if err != nil {
		return nil, err
	}
	if len(out) > 0 {
		var n int32
		for range out {
			n++
		}
		if s.Audit == nil || s.Audit.RecordRead(ctx, audit.Read{Operation: "listImportRows", Purpose: "view", TargetType: "importer.import", TargetIDs: []value.ID{id}, TargetCount: n}) != nil {
			return nil, a.ErrAudit
		}
	}
	return out, nil
}

func (s Store) Validate(ctx context.Context, job value.ID) error {
	j, e := s.Job(ctx, job)
	if e != nil || j.Status != "queued" {
		return e
	}
	if code := s.Authority.denial(ctx, j.Kind); code != "" {
		return s.fail(ctx, job, code)
	}

	return s.run(ctx, func(tx pgx.Tx, subject string) error {
		// The commit holds the unit's only slot. The sweep recovers a job that this limit stops.
		if _, err := tx.Exec(ctx, "SET LOCAL transaction_timeout='120s'"); err != nil {
			return fmt.Errorf("limit import: %w", err)
		}
		var id value.ID
		var kind string
		err := tx.QueryRow(ctx, `UPDATE importer.job SET status='running' WHERE id=$1 AND subject=$2 AND status='queued' RETURNING import_id,kind`, job, subject).Scan(&id, &kind)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		i, err := scan(tx.QueryRow(ctx, `SELECT `+columns+` FROM importer.import WHERE id=$1 AND job_id=$2 AND status IN ('validating','committing') FOR UPDATE`, id, job))
		if err != nil {
			return err
		}
		return s.applyPreview(ctx, tx, i, kind)
	})
}

func (s Store) applyPreview(ctx context.Context, tx pgx.Tx, i a.Import, kind string) error {
	id, job := i.ID, i.JobID
	data, err := stagedRows(ctx, tx, id)
	if err != nil {
		return err
	}
	trial, err := tx.Begin(ctx)
	if err != nil {
		return err
	}
	owners := bound{trial, s.People, s.Roster}
	engine := a.Engine{People: owners, Roster: owners}
	if i.SemesterID != nil {
		engine.Semester = *i.SemesterID
	}
	at := i.Created
	if s.Clock != nil {
		at = s.Clock.Now()
	}
	p, applyErr := engine.Apply(ctx, data, value.DayOf(at))
	if applyErr == nil && canCommit(kind, p, i) {
		if e := trial.Commit(ctx); e != nil {
			return e
		}
		return s.finish(ctx, tx, i, p, at)
	}
	if err = trial.Rollback(ctx); err != nil {
		return err
	}
	if applyErr != nil {
		return applyErr
	}
	return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
		for _, o := range p.Rows {
			b.Queue(`UPDATE importer.import_row SET action=$4,issues=CASE WHEN excluded THEN issues ELSE $5 END,display=$6,record_id=$7,changed_fields=$8 WHERE import_id=$1 AND sheet=$2 AND row_number=$3`, id, o.Sheet, o.Number, o.Action, o.Issues, o.Display(), o.RecordID, o.ChangedFields)
		}
		b.Queue(`UPDATE importer.import SET status=$2,counts=$3,warnings_count=$4,preview_digest=$5,issues=$6,version=version+1,updated_at=now() WHERE id=$1`, id, p.Status, p.Counts, p.Warnings, p.Digest, p.Issues)
		if kind == "import_commit" {
			b.Queue(`UPDATE importer.job SET status='failed',error_code='preview-stale',finished_at=now() WHERE id=$1`, job)
		} else {
			b.Queue(`UPDATE importer.job SET status='succeeded',progress=100,finished_at=now() WHERE id=$1`, job)
		}
	})
}

func (s Store) Fail(ctx context.Context, job value.ID) error {
	return s.fail(ctx, job, "")
}
func (s Store) fail(ctx context.Context, job value.ID, code string) error {
	return s.run(ctx, func(tx pgx.Tx, subject string) error {
		_, err := tx.Exec(ctx, `WITH failed AS (UPDATE importer.job SET status='failed',error_code=coalesce(nullif($3,''),CASE WHEN kind='import_commit' THEN 'commit-failed' ELSE 'validation-failed' END),finished_at=now() WHERE id=$1 AND subject=$2 AND status='queued' RETURNING import_id)
 , restored AS (UPDATE importer.import SET status='ready',version=version+1 WHERE job_id=$1 AND status='committing' AND id IN(SELECT import_id FROM failed))
  , cleared AS (UPDATE importer.import SET status='failed',version=version+1,updated_at=now(),
 file_name=CASE WHEN kind='workbook' THEN 'impor.xlsx' ELSE 'impor.csv' END,
 purged_at=CASE WHEN object_key IS NULL THEN now() END
 WHERE job_id=$1 AND status='validating' AND id IN(SELECT import_id FROM failed) RETURNING id)
 DELETE FROM importer.import_row WHERE import_id IN(SELECT id FROM cleared)`, job, subject, code)
		return err
	})
}

type bound struct {
	tx     pgx.Tx
	people people.Service
	roster roster.Service
}

func (b bound) ImportStaff(ctx context.Context, rows []people.StaffRow) ([]people.RowOutcome, error) {
	return b.people.ImportStaff(ctx, b.tx, rows)
}

func (b bound) ImportStudents(ctx context.Context, rows []people.StudentRow) ([]people.RowOutcome, error) {
	return b.people.ImportStudents(ctx, b.tx, rows)
}

func (b bound) ImportGuardians(ctx context.Context, rows []people.GuardianRow) ([]people.RowOutcome, error) {
	return b.people.ImportGuardians(ctx, b.tx, rows)
}

func (b bound) ImportClassGroups(ctx context.Context, rows []roster.ClassGroupRow) ([]people.RowOutcome, error) {
	if directory, ok := b.people.(people.ImportTeachers); ok {
		for i, r := range rows {
			if r.Teacher != (value.ID{}) || r.HomeroomIdentifier == "" {
				continue
			}
			id, e := directory.ImportTeacher(ctx, b.tx, r.HomeroomIdentifier)
			if e != nil {
				return nil, e
			}
			rows[i].Teacher = id
		}
	}
	return b.roster.ImportClassGroups(ctx, b.tx, rows)
}

func (b bound) ImportPlacements(ctx context.Context, rows []roster.PlacementRow) ([]people.RowOutcome, error) {
	return b.roster.ImportPlacements(ctx, b.tx, rows)
}

func (s Store) parse(ctx context.Context, f document.StoredFile, in a.Submission) ([]a.Row, error) {
	name := "upload.xlsx"
	switch f.ContentType {
	case "text/csv":
		name = "upload.csv"
	case "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
	default:
		return nil, a.ErrType
	}
	stream, err := s.Objects.OpenImport(ctx, f.Key)
	if err != nil {
		return nil, a.ErrUpload
	}
	defer stream.Close()
	return a.Parse(stream, name, in.Kind)
}

func (s Store) List(ctx context.Context, status string, offset, limit int32) (out []a.Import, err error) {
	err = s.run(ctx, func(tx pgx.Tx, _ string) error {
		rows, e := tx.Query(ctx, `SELECT `+columns+` FROM importer.import WHERE ($1='' OR status=$1) ORDER BY created_at DESC,id DESC LIMIT $2 OFFSET $3`, status, limit, offset)
		if e != nil {
			return e
		}
		out, e = pgx.CollectRows(rows, func(row pgx.CollectableRow) (a.Import, error) { return scan(row) })
		return e
	})
	return
}

func stagedRows(ctx context.Context, tx pgx.Tx, id value.ID) ([]a.Row, error) {
	rows, err := tx.Query(ctx, `SELECT sheet,row_number,cells,parse_issues,excluded,coalesce(issues->0->>'Code',''),CASE WHEN action='create' THEN record_id END FROM importer.import_row WHERE import_id=$1`, id)
	if err != nil {
		return nil, fmt.Errorf("read staged rows: %w", err)
	}
	data, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (a.Row, error) {
		var v a.Row
		var proposed *value.ID
		e := r.Scan(&v.Sheet, &v.Number, &v.Cells, &v.Problems, &v.Excluded, &v.ExclusionReason, &proposed)
		if proposed != nil {
			v.ProposedID = *proposed
		}
		if e != nil {
			return v, fmt.Errorf("read row: %w", e)
		}
		return v, nil
	})
	if err != nil {
		return nil, fmt.Errorf("read staged rows: %w", err)
	}
	return data, nil
}
func canCommit(kind string, p a.Preview, i a.Import) bool {
	return kind == "import_commit" && p.Status == "ready" && p.Digest == i.Digest
}
