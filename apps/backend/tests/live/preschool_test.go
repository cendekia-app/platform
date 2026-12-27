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

// seedPreschool adds a kindergarten of its own foundation with two classes of one teacher, a subject reported in words
// and one guardian for each screen width who may open the portal. The other specs' schools stay as they are.
func seedPreschool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	s := seeder{t, api, idp}
	foundation, institution, unit := value.NewID(), value.NewID(), value.NewID()
	year, semester, notice, purpose := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	out.preschool = unit
	today := value.Today(value.SystemClock{})
	start, end := today.AddDays(-120), today.AddDays(120)
	b := &pgx.Batch{}
	b.Queue("INSERT INTO org.foundation(id,name) VALUES($1,'Yayasan Contoh Tunas')", foundation)
	b.Queue("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,'Perguruan Contoh Tunas',$2)", institution, foundation)
	b.Queue("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,'TK Contoh Tunas',$2,'tk')", unit, institution)
	b.Queue("INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) VALUES($1,'2026-01-01',$2,$3)", foundation, value.NewID(), value.NewID())
	b.Queue("INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key) VALUES($1,$2,1,$3,'Pemberitahuan',repeat('x',100),'seed','n')", notice, foundation, start)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'mobile_view','Melihat data anak','Wali melihat data anaknya','p')", purpose, foundation)
	b.Queue("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,$3,$4,$5,'active')", year, unit, fmt.Sprintf("%d/%d", start.MidnightUTC().Year(), start.MidnightUTC().Year()+1), start, end)
	b.Queue("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)", semester, unit, year, start, today.AddDays(30), value.NewID(), today.AddDays(31), end)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('preschool.daily_care',$1,true),('grading.report_cards',$1,true),('access.family_portal',$1,true)", unit)
	ownerExec(t, d, b)
	d.ClearSavings(t, unit)
	entitle(t, d, foundation, []value.ID{unit})
	b = &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'preschool',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	staff := map[string]value.ID{}
	for _, p := range []struct{ account, name, position, role string }{
		{"tk_operator", "Lilis Operator", "operator", "operator"}, {"tk_teacher", "Nia Guru Kelas", "teacher", "homeroom_teacher"},
	} {
		account := value.NewID()
		staff[p.account], out.accounts[p.account] = value.NewID(), account
		b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,$4,lower($4),'female')", staff[p.account], unit, foundation, p.name)
		b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,$5,$6)", value.NewID(), unit, staff[p.account], foundation, p.position, start)
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,'staff',$3,$4)", account, account.String(), staff[p.account], foundation)
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)", unit, account, foundation)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, account, p.role)
	}
	ownerExec(t, d, b)

	operator := out.accounts["tk_operator"]
	subject := s.create(operator, unit, "/academic/subjects", `{"code":"perkembangan","name":"Perkembangan anak","category":"general","reporting":"narrative","position":1}`)
	number := 0
	for i, c := range []struct {
		name     string
		portal   string // the account of the first child's guardian
		students [][2]string
	}{
		{"TK A", "tk_guardian", [][2]string{{"Arka Wijaya", "Ratih Wijaya"}, {"Naura Salsabila", "Dian Salsabila"}, {"Rafa Hidayat", "Yanti Hidayat"}, {"Zahra Amelia", "Mira Amelia"}}},
		{"TK B", "tk_second_guardian", [][2]string{{"Bayu Kurnia", "Wulan Kurnia"}, {"Kayla Putri", "Nani Putri"}, {"Raka Mahesa", "Sinta Mahesa"}}},
	} {
		grade := value.NewID()
		b = &pgx.Batch{}
		b.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,$4,$5)", grade, unit, fmt.Sprintf("tk_%d", i+1), c.name, i+1)
		ownerExec(t, d, b)
		class := s.create(operator, unit, "/roster/class-groups", fmt.Sprintf(`{"schoolYearId":%q,"gradeLevelId":%q,"name":%q,"homeroomStaffId":%q}`, year, grade, c.name, staff["tk_teacher"]))
		b = &pgx.Batch{}
		b.Queue("UPDATE roster.homeroom_assignment SET effective_from=$2 WHERE class_group_id=$1", class, start)
		ownerExec(t, d, b)
		s.call(http.MethodPut, operator, unit, "/academic/classes/"+class.String()+"/teaching", fmt.Sprintf(`{"schoolYearId":%q,"items":[{"subjectId":%q,"staffId":%q}]}`, year, subject, staff["tk_teacher"]), "If-Match", `"0"`)
		out.classes[c.name] = class
		for n, names := range c.students {
			number++
			student := s.create(operator, unit, "/people/students", fmt.Sprintf(`{"fullName":%q,"nis":"27%04d","gender":"female","birthDate":"2021-03-04","admission":{"kind":"new"}}`, names[0], number))
			s.create(operator, unit, "/roster/enrolments", fmt.Sprintf(`{"studentId":%q,"semesterId":%q,"classGroupId":%q,"effectiveFrom":%q}`, student, semester, class, start))
			guardian, authority := s.verifiedGuardian(operator, unit, student, names[1], number, start)
			out.students[c.name] = append(out.students[c.name], seededStudent{Name: names[0], Guardian: names[1], ID: student, guardian: guardian})
			if n > 0 {
				continue
			}
			// The father is known to the school, but nobody checked his papers.
			s.post(operator, unit, "/people/guardians", fmt.Sprintf(`{"fullName":"Doni %s","phone":"+62813000%05d","link":{"studentId":%q,"relationship":"father","isPrimary":false}}`, names[0], number, student))
			b = &pgx.Batch{}
			b.Queue(`INSERT INTO privacy.consent_decision(id,unit_id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$1,$1,'given','witnessed_in_person',$8,'seed',$9)`, value.NewID(), unit, student, guardian, authority, purpose, notice, today, c.portal)
			ownerExec(t, d, b)
			s.post(operator, unit, "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":%q,"email":%q}`, guardian, c.portal+"@example.test"))
		}
	}
}

// verifiedGuardian registers the mother of a child with checked authority and a PIN, and returns her and that authority.
func (s seeder) verifiedGuardian(operator, unit, student value.ID, name string, number int, from value.Date) (guardian, authority string) {
	s.t.Helper()
	linked := s.post(operator, unit, "/people/guardians", fmt.Sprintf(`{"fullName":%q,"phone":"+62812100%05d","link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, name, number, student))
	guardian = fmt.Sprint(linked["id"])
	link := linked["links"].([]any)[0].(map[string]any)
	verified := s.call(http.MethodPatch, operator, unit, fmt.Sprintf("/people/guardian-links/%s", link["id"]),
		fmt.Sprintf(`{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":%q,"validFrom":%q}}`, from, from), "If-Match", fmt.Sprintf(`"%v"`, link["version"]))
	s.post(operator, unit, "/people/guardians/"+guardian+"/pin", fmt.Sprintf(`{"pin":%q,"pinConfirmation":%q}`, guardianPIN, guardianPIN))
	return guardian, fmt.Sprint(verified["authorityId"])
}
