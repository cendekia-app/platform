//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/job"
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

type importQuota struct {
	entitlement.Service
	max int32
}

func (q *importQuota) CheckStudentQuota(_ context.Context, n, adding int32, _ value.Date) error {
	if adding < 1 {
		return fmt.Errorf("adding must be positive")
	}
	if n+adding > q.max {
		return &entitlement.QuotaError{Limit: q.max, Active: n, Adding: adding}
	}
	return nil
}
func TestOwnerPreview(t *testing.T) {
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
	if levels, e := grades.ImportGradeLevels(ctx); e != nil || len(levels) != 1 || levels[0] != "7" {
		t.Fatalf("grade lookup %v", e)
	}
	q := job.NewLocalQueue(log)
	f := &files{scope: scope}
	store := postgres.Store{Authority: allowed(), Audit: audit.NewService(pool), Pool: pool, Claims: f, Objects: f, People: p, Roster: r}
	v := a.Validation{Repository: store, Queue: q, Clock: clock}
	v.Register()
	date, _ := value.ParseDate("2026-01-01")
	req := a.Submission{Key: "owner", Hash: "hash", UploadID: value.NewID(), Name: "x.csv", Kind: "students", SemesterID: &sem, Source: "client_submission", Provenance: a.Provenance{Origin: "emis", Namespace: "nsm", Identifier: "001234567890", Extracted: date, Revision: "1"}}
	seed := func(rows []a.Row) a.Import {
		req.ID = value.NewID()
		req.JobID = value.NewID()
		req.Key = req.ID.String()
		req.Created = clock.Now()
		req.Expires = clock.Now().Add(7 * 24 * time.Hour)
		i, err := store.Create(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		e = db.InTenantBatch(ctx, pool, func(b *pgx.Batch) {
			b.Queue("DELETE FROM importer.import_row WHERE import_id=$1", i.ID)
			for _, row := range rows {
				b.Queue(`INSERT INTO importer.import_row(id,import_id,sheet,row_number,cells,display) VALUES ($1,$2,$3,$4,$5,'{}')`, value.NewID(), i.ID, row.Sheet, row.Number, row.Cells)
			}
		})
		if e != nil {
			t.Fatal(e)
		}
		if e = store.Validate(ctx, i.JobID); e != nil {
			t.Fatal(e)
		}
		got, e := store.Get(ctx, i.ID)
		if e != nil {
			t.Fatal(e)
		}
		return got
	}
	data := []a.Row{
		{Sheet: "staff", Number: 2, Cells: map[string]string{"Nama Lengkap": "Contoh Guru", "Jenis Kelamin": "female", "Jabatan": "teacher", "Email": "synthetic@example.invalid"}},
		{Sheet: "class_groups", Number: 2, Cells: map[string]string{"Nama Rombel": "7A", "Tingkat": "7", "Tahun Ajaran": "2026/2027", "Wali Kelas": "synthetic@example.invalid"}},
		{Sheet: "students", Number: 2, Cells: map[string]string{"Nama Lengkap": "Contoh Siswa", "Jenis Kelamin": "male", "Tanggal Lahir": "2014-01-01", "NIS": "1001", "NISN": "0161234567", "Rombel": "7A"}},
		{Sheet: "guardians", Number: 2, Cells: map[string]string{"Nama Wali": "Contoh Wali", "Hubungan": "mother", "NIS Siswa": "1001", "Wali Utama": "true"}},
	}
	school := checkWorkbook(t, ctx, store, clock, req)
	got := seed(data)
	if got.Status != "ready" || got.Counts["students"]["create"] != 1 {
		t.Fatalf("preview status %s counts %v", got.Status, got.Counts)
	}
	for _, table := range []string{"people.staff", "people.student", "people.guardian", "roster.class_group", "roster.enrolment", "roster.placement"} {
		var n int
		if e = d.Owner.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n); e != nil || n != 0 {
			t.Fatalf("trial leaked %s %v", table, e)
		}
	}
	_, e = v.Recheck(ctx, got.ID, got.Version, []a.Ref{{Sheet: "students", Number: 2}}, true)
	if e != nil {
		t.Fatal(e)
	}
	q.Wait()
	list, e := store.Rows(ctx, got.ID, a.Filter{Sheet: "guardians", Outcome: "error", Limit: 10})
	if e != nil || len(list) != 1 || list[0].Issues[0].Code != "reference-not-found" {
		t.Fatalf("missing dependent issue %v", e)
	}
	dup := data[2]
	dup.Number = 3
	dup.Cells = map[string]string{"NISN": "0161234567", "NIS": "1002", "Nama Lengkap": "Siswa Dua", "Tanggal Lahir": "2014-01-01", "Jenis Kelamin": "male"}
	if i := seed([]a.Row{data[2], dup}); i.Counts["students"]["error"] != 2 {
		t.Fatal("duplicate pair")
	}
	second := data[3]
	second.Number = 3
	if i := seed(append(slices.Clone(data), second)); i.Counts["guardians"]["error"] != 2 {
		t.Fatal("multiple primary")
	}
	if i := seed([]a.Row{data[2], data[3]}); i.Counts["students"]["error"] != 1 {
		t.Fatal("missing group")
	}
	checkReplay(t, ctx, pool, p, r, sem)
	checkLargeCSV(t, ctx, store, clock, req)
	// The foundation cap includes another school's students, but its identifiers cannot resolve here.
	otherUnit := value.NewID()
	exec("INSERT INTO people.active_student_total(unit_id,foundation_id,active) VALUES ($1,$2,990)", otherUnit, scope.Foundation)
	exec(`INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,nis,admission_kind,status_since)
 SELECT gen_random_uuid(),$1,$2,'Siswa Contoh','siswa contoh','male','2014-01-01',i::text,'new','2027-01-04'
 FROM generate_series(1001,1990) i`, otherUnit, scope.Foundation)
	if i := seed([]a.Row{data[3]}); i.Counts["guardians"]["error"] != 1 {
		t.Fatal("guardian resolved another unit's student")
	}
	var more []a.Row
	for n := int32(2); n < 22; n++ {
		more = append(more, a.Row{Sheet: "students", Number: n, Cells: map[string]string{"NIS": fmt.Sprint(1000 + n), "Nama Lengkap": fmt.Sprintf("Siswa %d", n), "Jenis Kelamin": "male", "Tanggal Lahir": "2014-01-01"}})
	}
	if i := seed(more); i.Status != "has_errors" || len(i.Issues) != 1 || i.Issues[0].Code != "student-quota-exceeded" {
		t.Fatal("quota")
	}
	exec("DELETE FROM people.active_student_total WHERE unit_id=$1", otherUnit)
	checkCommit(t, ctx, store, clock, school, seed(data), scope.Unit)
	checkCandidateCommits(t, ctx, store, clock, seed)
	// The commit above gave student 1002 this verified number. A guardian file may name the child by it alone.
	if i := seed([]a.Row{{Sheet: "guardians", Number: 2, Cells: map[string]string{"Nama Wali": "Wali Baru", "Hubungan": "father", "NISN Siswa": "0161234567"}}}); i.Counts["guardians"]["create"] != 1 {
		t.Fatalf("guardian by NISN %v", i.Counts)
	}
	update := seed([]a.Row{{Sheet: "students", Number: 2, Cells: map[string]string{"Nama Lengkap": "Siswa 3", "NIS": "1003", "Jenis Kelamin": "male", "Tanggal Lahir": "2014-01-12", "Alamat": "Alamat baru"}}})
	checkConcurrentField(t, ctx, store, clock, update)

}

func checkReplay(t *testing.T, ctx context.Context, pool *pgxpool.Pool, p people.Service, r roster.Service, sem value.ID) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err = db.ScopeTx(ctx, tx); err != nil {
		t.Fatal(err)
	}
	birth, _ := value.ParseDate("2014-01-01")
	student := people.StudentRow{Row: 2, NIS: "1001", FullName: "Contoh Siswa", Gender: "male", BirthDate: birth, Address: "Alamat awal"}
	apply := func(row people.StudentRow, action string) people.RowOutcome {
		t.Helper()
		result, e := p.ImportStudents(ctx, tx, []people.StudentRow{row})
		if e != nil || len(result) != 1 || result[0].Action != action {
			t.Fatalf("expected %s, result %v err %v", action, result, e)
		}
		return result[0]
	}
	created := apply(student, "created")
	if _, err = tx.Exec(ctx, "UPDATE people.student SET nisn='0161234567' WHERE id=$1", created.RecordID); err != nil {
		t.Fatal(err)
	}
	student.Address = "Alamat kedua"
	if got := apply(student, "updated"); !slices.Equal(got.ChangedFields, []string{"address"}) {
		t.Fatal("address change")
	}
	student.Address = ""
	apply(student, "unchanged")
	var kept bool
	if err = tx.QueryRow(ctx, "SELECT address='Alamat kedua' AND nisn='0161234567' FROM people.student WHERE id=$1", created.RecordID).Scan(&kept); err != nil || !kept {
		t.Fatalf("blank erased address or NISN %v", err)
	}
	student.NIS = ""
	if got := apply(student, "created"); len(got.Issues) != 1 || got.Issues[0].Code != "possible-duplicate" {
		t.Fatal("missing duplicate warning")
	}
	groups, e := r.ImportClassGroups(ctx, tx, []roster.ClassGroupRow{{Row: 2, Name: "7A", SchoolYearName: "2026/2027", GradeLevel: "7"}, {Row: 3, Name: "7B", SchoolYearName: "2026/2027", GradeLevel: "7"}})
	if e != nil || len(groups) != 2 {
		t.Fatalf("groups %v", e)
	}
	for i, name := range []string{"7A", "7B"} {
		placed, e := r.ImportPlacements(ctx, tx, []roster.PlacementRow{{Row: 2, StudentID: *created.RecordID, SemesterID: sem, ClassGroupName: name}})
		if e != nil || len(placed) != 1 || placed[0].Action == "rejected" {
			t.Fatalf("placement %v %v", placed, e)
		}
		if i == 1 && (len(placed[0].Issues) != 1 || placed[0].Issues[0].Code != "class-change") {
			t.Fatal("missing class change warning")
		}
		var from string
		if e = tx.QueryRow(ctx, "SELECT effective_from::text FROM roster.placement WHERE class_group_id=$1", groups[i].RecordID).Scan(&from); e != nil || from != []string{"2027-01-04", "2027-02-01"}[i] {
			t.Fatalf("placement date %s %v", from, e)
		}
	}
}

type studentCSV struct{ postgres.Objects }

func (studentCSV) OpenImport(context.Context, string) (io.ReadCloser, error) {
	var csv strings.Builder
	csv.WriteString("Nama Lengkap,Jenis Kelamin,Tanggal Lahir,NIS\n")
	for i := range 1000 {
		fmt.Fprintf(&csv, "Siswa Contoh %d,L,12 Januari 2014,%d\n", i, i+1000)
	}
	return io.NopCloser(strings.NewReader(csv.String())), nil
}

func checkLargeCSV(t *testing.T, ctx context.Context, store postgres.Store, clock value.Clock, req a.Submission) {
	t.Helper()
	store.Objects = studentCSV{store.Objects}
	queue := job.NewLocalQueue(slog.New(slog.DiscardHandler))
	validation := a.Validation{Repository: store, Queue: queue, Clock: clock}
	validation.Register()
	req.Key = "large"
	start := time.Now()
	i, e := validation.Start(ctx, req)
	if e != nil {
		t.Fatal(e)
	}
	queue.Wait()
	got, e := store.Get(ctx, i.ID)
	if e != nil || got.Status != "ready" || got.Counts["students"]["create"] != 1000 {
		t.Fatalf("large CSV %v %s %v", e, got.Status, got.Counts)
	}
	t.Logf("1,000 students parsed, queued, validated and staged in %s", time.Since(start))
}

func checkCommit(t *testing.T, ctx context.Context, s postgres.Store, clock value.Clock, school, other a.Import, unit value.ID) {
	t.Helper()
	s.Audit = audit.NewService(s.Pool)
	s.Clock = clock
	s.DigestKey = make([]byte, 32)
	approval := func(i a.Import) a.Approval {
		return a.Approval{ID: i.ID, Version: i.Version, Key: i.ID.String(), Hash: i.ID.String(), Digest: i.Digest, At: clock.Now(), Acknowledge: true}
	}
	first, e := s.Approve(ctx, approval(school))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.Approve(ctx, approval(other)); !errors.Is(e, a.ErrInProgress) {
		t.Fatalf("second commit %v", e)
	}
	if e = s.Validate(ctx, first.JobID); e != nil {
		t.Fatal(e)
	}
	got, e := s.Get(ctx, first.ID)
	if e != nil || got.Status != "committed" {
		t.Fatalf("commit %s %v %v", got.Status, got.Counts, e)
	}
	replay, e := s.Approve(ctx, approval(school))
	if e != nil || !replay.Replayed || replay.JobID != first.JobID {
		t.Fatal("commit replay")
	}
	if e = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var entries int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action='importer.import.commit' AND target_id=$1 AND changes @> '[{"field":"created","new":314}]'`, school.ID).Scan(&entries); err != nil || entries != 1 {
			t.Fatalf("missing import audit counts %d %v", entries, err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action LIKE 'people.%' OR action LIKE 'roster.%'`).Scan(&entries); err != nil || entries < 314 {
			t.Fatalf("per-record audit %d %v", entries, err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action='roster.enrolment.create'`).Scan(&entries); err != nil || entries != 120 {
			t.Errorf("placement audit count %d %v", entries, err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action='roster.class_group.create' AND changes<>'[]'::jsonb`).Scan(&entries); err != nil || entries != 4 {
			t.Errorf("class change count %d %v", entries, err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM audit.entry WHERE action='importer.import.commit' AND target_id=$1 AND changes @> '[{"field":"labelSupplied","new":true},{"field":"counts.students.create","new":120},{"field":"counts.class_groups.create","new":4}]' AND changes::text NOT LIKE '%Data Sekolah%'`, school.ID).Scan(&entries); err != nil || entries != 1 {
			t.Errorf("sheet audit count %d %v", entries, err)
		}
		for table, want := range map[string]int{"people.student": 120, "people.staff": 10, "people.guardian_link": 180, "roster.class_group": 4, "roster.placement": 120, "importer.import_key": 314, "importer.outbox": 1} {
			var count int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+table+" WHERE unit_id=$1", unit).Scan(&count); err != nil || count != want {
				t.Fatalf("%s %d %v", table, count, err)
			}
		}
		_, err := tx.Exec(ctx, "UPDATE people.student SET nisn='0161234567' WHERE nis='1002'")
		return err
	}); e != nil {
		t.Fatal(e)
	}
	queue := job.NewLocalQueue(slog.New(slog.DiscardHandler))
	v := a.Validation{Repository: s, Queue: queue, Clock: clock}
	v.Register()
	disconnected, cancel := context.WithCancel(ctx)
	stale, e := v.Commit(disconnected, approval(other))
	cancel()
	if e != nil {
		t.Fatal(e)
	}
	queue.Wait()
	j, e := s.Job(ctx, stale.JobID)
	if e != nil || j.Code != "preview-stale" {
		t.Fatalf("stale job %v %s", e, j.Code)
	}
	refreshed, e := s.Get(ctx, other.ID)
	if e != nil || refreshed.Status != "has_errors" || refreshed.Counts["students"]["error"] != 1 {
		t.Fatal("stale identifier collision was not rejected")
	}
	if e = pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		var n int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM people.staff").Scan(&n); err != nil || n != 10 {
			t.Fatal("partial commit")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}

func checkConcurrentField(t *testing.T, ctx context.Context, s postgres.Store, clock value.Clock, i a.Import) {
	t.Helper()
	if i.Counts["students"]["update"] != 1 {
		t.Fatal("expected update")
	}
	s.Clock, s.Audit, s.DigestKey = clock, audit.NewService(s.Pool), make([]byte, 32)
	j, e := s.Approve(ctx, a.Approval{ID: i.ID, Version: i.Version, Key: i.ID.String(), Hash: i.ID.String(), Digest: i.Digest, At: clock.Now(), Acknowledge: true})
	if e != nil {
		t.Fatal(e)
	}
	e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) { b.Queue("UPDATE people.student SET full_name='Siswa berubah' WHERE nis='1003'") })
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Validate(ctx, j.JobID); e != nil {
		t.Fatal(e)
	}
	jobState, e := s.Job(ctx, j.JobID)
	if e != nil || jobState.Code != "preview-stale" {
		t.Fatal("changed field silently overwritten", jobState.Code, e)
	}
	e = db.InTenantBatch(ctx, s.Pool, func(b *pgx.Batch) {
		b.Queue("SELECT full_name='Siswa berubah' AND coalesce(address,'')='' FROM people.student WHERE nis='1003'").QueryRow(func(row pgx.Row) error {
			var preserved bool
			if err := row.Scan(&preserved); err != nil {
				return err
			}
			if !preserved {
				return errors.New("stale update escaped rollback")
			}
			return nil
		})
	})
	if e != nil {
		t.Fatal(e)
	}
}

func checkCandidateCommits(t *testing.T, ctx context.Context, s postgres.Store, clock value.Clock, seed func([]a.Row) a.Import) {
	t.Helper()
	s.DigestKey = make([]byte, 32)
	s.Clock = clock
	// The latest number counts: a return to an earlier one is a new correction.
	for i, nik := range []string{"", "1111222233334444", "1111222233334444", "1111222233335555", "1111222233334444"} {
		rows := []a.Row{
			{Sheet: "staff", Number: 2, Cells: map[string]string{"Nama Lengkap": "Guru 0", "Jenis Kelamin": "female", "Email": "guru0@example.invalid", "Jabatan": "teacher", "NIK": nik}},
			{Sheet: "guardians", Number: 2, Cells: map[string]string{"Nama Wali": "Wali 0", "NIS Siswa": "1000", "Hubungan": "mother", "No. HP Wali": "+628123450000", "NIK Wali": nik}},
			{Sheet: "students", Number: 2, Cells: map[string]string{"Nama Lengkap": "Siswa 3", "NIS": "1003", "Jenis Kelamin": "male", "Tanggal Lahir": "2014-01-12", "NIK": nik}},
		}
		preview := seed(rows)
		want := "update"
		if i == 0 || i == 2 {
			want = "unchanged"
		}
		for _, sheet := range []string{"staff", "guardians", "students"} {
			if preview.Counts[sheet][want] != 1 {
				t.Errorf("candidate round %d %s want %s got %v", i, sheet, want, preview.Counts)
			}
		}
		accepted, err := s.Approve(ctx, a.Approval{ID: preview.ID, Version: preview.Version, Key: preview.ID.String(), Hash: preview.ID.String(), Digest: preview.Digest, At: clock.Now(), Acknowledge: true})
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Validate(ctx, accepted.JobID); err != nil {
			t.Fatal(err)
		}
		got, err := s.Get(ctx, preview.ID)
		if err != nil || got.Status != "committed" {
			t.Fatal("candidate commit", got.Status, err)
		}
	}
	if err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error {
		if e := db.ScopeTx(ctx, tx); e != nil {
			return e
		}
		for _, kind := range []string{"staff", "guardian", "student"} {
			var candidates, entries int
			if e := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM people.identifier_candidate WHERE entity_kind=$1 AND namespace='nik'),
 (SELECT count(*) FROM audit.entry WHERE action=$2 AND changes='[{"field":"nik","secret":true}]'::jsonb)`, kind, "people."+kind+".update").Scan(&candidates, &entries); e != nil {
				return e
			}
			if candidates != 3 || entries != 3 {
				t.Errorf("%s candidates %d audit %d", kind, candidates, entries)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
