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

// packSchool is a school of one kind, with a foundation of its own, so the other specs' schools stay as they are. In
// each class the first child has a guardian who may open the portal, one class for each screen width.
type packSchool struct {
	foundation, institution, name, level string
	module                               string // sold on top of what every school of the seed has; empty when that is enough
	flags                                []string
	born                                 string // every child's birthday
	phone                                string // the first digits of every phone number
	staff                                []packStaff
	classes                              []packClass
	calendar                             *packCalendar
}

type packCalendar struct {
	today, start, second, end value.Date
}

// packStaff lists the operator first. The first teacher leads the classes.
type packStaff struct{ account, name, position, role string }

type packClass struct {
	name     string
	portal   string      // the account of the first child's guardian
	children [][2]string // child and mother
}

// packed is what a pack adds its own records to.
type packed struct {
	seeder
	foundation, operator, unit, year value.ID
	semester                         value.ID
	teacher                          value.ID // the staff record
	classes                          []value.ID
}

func seedPack(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school, p packSchool) packed {
	t.Helper()
	made := packed{seeder: seeder{t, api, idp}, unit: value.NewID(), year: value.NewID()}
	foundation, institution, unit, semester := value.NewID(), value.NewID(), made.unit, value.NewID()
	made.foundation = foundation
	made.semester = semester
	today := value.Today(value.SystemClock{})
	start, end := today.AddDays(-120), today.AddDays(120)
	second := today.AddDays(31)
	if c := p.calendar; c != nil {
		today, start, second, end = c.today, c.start, c.second, c.end
	}
	b := &pgx.Batch{}
	b.Queue("INSERT INTO org.foundation(id,name) VALUES($1,$2)", foundation, p.foundation)
	b.Queue("INSERT INTO org.institution(id,name,foundation_id) VALUES($1,$2,$3)", institution, p.institution, foundation)
	b.Queue("INSERT INTO org.unit(id,name,institution_id,level) VALUES($1,$2,$3,$4)", unit, p.name, institution, p.level)
	consent := portalConsent{notice: value.NewID(), purpose: value.NewID(), on: today}
	b.Queue("INSERT INTO privacy.consent_roles(foundation_id,effective_from,controller_ref,processor_ref) VALUES($1,'2026-01-01',$2,$3)", foundation, value.NewID(), value.NewID())
	b.Queue("INSERT INTO privacy.notice(id,foundation_id,version,effective_from,title,body,published_by,submission_key) VALUES($1,$2,1,$3,'Pemberitahuan',repeat('x',100),'seed','n')", consent.notice, foundation, start)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES($1,$2,'mobile_view','Melihat data anak','Wali melihat data anaknya','p')", consent.purpose, foundation)
	b.Queue("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,$3,$4,$5,'active')", made.year, unit, fmt.Sprintf("%d/%d", start.MidnightUTC().Year(), start.MidnightUTC().Year()+1), start, end)
	b.Queue("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)", semester, unit, made.year, start, second.AddDays(-1), value.NewID(), second, end)
	for _, flag := range append(p.flags, "access.family_portal") {
		b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)", flag, unit)
	}
	ownerExec(t, d, b)
	d.ClearSavings(t, unit)
	entitle(t, d, foundation, []value.ID{unit})
	gate := consent
	programme := consent
	meal := consent
	ride := consent
	fees := consent
	// Seed all activations before roster calls populate the school calendar cache.
	if p.module == "canteen" {
		seedOperations(t, d, unit)
		gate.purpose = seedGate(t, d, unit, foundation)
		programme.purpose = seedEventPlans(t, d, unit, foundation)
		meal.purpose = seedMeals(t, d, unit, foundation)
		ride.purpose = seedTransport(t, d, unit, foundation)
		fees.purpose = seedShuttleFees(t, d, unit, foundation, start, end)
	}
	b = &pgx.Batch{}
	if p.module != "" {
		b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,$3,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit, p.module)
	}
	for i, person := range p.staff {
		staff, account := value.NewID(), value.NewID()
		out.accounts[person.account] = account
		if i == 0 {
			made.operator = account
		} else if made.teacher == (value.ID{}) {
			made.teacher = staff
		}
		b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,$4,lower($4),'female')", staff, unit, foundation, person.name)
		b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,$5,$6)", value.NewID(), unit, staff, foundation, person.position, start)
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES($1,$2,'staff',$3,$4)", account, account.String(), staff, foundation)
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)", unit, account, foundation)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, account, person.role)
	}
	ownerExec(t, d, b)

	number := 0
	for i, c := range p.classes {
		grade := value.NewID()
		b = &pgx.Batch{}
		b.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,$3,$4,$5)", grade, unit, fmt.Sprintf("%s_%d", p.level, i+1), c.name, i+1)
		ownerExec(t, d, b)
		class := made.create(made.operator, unit, "/roster/class-groups", fmt.Sprintf(`{"schoolYearId":%q,"gradeLevelId":%q,"name":%q,"homeroomStaffId":%q}`, made.year, grade, c.name, made.teacher))
		b = &pgx.Batch{}
		b.Queue("UPDATE roster.homeroom_assignment SET effective_from=$2 WHERE class_group_id=$1", class, start)
		ownerExec(t, d, b)
		out.classes[c.name], made.classes = class, append(made.classes, class)
		for n, names := range c.children {
			number++
			child := made.create(made.operator, unit, "/people/students", fmt.Sprintf(`{"fullName":%q,"nis":"27%04d","gender":"female","birthDate":%q,"admission":{"kind":"new"}}`, names[0], number, p.born))
			made.create(made.operator, unit, "/roster/enrolments", fmt.Sprintf(`{"studentId":%q,"semesterId":%q,"classGroupId":%q,"effectiveFrom":%q}`, child, semester, class, start))
			guardian, authority := made.verifiedGuardian(made.operator, unit, child, names[1], fmt.Sprintf("%s1%05d", p.phone, number), start)
			out.students[c.name] = append(out.students[c.name], seededStudent{Name: names[0], Guardian: names[1], ID: child, guardian: guardian})
			if p.module == "canteen" && n == 1 {
				gate.give(t, d, unit, child, guardian, authority)
				programme.give(t, d, unit, child, guardian, authority)
				meal.give(t, d, unit, child, guardian, authority)
				fees.give(t, d, unit, child, guardian, authority)
				consent.give(t, d, unit, child, guardian, authority)
				ride.give(t, d, unit, child, guardian, authority)
				made.post(made.operator, unit, "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":%q,"email":%q}`, guardian, "ride_"+c.portal+"@example.test"))
			}
			if n > 0 {
				continue
			}
			// The father is known to the school, but nobody checked his papers.
			made.post(made.operator, unit, "/people/guardians", fmt.Sprintf(`{"fullName":"Doni %s","phone":"%s0%05d","link":{"studentId":%q,"relationship":"father","isPrimary":false}}`, names[0], p.phone, number, child))
			consent.give(t, d, unit, child, guardian, authority)
			if p.module == "canteen" {
				ride.give(t, d, unit, child, guardian, authority)
			}
			made.post(made.operator, unit, "/auth/guardian-invitations", fmt.Sprintf(`{"guardianId":%q,"email":%q}`, guardian, c.portal+"@example.test"))
		}
	}
	if p.module == "canteen" {
		made.publishFare(out, today, end)
	}
	return made
}

// portalConsent is what a guardian agrees to before the portal opens.
type portalConsent struct {
	notice, purpose value.ID
	on              value.Date
}

func (c portalConsent) give(t *testing.T, d *testpg.Database, unit, child value.ID, guardian, authority string) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO privacy.consent_decision(id,unit_id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$1,$1,'given','witnessed_in_person',$8,'seed',$9)`, value.NewID(), unit, child, guardian, authority, c.purpose, c.notice, c.on, guardian+c.purpose.String())
	ownerExec(t, d, b)
}

// verifiedGuardian registers the mother of a child with checked authority and a PIN, and returns her and that authority.
func (s seeder) verifiedGuardian(operator, unit, student value.ID, name, phone string, from value.Date) (guardian, authority string) {
	s.t.Helper()
	linked := s.post(operator, unit, "/people/guardians", fmt.Sprintf(`{"fullName":%q,"phone":%q,"link":{"studentId":%q,"relationship":"mother","isPrimary":true}}`, name, phone, student))
	guardian = fmt.Sprint(linked["id"])
	link := linked["links"].([]any)[0].(map[string]any)
	verified := s.call(http.MethodPatch, operator, unit, fmt.Sprintf("/people/guardian-links/%s", link["id"]),
		fmt.Sprintf(`{"authority":{"basis":"parental_authority","document":"birth_certificate","seenOn":%q,"validFrom":%q}}`, from, from), "If-Match", fmt.Sprintf(`"%v"`, link["version"]))
	s.post(operator, unit, "/people/guardians/"+guardian+"/pin", fmt.Sprintf(`{"pin":%q,"pinConfirmation":%q}`, guardianPIN, guardianPIN))
	return guardian, fmt.Sprint(verified["authorityId"])
}

// studentAccounts lets the first pupil of each class have an account of their own: the guardian agreed to that too.
func studentAccounts(t *testing.T, d *testpg.Database, out *school, unit value.ID, classes ...string) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key)
 SELECT $1,i.foundation_id,'student_account','Akun siswa','Siswa masuk dengan akunnya sendiri','a' FROM org.unit u JOIN org.institution i ON i.id=u.institution_id WHERE u.id=$2`, value.NewID(), unit)
	for _, class := range classes {
		b.Queue(`INSERT INTO privacy.consent_decision(id,unit_id,student_id,guardian_id,authority_id,purpose_id,notice_id,controller_ref,processor_ref,decision,evidence,decided_on,recorded_by,submission_key)
 SELECT $1,d.unit_id,d.student_id,d.guardian_id,d.authority_id,p.id,d.notice_id,d.controller_ref,d.processor_ref,d.decision,d.evidence,d.decided_on,d.recorded_by,d.submission_key||'-a'
 FROM privacy.consent_decision d JOIN privacy.consent_purpose p ON p.code='student_account' JOIN privacy.notice n ON n.id=d.notice_id AND n.foundation_id=p.foundation_id
 WHERE d.unit_id=$2 AND d.student_id=$3`, value.NewID(), unit, out.students[class][0].ID)
	}
	ownerExec(t, d, b)
}

// readyForSite gives a school what its site shows of the profile, and the purpose a guardian agrees to before a name
// or a face goes on it.
func (p packed) readyForSite(d *testpg.Database, npsn, street string) {
	p.t.Helper()
	b := &pgx.Batch{}
	// Use the jurisdiction already cleared for savings, even if enrolment events are still pending.
	b.Queue(`UPDATE org.unit SET npsn=$2,
 address=jsonb_build_object('street',$3::text,'village','Kelurahan Contoh','district','Kecamatan Contoh',
                            'regency',regency,'province','Provinsi Contoh','postalCode','10000'),
 phone='+622100000001',email='tu@sekolah.example' WHERE id=$1`, p.unit, npsn, street)
	b.Queue(`INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key)
 VALUES($1,$2,'public_media','Nama dan foto di situs sekolah','Nama atau foto anak tampil di situs sekolah yang bisa dibaca siapa pun','m')`, value.NewID(), p.foundation)
	ownerExec(p.t, d, b)
}
