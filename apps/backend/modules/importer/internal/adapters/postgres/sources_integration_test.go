//go:build integration

package postgres_test

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/export"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/importer/internal/adapters/postgres"
	a "github.com/cendekia-app/platform/apps/backend/modules/importer/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

type exportsIn struct {
	fx.In
	Sources []export.Source `group:"export.sources"`
}

type teacher struct {
	access.Service
	group value.ID
}

func (t *teacher) Filter(ctx context.Context, _ string, _ value.Date) (access.Filter, error) {
	if !authz.NeedsFreshReads(ctx) {
		return access.Filter{}, access.ErrForbidden
	}
	return access.Filter{ClassGroups: []value.ID{t.group}}, nil
}
func (t *teacher) Can(context.Context, string, access.Target) error {
	if t.group != value.SystemActor {
		return access.ErrForbidden
	}
	return nil
}
func (*importQuota) Check(context.Context, string, bool) error { return nil }

func TestOwnerExports(t *testing.T) {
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
	var inputs exportsIn
	grants := &teacher{}
	quota := &importQuota{max: 1000}
	instance := fx.New(app.Kernel(ctx, cfg, log), mods, fx.Decorate(func() value.Clock { return clock }), fx.Provide(func() entitlement.Service { return quota }), fx.Provide(func() access.Service { return grants }), fx.Populate(&p, &r, &inputs))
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
	var group value.ID
	e = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		groups, err := r.ImportClassGroups(ctx, tx, []roster.ClassGroupRow{{Row: 2, Name: "7A", GradeLevel: "7", SchoolYearName: "2026/2027"}, {Row: 3, Name: "7B", GradeLevel: "7", SchoolYearName: "2026/2027"}})
		if err != nil || len(groups) != 2 || groups[0].RecordID == nil {
			return errors.New("seed classes")
		}
		group = *groups[0].RecordID
		birth, _ := value.ParseDate("2014-01-01")
		rows := make([]people.StudentRow, 120)
		for i := range rows {
			rows[i] = people.StudentRow{Row: int32(i + 2), NIS: fmt.Sprint(i + 1001), BirthDate: birth, Gender: "male", FullName: fmt.Sprintf("Contoh %03d", 120-i)}
		}
		results, err := p.ImportStudents(ctx, tx, rows)
		if err != nil || len(results) != 120 {
			return errors.New("seed students")
		}
		for i, name := range []string{"7A", "7B"} {
			if results[i].RecordID == nil {
				return errors.New("rejected student")
			}
			out, e := r.ImportPlacements(ctx, tx, []roster.PlacementRow{{Row: 2, StudentID: *results[i].RecordID, SemesterID: sem, ClassGroupName: name}})
			if e != nil || len(out) != 1 || out[0].Action == "rejected" {
				return errors.New("seed placements")
			}
		}
		return nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if len(inputs.Sources) != 5 {
		t.Fatal("source registrations", len(inputs.Sources))
	}
	sources := map[string]export.Source{}
	for _, src := range inputs.Sources {
		sources[src.Name()] = src
	}
	for _, name := range []string{"people.guardians", "people.staff"} {
		if e = sources[name].Rows(ctx, nil, func([]any) error { return errors.New("unexpected record") }); e != nil {
			t.Fatal(name, e)
		}
	}
	verifyStudents(t, ctx, sources["people.students"])
	grants.group = group
	ctx = authz.FreshReads(ctx)
	for _, name := range []string{"roster.class_groups", "roster.enrolments"} {
		data, count, err := a.WriteExport(ctx, sources[name], a.ExportRequest{Format: "csv"})
		if err != nil || count != 1 || !bytes.Contains(data, []byte("7A")) || bytes.Contains(data, []byte("7B")) {
			t.Fatal(name, count, err)
		}
	}
	svc := a.Exports{Rollout: func(context.Context, value.ID) bool { return true }, ExportStore: postgres.Store{Authority: allowed()}, Sources: inputs.Sources, Auth: authz.Func(func(_ context.Context, p string) error {
		if p == "people.student.list" {
			return authz.ErrForbidden
		}
		return nil
	})}
	if _, e = svc.Start(ctx, "denied", a.ExportRequest{Source: "people.students", Format: "csv"}); !errors.Is(e, a.ErrForbidden) {
		t.Fatal("teacher student list", e)
	}
	if _, e = svc.Start(ctx, "bad", a.ExportRequest{Source: "roster.enrolments", Format: "csv", Filters: map[string]string{"classGroupId": "invalid"}}); !errors.Is(e, a.ErrFilter) {
		t.Fatal("invalid class filter", e)
	}
}

func verifyStudents(t *testing.T, ctx context.Context, src export.Source) {
	t.Helper()
	data, n, e := a.WriteExport(ctx, src, a.ExportRequest{Format: "xlsx", Filters: map[string]string{"status": "active"}})
	if e != nil || n != 120 {
		t.Fatal("student count", n, e)
	}
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		t.Fatal(e)
	}
	file, e := z.Open("xl/worksheets/sheet1.xml")
	if e != nil {
		t.Fatal(e)
	}
	defer func() { _ = file.Close() }()
	raw, e := io.ReadAll(file)
	if e != nil {
		t.Fatal(e)
	}
	sheet := string(raw)
	if !strings.Contains(sheet, "Nama lengkap") {
		t.Fatal("header")
	}
	for i := 1; i <= 120; i++ {
		var found bool
		_, sheet, found = strings.Cut(sheet, fmt.Sprintf("Contoh %03d", i))
		if !found {
			t.Fatal("student order", i)
		}
	}
}
