//go:build e2e

package live

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedClosing adds a second foundation with two units whose school year ended yesterday, one per screen width, for the
// year rollover. The other specs' school stays as it is.
func seedClosing(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	s := seeder{t, api, idp}
	foundation, institution, operatorStaff := value.NewID(), value.NewID(), value.NewID()
	out.closing = [2]value.ID{value.NewID(), value.NewID()}
	b := &pgx.Batch{}
	b.Queue("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Contoh Naik')", foundation)
	b.Queue("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Perguruan Contoh Naik',$2)", institution, foundation)
	for i, unit := range out.closing {
		b.Queue("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,$2,$3,'sd')", unit, fmt.Sprintf("SD Contoh Naik %d", i+1), institution)
	}
	b.Queue("INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) VALUES($1,'2026-01-01',$2,$3)", foundation, value.NewID(), value.NewID())
	ownerExec(t, d, b)
	entitle(t, d, foundation, out.closing[:])

	// The principal may open a year only 48 hours after it was first submitted. The spec cannot wait, so this database
	// dates every first submission two days back.
	b = &pgx.Batch{}
	b.Queue(`CREATE FUNCTION public.submitted_earlier() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.first_submitted_at IS NULL AND NEW.first_submitted_at IS NOT NULL THEN
        NEW.first_submitted_at := NEW.first_submitted_at - interval '49 hours';
    END IF;
    RETURN NEW;
END $$`)
	b.Queue("CREATE TRIGGER submitted_earlier BEFORE UPDATE ON roster.rollover_plan FOR EACH ROW EXECUTE FUNCTION public.submitted_earlier()")
	ownerExec(t, d, b)

	accounts := map[string]value.ID{"closing_operator": value.NewID(), "closing_principal": value.NewID()}
	principalStaff := value.NewID()
	today := value.Today(value.SystemClock{})
	start := value.DateFromUTC(today.MidnightUTC().AddDate(-1, 0, 0))
	end, second := today.AddDays(-1), start.AddDays(180)
	b = &pgx.Batch{}
	for _, p := range []struct {
		role, name, position string
		staff                value.ID
	}{{"operator", "Nani Operator", "operator", operatorStaff}, {"principal", "Hadi Kepala Sekolah", "principal", principalStaff}} {
		id := accounts["closing_"+p.role]
		out.accounts["closing_"+p.role] = id
		b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,$4,lower($4),'female')", p.staff, out.closing[0], foundation, p.name)
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,'staff',$3,$4)", id, id.String(), p.staff, foundation)
		for _, unit := range out.closing {
			b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,$5,$6)", value.NewID(), unit, p.staff, foundation, p.position, start)
			b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)", unit, id, foundation)
			b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, id, p.role)
		}
	}
	ownerExec(t, d, b)

	operator := accounts["closing_operator"]
	for _, unit := range out.closing {
		d.ClearSavings(t, unit)
		year, first, last := value.NewID(), value.NewID(), value.NewID()
		b = &pgx.Batch{}
		from := start.MidnightUTC().Year()
		b.Queue("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,$3,$4,$5,'active')", year, unit, fmt.Sprintf("%d/%d", from, from+1), start, end)
		b.Queue("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)", first, unit, year, start, second.AddDays(-1), last, second, end)
		b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('roster.rollover',$1,true)", unit)
		grades := map[int]value.ID{}
		for n := 4; n <= 6; n++ {
			grades[n] = value.NewID()
			b.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,$4,$5)", grades[n], unit, fmt.Sprintf("grade_%d", n), fmt.Sprintf("Kelas %d", n), n)
		}
		ownerExec(t, d, b)
		for _, c := range []struct {
			grade    int
			students []string
		}{{4, []string{"Alma Prasetyo", "Beni Kurniawan"}}, {5, []string{"Cahya Wibawa"}}, {6, []string{"Dinar Hapsari", "Eko Susanto"}}} {
			teacher := s.create(operator, unit, "/people/staff", fmt.Sprintf(`{"fullName":"Wali Kelas %d","gender":"female","assignment":{"position":"teacher","startsOn":%q}}`, c.grade, start))
			// A class cannot be added after the year's last day, so these come from before it.
			class := value.NewID()
			b = &pgx.Batch{}
			b.Queue("INSERT INTO roster.class_group(id,unit_id,school_year_id,grade_level_id,name) VALUES ($1,$2,$3,$4,$5)", class, unit, year, grades[c.grade], fmt.Sprintf("%dA", c.grade))
			b.Queue("INSERT INTO roster.homeroom_assignment(id,unit_id,class_group_id,staff_id,effective_from,reason,recorded_by) VALUES ($1,$2,$3,$4,$5,'assigned','seed')", value.NewID(), unit, class, teacher, start)
			ownerExec(t, d, b)
			for _, name := range c.students {
				student := s.create(operator, unit, "/people/students", fmt.Sprintf(`{"fullName":%q,"gender":"female","birthDate":"2016-03-04","admission":{"kind":"new"}}`, name))
				s.create(operator, unit, "/roster/enrolments", fmt.Sprintf(`{"studentId":%q,"semesterId":%q,"classGroupId":%q,"effectiveFrom":%q}`, student, last, class, second))
			}
			// They have been here all year, so they may graduate on a day before today.
			b = &pgx.Batch{}
			b.Queue("UPDATE people.student SET status_since=$2 WHERE unit_id=$1", unit, start)
			ownerExec(t, d, b)
		}
	}
}
