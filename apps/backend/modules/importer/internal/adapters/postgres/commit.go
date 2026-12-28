package postgres

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Commit acknowledgements always use a generic label. The original name
// remains available on getImport until purge and is never copied into job.
type acceptedPreview struct {
	Counts   map[string]map[string]int32
	Warnings int32
	Digest   string
	Issues   []people.RowIssue
}

func (s Store) Approve(ctx context.Context, r a.Approval) (i a.Import, err error) {
	err = s.run(ctx, func(tx pgx.Tx, subject string) error {
		var e error
		i, e = scan(tx.QueryRow(ctx, "SELECT "+columns+" FROM importer.import WHERE id=$1 FOR UPDATE", r.ID))
		if e != nil {
			return e
		}
		label := "impor.csv"
		if i.Kind == "workbook" {
			label = "impor.xlsx"
		}
		i.Name = label
		var original *acceptedPreview
		var hash string
		var job value.ID
		var version int32
		e = tx.QueryRow(ctx, "SELECT id,request_hash,accepted_version,accepted_preview FROM importer.job WHERE request_key=$1 AND subject=$2 AND import_id=$3", r.Key, subject, r.ID).Scan(&job, &hash, &version, &original)
		if e == nil {
			if hash != r.Hash {
				return a.ErrKeyReused
			}
			if original == nil {
				return a.ErrConflict
			}
			i.Counts, i.Warnings, i.Issues, i.Digest = original.Counts, original.Warnings, original.Issues, original.Digest
			i.JobID, i.Version, i.Status, i.Replayed = job, version, "committing", true
			return nil
		}
		if !errors.Is(e, pgx.ErrNoRows) {
			return fmt.Errorf("find commit: %w", e)
		}
		if e = r.Check(i); e != nil {
			return e
		}
		if len(s.DigestKey) < 32 {
			return errors.New("import digest key unavailable")
		}
		job = value.NewID()
		i, e = scan(tx.QueryRow(ctx, `UPDATE importer.import SET job_id=$2,status='committing',version=version+1,updated_at=now() WHERE id=$1 RETURNING `+columns, r.ID, job))
		if e != nil {
			return e
		}
		i.Name = label
		_, e = tx.Exec(ctx, `INSERT INTO importer.job(id,import_id,kind,status,subject,request_key,request_hash,accepted_version,accepted_preview) VALUES ($1,$2,'import_commit','queued',$3,$4,$5,$6,$7)`, job, r.ID, subject, r.Key, r.Hash, i.Version, acceptedPreview{i.Counts, i.Warnings, i.Digest, i.Issues})
		if e != nil {
			return fmt.Errorf("queue commit: %w", e)
		}
		return nil
	})
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) && conflict.Code == "23505" {
		if conflict.ConstraintName == "import_one_committing" {
			err = a.ErrInProgress
		} else {
			err = a.ErrKeyReused
		}
	}
	return
}

func (s Store) finish(ctx context.Context, tx pgx.Tx, i a.Import, p a.Preview, at time.Time) error {
	if s.Audit == nil {
		return a.ErrAudit
	}
	scope, _ := tenancy.From(ctx)
	totals := map[string]int32{}
	for _, sheet := range p.Counts {
		for action, n := range sheet {
			totals[action] += n
		}
	}
	if err := s.auditCommit(ctx, tx, i, p, totals); err != nil {
		return err
	}
	ev, err := event.New("importer.import_committed", scope.Unit, at, map[string]any{"importId": i.ID, "unitId": scope.Unit, "kind": i.Kind, "source": i.Source, "created": totals["create"], "updated": totals["update"], "unchanged": totals["unchanged"], "excluded": totals["excluded"]})
	if err != nil {
		return err
	}
	if err = event.Publish(ctx, tx, "importer", ev); err != nil {
		return err
	}
	return db.InTenantBatch(ctx, tx, func(b *pgx.Batch) {
		for _, o := range p.Rows {
			if i.Source == "correction" && o.Excluded {
				continue
			}
			var code *string
			if o.Excluded {
				code = new("excluded")
				if o.ExclusionReason != "" {
					code = &o.ExclusionReason
				}
			}
			b.Queue(`INSERT INTO importer.import_key(id,import_id,kind,key_digest,source,recorded,excluded_code)
 SELECT $1,$2,$3,$4,$5,$6,$7 WHERE $5::text='client_submission' OR EXISTS(
 SELECT FROM importer.import_key WHERE unit_id=tenancy.current_unit() AND kind=$3 AND key_digest=$4 AND source='client_submission')`,
				value.NewID(), i.ID, o.Sheet, s.keyDigest(scope.Unit, o), i.Source, !o.Excluded, code)
		}
		b.Queue(`UPDATE importer.import SET status='committed',committed_at=$2,updated_at=$2,version=version+1 WHERE id=$1`, i.ID, at)
		b.Queue(`UPDATE importer.job SET status='succeeded',progress=100,finished_at=$2 WHERE id=$1`, i.JobID, at)
	})
}

func (s Store) keyDigest(unit value.ID, o a.Outcome) []byte {
	columns := map[string][]string{"students": {"NISN", "NIS"}, "staff": {"NIK", "NIP", "NUPTK", "Email"}, "guardians": {"NIK Wali", "No. HP Wali"}}
	mac := hmac.New(sha256.New, s.DigestKey)
	fmt.Fprintf(mac, "%s/%s/", unit, o.Sheet)
	for _, k := range columns[o.Sheet] {
		if v := o.Cells[k]; v != "" {
			fmt.Fprintf(mac, "%s/%s", k, strings.ToLower(strings.TrimSpace(v)))
			if k == "No. HP Wali" {
				fmt.Fprint(mac, "/", strings.ToLower(strings.Join(strings.Fields(o.Cells["Nama Wali"]), " ")))
			}
			return mac.Sum(nil)
		}
	}
	for _, k := range []string{"Tahun Ajaran", "Nama Rombel", "Nama Lengkap", "Tanggal Lahir", "NIS Siswa", "NISN Siswa", "Nama Wali"} {
		fmt.Fprint(mac, "/", strings.ToLower(strings.Join(strings.Fields(o.Cells[k]), " ")))
	}
	return mac.Sum(nil)
}

func (s Store) auditCommit(ctx context.Context, tx pgx.Tx, i a.Import, p a.Preview, totals map[string]int32) error {
	for _, o := range p.Rows {
		if o.Excluded || o.Action == "unchanged" || o.RecordID == nil || o.Sheet == "class_groups" {
			continue
		}
		target := map[string]string{"students": "people.student", "staff": "people.staff", "guardians": "people.guardian"}[o.Sheet]
		changes := make([]audit.Change, 0, len(o.ChangedFields))
		for _, field := range o.ChangedFields {
			changes = append(changes, audit.Change{Field: field, Secret: true})
		}
		if err := s.Audit.Record(ctx, tx, audit.Entry{Action: target + "." + o.Action, TargetType: target, TargetID: *o.RecordID, Changes: changes}); err != nil {
			return a.ErrAudit
		}
	}
	fields := []audit.Change{}
	for _, pair := range []struct {
		k string
		v any
	}{{"labelSupplied", i.LabelSupplied}, {"counts", p.Counts}, {"kind", i.Kind}, {"source", i.Source}, {"created", totals["create"]}, {"updated", totals["update"]}, {"unchanged", totals["unchanged"]}, {"excluded", totals["excluded"]}} {
		raw, err := json.Marshal(pair.v)
		if err != nil {
			return fmt.Errorf("marshal import audit: %w", err)
		}
		fields = append(fields, audit.Change{Field: pair.k, New: raw})
	}
	if err := s.Audit.Record(ctx, tx, audit.Entry{Action: "importer.import.commit", TargetType: "importer.import", TargetID: i.ID, Changes: fields}); err != nil {
		return a.ErrAudit
	}
	return nil
}
