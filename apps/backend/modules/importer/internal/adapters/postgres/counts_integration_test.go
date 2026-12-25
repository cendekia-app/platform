//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"

	"log/slog"

	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"

	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func TestSubmissionCounts(t *testing.T) {
	d := pg.NewDatabase(t)
	cfg := config.Config{Env: config.Local, DatabaseURL: d.OwnerURL, DBMaxConns: 3, PeopleEncryptionKeyV1: "QUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUFBQUE=", PeopleDigestKey: "QkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkJCQkI="}
	log := slog.New(slog.DiscardHandler)
	mods := fx.Options(importer.Module, people.Module, roster.Module, audit.Module)
	if err := fx.New(app.Kernel(t.Context(), cfg, log), mods, app.Migrate).Err(); err != nil {
		t.Fatal(err)
	}
	scope := tenancy.Scope{Unit: value.NewID(), Foundation: value.NewID(), Subject: value.NewID().String(), Write: true}
	ctx := tenancy.With(tenancy.WithSubject(t.Context(), scope.Subject), scope)
	clock := value.FixedClock{T: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)}
	cfg.DatabaseURL = d.AppURL
	var p people.Service
	var r roster.Service
	var counter roster.ClassCounter

	quota := &importQuota{max: 1000}
	instance := fx.New(app.Kernel(ctx, cfg, log), mods, fx.Decorate(func() value.Clock { return clock }), fx.Provide(func() entitlement.Service { return quota }), fx.Populate(&p, &r, &counter))
	if e := instance.Start(ctx); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = instance.Stop(ctx) }()
	pool, e := pgxpool.New(ctx, d.AppURL)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	year, sem, grade := value.NewID(), value.NewID(), value.NewID()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := d.Owner.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2026/2027','2026-07-01','2027-06-30','active')", year, scope.Unit)
	exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,'2026-07-01','2026-12-31')", value.NewID(), scope.Unit, year)
	exec("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,2,'2027-01-04','2027-06-30')", sem, scope.Unit, year)
	exec("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'seven','7',7)", grade, scope.Unit)
	store := postgres.Store{Authority: allowed(), Pool: pool, Claims: &files{scope: scope}, Objects: &files{scope: scope}, People: p, Roster: r, Audit: audit.NewService(pool), Clock: clock, DigestKey: make([]byte, 32)}
	reports := a.Reports{Rollout: func(context.Context, value.ID) bool { return true }, Keys: store, People: p, Roster: r, Classes: counter, Clock: clock}
	commitRows(t, ctx, store, sem, "client_submission")
	first, err := reports.Submitted(ctx, scope.Unit)
	if err != nil || first.Kinds["students"].Submitted != 400 || first.Kinds["students"].Recorded != 385 || first.Kinds["students"].Tenths() != 962 || first.Kinds["students"].Excluded["invalid-date"] != 15 || first.Kinds["class_groups"].Recorded != 12 || first.Kinds["class_groups"].Tenths() != 1000 || first.Combined.Tenths() != 963 {
		t.Fatal("submission", first, err)
	}
	commitRows(t, ctx, store, sem, "correction")
	exec("UPDATE people.student SET nisn=lpad(nis,10,'0') WHERE unit_id=$1 AND nis::int<=1380", scope.Unit)
	exec(`INSERT INTO people.guardian(id,unit_id,foundation_id,full_name,name_key,phone_ciphertext)
 SELECT gen_random_uuid(),$1,$2,'Wali '||i,i::text,CASE WHEN i<=300 THEN decode('00','hex') END FROM generate_series(1,390)i`, scope.Unit, scope.Foundation)
	exec(`INSERT INTO people.guardian_link(id,unit_id,foundation_id,student_id,guardian_id,relationship,is_primary)
 SELECT gen_random_uuid(),$1,$2,s.id,g.id,'mother',g.name_key::int<=385 FROM people.guardian g JOIN people.student s ON s.unit_id=g.unit_id AND s.nis::int=1000+g.name_key::int WHERE g.unit_id=$1`, scope.Unit, scope.Foundation)
	exec(`INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by)
 SELECT gen_random_uuid(),$1,id,gen_random_uuid(),'2027-01-04','assigned','synthetic' FROM roster.class_group WHERE unit_id=$1 LIMIT 8`, scope.Unit)
	final, err := reports.Unit(ctx, scope.Unit)
	if err != nil || final.Kinds["students"].Submitted != 400 || final.Kinds["students"].Recorded != 395 || final.Kinds["students"].Excluded["invalid-date"] != 5 {
		t.Fatal("correction", final, err)
	}
	if final.Fields != (people.Completeness{ActiveStudents: 400, StudentsWithNISN: 380, StudentsWithGuardian: 390, StudentsWithPrimaryGuardian: 385, Guardians: 390, GuardiansWithContact: 300}) || final.Placed != 398 || final.Classes != 12 || final.Homerooms != 8 {
		t.Fatal("fields", final)
	}
	if _, err = reports.Submitted(ctx, value.NewID()); !errors.Is(err, a.ErrForbidden) {
		t.Fatal("cross-unit", err)
	}
}

func commitRows(t *testing.T, ctx context.Context, s postgres.Store, sem value.ID, source string) {
	t.Helper()
	now := s.Clock.Now()
	date, _ := value.ParseDate("2026-01-01")
	i, err := s.Create(ctx, a.Submission{ID: value.NewID(), JobID: value.NewID(), Key: source, Hash: source, UploadID: value.NewID(), Name: "x.csv", Kind: "students", SemesterID: &sem, Source: source, Created: now, Expires: now.Add(time.Hour), Provenance: a.Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Extracted: date, Revision: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	err = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("DELETE FROM importer.import_row WHERE import_id=$1", i.ID)
		if source == "client_submission" {
			for n := 1; n <= 12; n++ {
				b.Queue(`INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,display) VALUES($1,$2,'class_groups',$3,$4,'{}')`, value.NewID(), i.ID, n+1, map[string]string{"Nama Rombel": fmt.Sprintf("7-%02d", n), "Tingkat": "7", "Tahun Ajaran": "2026/2027"})
			}
		}
		for n := 1; n <= 405; n++ {
			if source == "client_submission" && n > 400 || source == "correction" && (n <= 385 || n > 395 && n <= 400) {
				continue
			}
			cells := map[string]string{"Nama Lengkap": fmt.Sprintf("Siswa %03d", n), "NIS": fmt.Sprint(n + 1000), "Jenis Kelamin": "male", "Tanggal Lahir": "2014-01-01"}
			if n <= 403 {
				cells["Rombel"] = fmt.Sprintf("7-%02d", 1+n%12)
			}
			excluded := source == "client_submission" && n > 385
			b.Queue(`INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,display,excluded,issues) VALUES($1,$2,'students',$3,$4,'{}',$5,CASE WHEN $5 THEN '[{"Code":"invalid-date"}]'::jsonb ELSE '[]'::jsonb END)`, value.NewID(), i.ID, n+1, cells, excluded)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Validate(ctx, i.JobID); err != nil {
		t.Fatal(err)
	}
	i, err = s.Get(ctx, i.ID)
	if err != nil || i.Status != "ready" {
		t.Fatal("preview", i.Counts, err)
	}
	approved, err := s.Approve(ctx, a.Approval{ID: i.ID, Version: i.Version, Key: i.ID.String(), Hash: i.ID.String(), Digest: i.Digest, At: now, Acknowledge: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Validate(ctx, approved.JobID); err != nil {
		t.Fatal(err)
	}
}
