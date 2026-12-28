package flag

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Definition declares one rollout feature flag in the catalogue (spec 0006, BR-006).
type Definition struct {
	Key         string
	Module      string
	Description string
	Default     bool
	Client      bool
	RemoveBy    string
}

var (
	flagKeyPattern  = regexp.MustCompile(`^[a-z][a-z0-9]*\.[a-z][a-z0-9_]*$`)
	modulePattern   = regexp.MustCompile(`^[a-z][a-z0-9]{1,30}$`)
	removeByPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)
)

// ValidateDefinition enforces BR-006: key has the form module.flow, belongs to
// Module, carries a clean description, and names a semantic removal release.
func ValidateDefinition(d Definition) error {
	if !modulePattern.MatchString(d.Module) {
		return fmt.Errorf("flag: invalid module %q", d.Module)
	}
	if !flagKeyPattern.MatchString(d.Key) || len(d.Key) > 80 {
		return fmt.Errorf("flag: invalid key %q (must match module.flow)", d.Key)
	}
	prefix, _, _ := strings.Cut(d.Key, ".")
	if prefix != d.Module {
		return fmt.Errorf("flag: key %q does not match module %q", d.Key, d.Module)
	}
	if d.Description == "" || len(d.Description) > 300 || strings.IndexFunc(d.Description, unicode.IsControl) >= 0 {
		return fmt.Errorf("flag: invalid description for %q", d.Key)
	}
	if !removeByPattern.MatchString(d.RemoveBy) {
		return fmt.Errorf("flag: key %q missing valid removeBy version %q", d.Key, d.RemoveBy)
	}
	return nil
}

// DefaultDefinitions lists the rollout flags currently checked by modules in
// this release. Modules may contribute additional declarations via the "flags"
// fx group.
func DefaultDefinitions() []Definition {
	return []Definition{
		{Key: "finance.online_payments", Module: "finance", Default: false, Client: true, RemoveBy: "v0.4.0", Description: "Invoice-specific VA and QRIS instructions"},
		{Key: "finance.bank_statements", Module: "finance", Default: false, Client: true, RemoveBy: "v0.4.0", Description: "Match statement credits to school bills"},
		{Key: "finance.fees", Module: "finance", Default: false, Client: true, RemoveBy: "v0.4.0", Description: "Student fee writes"},
		{Key: "admission.office", Module: "admission", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Run an intake at the front office"},
		{Key: "admission.online", Module: "admission", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Families apply online with a code"},
		{Key: "admission.central", Module: "admission", Default: false, Client: true, RemoveBy: "v1.0.0", Description: "Pupils go on to other schools of the foundation"},
		{Key: "roster.rollover", Module: "roster", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Prepare and open the next school year"},
		{Key: "org.fee_authority_approval", Module: "org", Default: false, Client: false, RemoveBy: "v0.4.0", Description: "Console staff put a school's signed fee rule in force"},
		{Key: "grading.report_cards", Module: "grading", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Rollout subjects, scores and report cards"},
		{Key: "academic.timetable", Module: "academic", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Lesson hours, timetables and teaching journals"},
		{Key: "importer.school_copy", Module: "importer", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "The school downloads its own copy of all its data"},
		{Key: "exam.paper_exams", Module: "exam", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Question bank and exams on paper"},
		{Key: "exam.screen_exams", Module: "exam", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Students take exams on screen"},
		{Key: "exam.locked_browser", Module: "exam", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Exams that only start in Safe Exam Browser"},
		{Key: "learning.class_work", Module: "learning", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Lesson plans, materials and assignments"},
		{Key: "learning.online_work", Module: "learning", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Students hand in assignments on screen"},
		{Key: "preschool.daily_care", Module: "preschool", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Pickup, daily notes and observations of a kindergarten"},
		{Key: "tahfizh.progress", Module: "tahfizh", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Memorisation circles, deposits and juz exams"},
		{Key: "boarding.residence", Module: "boarding", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Dormitories, beds, leave and return"},
		{Key: "boarding.health_post", Module: "boarding", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Health records of residents, after the DPIA"},
		{Key: "course.programmes", Module: "course", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Courses and equivalency programmes: groups, sessions and certificates"},
		{Key: "vocational.internships", Module: "vocational", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Vocational schools: internships, competency tests and vacancies"},
		{Key: "canteen.pocket_money", Module: "canteen", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Pocket money kept by the school, and purchases at its stalls"},
		{Key: "canteen.outside_stalls", Module: "canteen", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Stalls of outside sellers take pocket money, after legal advice"},
		{Key: "coop.cooperative", Module: "coop", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Members of the cooperative with their savings, its shop and its profit"},
		{Key: "coop.school_goods", Module: "coop", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Uniforms and textbooks in the shop, after legal advice"},
		{Key: "procurement.purchasing", Module: "procurement", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Purchase requests, approvals, orders, receipts and payment references"},
		{Key: "procurement.inventory", Module: "procurement", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School assets, loans, room counts and supplies"},
		{Key: "procurement.repairs", Module: "procurement", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School repairs and planned maintenance"},
		{Key: "transport.shuttle", Module: "transport", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School shuttles and passenger checks"},
		{Key: "security.gate", Module: "security", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School visitors and security"},
		{Key: "events.programme", Module: "events", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School events"},
		{Key: "meals.kitchen", Module: "meals", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "School meals"},
		{Key: "inclusive.learning_plans", Module: "inclusive", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Individual learning plans and accommodations, after the DPIA"},
		{Key: "access.family_portal", Module: "access", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Guardians sign in and see their own children"},
		{Key: "quality.leadership", Module: "quality", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Self-evaluation, and the plan and cash book of the operational grant"},
		{Key: "accounting.books", Module: "accounting", Default: false, Client: true, RemoveBy: "v0.9.0", Description: "Chart of accounts, journal, months, statements and budget"},
		{Key: "consolidation.foundation", Module: "consolidation", Default: false, Client: true, RemoveBy: "v0.9.0", Description: "The foundation sees this unit in its overview and joint statements"},
		{Key: "consolidation.governance", Module: "consolidation", Default: false, Client: true, RemoveBy: "v0.9.0", Description: "Profile, policies and internal audits of the foundation"},
		{Key: "administration.office", Module: "administration", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Letters with numbers and approval, and graduation documents"},
		{Key: "affairs.student_life", Module: "affairs", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "School rules, conduct reports, achievements and clubs"},
		{Key: "affairs.counselling", Module: "affairs", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Counselling notes for counsellors, after the DPIA"},
		{Key: "hr.staff_office", Module: "hr", Default: false, Client: true, RemoveBy: "v0.9.0", Description: "Staff records, contracts and leave"},
		{Key: "payroll.pay_runs", Module: "payroll", Default: false, Client: true, RemoveBy: "v0.9.0", Description: "Pay setup, monthly runs with PPh 21 and BPJS, and payslips"},
		{Key: "library.circulation", Module: "library", Default: false, Client: true, RemoveBy: "v0.8.0", Description: "Library catalogue, loans and late books"},
		{Key: "integration.api", Module: "integration", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Keys for the open API and webhooks, after the privacy assessment"},
		{Key: "billing.subscription_invoices", Module: "billing", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Cendekia bills the foundation for the months its units used"},
		{Key: "billing.self_serve_signup", Module: "billing", Default: false, Client: false, RemoveBy: "v0.6.0", Description: "Schools see prices and ask to join"},
		{Key: "billing.help_guides", Module: "billing", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Guides for the pages a person may open"},
		{Key: "billing.support_questions", Module: "billing", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Staff ask Cendekia a question from the app"},
		{Key: "access.student_accounts", Module: "access", Default: false, Client: true, RemoveBy: "v0.7.0", Description: "Students sign in and see their own record"},
		{Key: "people.biodata", Module: "people", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "The long biodata of students"},
		{Key: "people.cards", Module: "people", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Identity cards for students and staff"},
		{Key: "communication.family_messages", Module: "communication", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Messages between guardians and homeroom teachers"},
		{Key: "communication.school_site", Module: "communication", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "The public site of a school"},
		{Key: "communication.announcements", Module: "communication", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Announcements for staff, the school and classes"},
		{Key: "finance.guardian_fee_web", Module: "finance", Default: false, Client: true, RemoveBy: "v0.4.0", Description: "Verified guardian fee access"},
		{Key: "finance.gateway_applied_refunds", Module: "finance", Default: false, Client: true, RemoveBy: "v0.4.0", Description: "Confirmed full fee refunds"},

		{Key: "attendance.devices", Module: "attendance", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Supervised card arrivals at the school gate"},
		{Key: "search.automation", Module: "search", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Weekly register follow-up rules."},
		{Key: "search.timeline", Module: "search", Default: false, Client: true, RemoveBy: "v1.1.0", Description: "Audited pupil timeline for staff."},
		{Key: "attendance.daily_register", Module: "attendance", Default: false, Client: true, RemoveBy: "v0.5.0", Description: "Rollout daily class attendance and monthly recaps"},
		{Key: "attendance.leave_notices", Module: "attendance", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Guardians tell the school that a child is sick or away"},
		{Key: "finance.teller_deposit", Module: "finance", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout individual teller deposit collection"},
		{Key: "finance.cash_custody", Module: "finance", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout cash custody accounts and handovers"},
		{Key: "finance.day_close", Module: "finance", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout daily cash close and blind recount"},
		{Key: "finance.deduction", Module: "finance", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout savings deductions and purpose payments"},
		{Key: "finance.withdrawal", Module: "finance", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout savings withdrawals"},
		{Key: "finance.payout", Module: "finance", Default: false, Client: true, RemoveBy: "v0.6.0", Description: "Rollout savings payout days and hand-back when a pupil leaves"},
		{Key: "people.guardian_pin", Module: "people", Default: false, Client: true, RemoveBy: "v0.3.0", Description: "Rollout guardian PIN entry and verification"},
		{Key: "people.transfer_within_foundation", Module: "people", Default: false, Client: false, RemoveBy: "v0.3.0", Description: "Rollout student transfers between units of a foundation"},
	}
}

// Catalogue holds validated feature flag definitions sorted by key.
type Catalogue struct {
	items []Definition
	byKey map[string]Definition
}

// NewCatalogue validates and deduplicates definitions, returning them sorted by key.
func NewCatalogue(defs ...Definition) (*Catalogue, error) {
	byKey := make(map[string]Definition, len(defs))
	for _, d := range defs {
		if err := ValidateDefinition(d); err != nil {
			return nil, err
		}
		if _, dup := byKey[d.Key]; dup {
			return nil, fmt.Errorf("flag: duplicate definition %q", d.Key)
		}
		byKey[d.Key] = d
	}
	items := make([]Definition, 0, len(byKey))
	for _, d := range byKey {
		items = append(items, d)
	}
	slices.SortFunc(items, func(a, b Definition) int { return strings.Compare(a.Key, b.Key) })
	return &Catalogue{items: items, byKey: byKey}, nil
}

// Lookup returns the declared definition for key, if present.
func (c *Catalogue) Lookup(key string) (Definition, bool) {
	d, ok := c.byKey[key]
	return d, ok
}

// All returns a copy of every definition sorted by key.
func (c *Catalogue) All() []Definition {
	return slices.Clone(c.items)
}

// Client returns every definition exposed to the web app sorted by key.
func (c *Catalogue) Client() []Definition {
	out := make([]Definition, 0, len(c.items))
	for _, d := range c.items {
		if d.Client {
			out = append(out, d)
		}
	}
	return out
}
