//go:build e2e

package live

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// A single school with 40 registers, class collections and a cash close (0030).
// Run with -parallel=20. Each teacher handles just their own class.
func TestLiveSchoolDay(t *testing.T) {
	if os.Getenv(modeEnv) == "" {
		t.Skip("set CDK_LIVE=test")
	}
	term := releaseCalendar(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	day := term.today
	for day.MidnightUTC().Weekday() != time.Monday {
		day = day.AddDays(1)
	}
	clock := &yearClock{}
	clock.move(day)
	idp := newIdentity(t)
	api := serveAPI(t, d, idp, fx.Replace(fx.Annotate(clock, fx.As(new(value.Clock)))))
	out := school{accounts: make(map[string]value.ID)}
	p := packSchool{calendar: term, foundation: "Yayasan Contoh", institution: "Perguruan Contoh", name: "SD Contoh", level: "sd",
		flags: []string{"attendance.daily_register", "finance.cash_custody", "finance.day_close"},
		staff: []packStaff{{"office", "Rani Operator", "operator", "operator"}, {"treasurer", "Dewi Bendahara", "treasurer", "treasurer"}}}
	for i := range 58 {
		role := "teacher"
		if i < 40 {
			role = "homeroom_teacher"
		}
		p.staff = append(p.staff, packStaff{fmt.Sprint(i), fmt.Sprintf("Guru Contoh %02d", i+1), "teacher", role})
	}
	s := seedPack(t, d, api, idp, &out, p)
	classes := seedSchoolDay(t, d, s, out, day)
	t.Run("attendance", func(t *testing.T) {
		registers(t, d, s, out, day, classes)
	})
	t.Run("collections", func(t *testing.T) {
		s.t = t
		collections(t, d, s, out, day, classes)
	})
}

func registers(t *testing.T, d *testpg.Database, s packed, out school, day value.Date, classes [40]value.ID) {
	t.Helper()
	type timings struct {
		reads         [5]time.Duration
		submit, retry time.Duration
	}
	var elapsed [40]timings
	start := time.Now()
	t.Run("desks", func(t *testing.T) {
		for i, class := range classes {
			t.Run(fmt.Sprint(i), func(t *testing.T) {
				t.Parallel()
				desk := s.seeder
				desk.t = t
				teacher := out.accounts[fmt.Sprint(i)]
				path := "/attendance/class-groups/" + class.String() + "/register-preview?day=" + day.String()
				var preview map[string]any
				for n := range 5 {
					before := time.Now()
					preview = desk.get(teacher, s.unit, path)
					elapsed[i].reads[n] = time.Since(before)
					if len(preview["pupils"].([]any)) != 25 || preview["accepted"] != nil {
						t.Fatal("expected one unmarked class of 25")
					}
				}
				marks := make([]string, 0, 25)
				for _, row := range preview["pupils"].([]any) {
					marks = append(marks, fmt.Sprintf(`{"studentId":%q,"status":"hadir","late":false}`, row.(map[string]any)["id"]))
				}
				body := fmt.Sprintf(`{"classGroupId":%q,"day":%q,"basis":%q,"marks":[%s]}`, class, day, preview["basis"], strings.Join(marks, ","))
				key := value.NewID().String()
				before := time.Now()
				first := desk.post(teacher, s.unit, "/attendance/registers", body, "Idempotency-Key", key)
				elapsed[i].submit = time.Since(before)
				before = time.Now()
				again := desk.post(teacher, s.unit, "/attendance/registers", body, "Idempotency-Key", key)
				elapsed[i].retry = time.Since(before)
				if first["id"] == nil || first["id"] != again["id"] {
					t.Fatal("replayed register changed")
				}
			})
		}
	})
	if t.Failed() {
		return
	}
	t.Logf("desk wall time %s", time.Since(start))
	var reads, posts, retries []time.Duration
	for _, e := range elapsed {
		reads = append(reads, e.reads[:]...)
		posts = append(posts, e.submit)
		retries = append(retries, e.retry)
	}
	latencies(t, "preview", reads)
	latencies(t, "submit", posts)
	latencies(t, "replay", retries)
	var revisions, pupils int
	if err := d.Owner.QueryRow(t.Context(), `SELECT count(*),coalesce(sum(jsonb_array_length(marks)),0)
 FROM attendance.register_revision WHERE unit_id=$1 AND school_day=$2`, s.unit, day).Scan(&revisions, &pupils); err != nil {
		t.Fatal(err)
	}
	if revisions != 40 || pupils != 1000 {
		t.Fatalf("recorded %d revisions and %d marks", revisions, pupils)
	}
}

func latencies(t *testing.T, op string, samples []time.Duration) {
	t.Helper()
	slices.Sort(samples)
	at := func(p int) time.Duration { return samples[(len(samples)*p+99)/100-1] }
	t.Logf("%s n=%d p50=%s p95=%s p99=%s", op, len(samples), at(50), at(95), at(99))
}

func seedSchoolDay(t *testing.T, d *testpg.Database, s packed, out school, day value.Date) [40]value.ID {
	t.Helper()
	var semester value.ID
	var first value.Date
	if err := d.Owner.QueryRow(t.Context(), "SELECT id,starts_on FROM roster.semester WHERE school_year_id=$1 AND number=1", s.year).Scan(&semester, &first); err != nil {
		t.Fatal(err)
	}
	b := &pgx.Batch{}
	confirmCalendar(b, s.unit, day)
	grade := value.NewID()
	b.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'grade_4','Kelas 4',4)", grade, s.unit)
	var classes [40]value.ID
	for i := range classes {
		class := value.NewID()
		classes[i] = class
		b.Queue("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,$5)", class, s.unit, s.year, grade, fmt.Sprintf("4-%02d", i+1))
		b.Queue(`INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by)
 SELECT $1,$2,$3,staff_id,$4,'assigned','seed' FROM auth.account WHERE id=$5`, value.NewID(), s.unit, class, first, out.accounts[fmt.Sprint(i)])
		for range 25 {
			pupil, enrolment := value.NewID(), value.NewID()
			b.Queue("INSERT INTO people.student(id,unit_id,foundation_id,full_name,name_key,gender,birth_date,admission_kind,status,status_since) VALUES ($1,$2,$3,'Murid Contoh','murid contoh','male','2017-01-01','new','active',$4)", pupil, s.unit, s.foundation, first)
			b.Queue("INSERT INTO roster.enrolment(id,unit_id,student_id,semester_id) VALUES ($1,$2,$3,$4)", enrolment, s.unit, pupil, semester)
			b.Queue("INSERT INTO roster.placement(id,unit_id,enrolment_id,class_group_id,effective_from,recorded_by) VALUES ($1,$2,$3,$4,$5,'seed')", value.NewID(), s.unit, enrolment, class, first)
		}
	}
	ownerExec(t, d, b)
	return classes
}
