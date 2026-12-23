//go:build integration

package postgres_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"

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

	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

func TestPendingNIK(t *testing.T) {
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
	var grades roster.ImportGrades
	quota := &importQuota{max: 1000}
	instance := fx.New(app.Kernel(ctx, cfg, log), mods, fx.Decorate(func() value.Clock { return clock }), fx.Provide(func() entitlement.Service { return quota }), fx.Populate(&p, &r, &grades))
	if e := instance.Start(ctx); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = instance.Stop(ctx) }()
	pool, e := pgxpool.New(ctx, d.AppURL)
	if e != nil {
		t.Fatal(e)
	}
	defer pool.Close()
	key, e := base64.StdEncoding.DecodeString(cfg.PeopleDigestKey)
	if e != nil {
		t.Fatal(e)
	}
	digest := func(v string) []byte { mac := hmac.New(sha256.New, key); mac.Write([]byte(v)); return mac.Sum(nil) }
	other := value.NewID()
	known := "1111222233334444"
	_, e = d.Owner.Exec(ctx, `INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender,nik_ciphertext,nik_key_version,nik_digest,nik_last_four) VALUES(gen_random_uuid(),$1,$2,'Contoh','contoh','male',decode('00','hex'),1,$3,'4444')`, other, scope.Foundation, digest(known))
	if e != nil {
		t.Fatal(e)
	}
	_, e = d.Owner.Exec(ctx, `INSERT INTO people.guardian(id,unit_id,foundation_id,full_name,name_key,nik_digest) VALUES(gen_random_uuid(),$1,$2,'Contoh','contoh',$3)`, other, scope.Foundation, digest("guardian.nik:"+known))
	if e != nil {
		t.Fatal(e)
	}
	student := value.NewID()
	_, e = d.Owner.Exec(ctx, `INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,nis,admission_kind,status_since) VALUES($1,$2,$3,'Siswa','siswa','male','2014-01-01','1001','new','2027-01-01')`, student, scope.Unit, scope.Foundation)
	if e != nil {
		t.Fatal(e)
	}
	for _, trial := range []bool{true, false} {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if err = db.ScopeTx(ctx, tx); err != nil {
			t.Fatal(err)
		}
		checkCandidates(t, ctx, tx, p, student, value.Today(clock), known)
		repeatedLocalRows(t, ctx, tx, p, student, value.Today(clock), known)
		if trial {
			err = tx.Rollback(ctx)
		} else {
			err = tx.Commit(ctx)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}
func checkCandidates(t *testing.T, ctx context.Context, tx pgx.Tx, p people.Service, student value.ID, on value.Date, known string) {
	t.Helper()
	for n, nik := range []string{known, "9999888877776666"} {
		staff, e := p.ImportStaff(ctx, tx, []people.StaffRow{{Row: 2, FullName: "Pegawai", Gender: "male", NIK: nik, Email: fmt.Sprintf("synthetic%d@example.invalid", n), Position: "teacher", StartsOn: on}})
		if e != nil || len(staff) != 1 || staff[0].Action != "created" || len(staff[0].Issues) != 0 {
			t.Error("staff action", n, e)
		}
		guardians, e := p.ImportGuardians(ctx, tx, []people.GuardianRow{{Row: 2, StudentID: student, FullName: fmt.Sprintf("Wali %d", n), NIK: nik, Relationship: "mother"}})
		if e != nil || len(guardians) != 1 || guardians[0].Action != "created" || len(guardians[0].Issues) != 1 || guardians[0].Issues[0].Code != "guardian-unmatched" {
			t.Error("guardian action", n, e)
		}
	}
	for _, kind := range []string{"guardian", "staff"} {
		var count int
		if e := tx.QueryRow(ctx, `SELECT count(*) FROM people.identifier_candidate WHERE entity_kind=$1 AND namespace='nik' AND ciphertext IS NOT NULL AND key_version=1`, kind).Scan(&count); e != nil || count != 2 {
			t.Error("pending candidates", kind, count, e)
		}
	}
}

func repeatedLocalRows(t *testing.T, ctx context.Context, tx pgx.Tx, p people.Service, student value.ID, on value.Date, known string) {
	t.Helper()
	for n, nik := range []string{known, "9999888877776666"} {
		g, err := p.ImportGuardians(ctx, tx, []people.GuardianRow{{Row: 2, StudentID: student, FullName: fmt.Sprintf("Wali %d", n), NIK: nik, Relationship: "mother"}})
		if err != nil || len(g) != 1 || g[0].Action != "unchanged" {
			t.Errorf("repeat guardian %d %v", n, err)
		}
	}
	only := []people.StaffRow{{Row: 2, FullName: "Pegawai Kedua", Gender: "male", NIK: known, Position: "teacher", StartsOn: on}}
	for i := range 2 {
		out, err := p.ImportStaff(ctx, tx, only)
		if err != nil || len(out) != 1 || i == 1 && out[0].Action != "rejected" {
			t.Errorf("ambiguous staff %d %v", i, err)
		}
	}
	var guardians, links, staff int
	if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM people.guardian WHERE unit_id=tenancy.current_unit()),(SELECT count(*) FROM people.guardian_link),(SELECT count(*) FROM people.staff WHERE unit_id=tenancy.current_unit())`).Scan(&guardians, &links, &staff); err != nil || guardians != 2 || links != 2 || staff != 3 {
		t.Errorf("local rows %d %d %d %v", guardians, links, staff, err)
	}
}
