// Package domain holds access's rules: the built-in roles, the permission
// catalogue and the role × permission matrix of spec 0005. They are code, not
// rows, because built-in roles cannot be edited (spec 0005, Data).
package domain

import (
	"slices"
	"strings"
)

// Role is a built-in role key.
type Role string

// The built-in roles (FR-001).
const (
	Operator        Role = "operator"
	Treasurer       Role = "treasurer"
	Teller          Role = "teller"
	HomeroomTeacher Role = "homeroom_teacher"
	Teacher         Role = "teacher"
	Principal       Role = "principal"
	FoundationBoard Role = "foundation_board"
	Guardian        Role = "guardian"
	ConsoleStaff    Role = "console_staff"
	// Student is no unit role: it names a student who signed in as themself (0038).
	Student Role = "student"
)

// matrixRoles are the roles with a column in the matrix, in column order.
// The guardian holds no Pilot permission, so it has no column.
var matrixRoles = [...]Role{Operator, Treasurer, Teller, HomeroomTeacher, Teacher, Principal, FoundationBoard, ConsoleStaff}

// LoginRoles are the roles someone signs in with during the Pilot: one per
// matrix column (NFR-003).
func LoginRoles() []Role { return slices.Clone(matrixRoles[:]) }

// Roles are every built-in role in display order (spec 0005, listRoles).
func Roles() []Role {
	return []Role{Operator, Principal, Treasurer, Teller, HomeroomTeacher, Teacher, FoundationBoard, Guardian, ConsoleStaff}
}

// ParseRole returns the built-in role named key.
func ParseRole(key string) (Role, bool) {
	r := Role(key)
	return r, slices.Contains(Roles(), r)
}

// RequiresMFA reports whether holding r needs a second factor (BR-009). It is
// the one list of MFA roles; spec 0003's middleware asks it too.
func (r Role) RequiresMFA() bool {
	return r == Treasurer || r == Operator || r == ConsoleStaff
}

// ReadOnly reports whether r never writes (BR-003): the foundation board
// reads every unit of its foundation, and the guardian holds nothing yet.
func (r Role) ReadOnly() bool { return r == FoundationBoard || r == Guardian }

// GrantableBy lists the roles that may grant r through memberships (FR-013).
// The board, guardian, student and console roles are never granted that way.
func (r Role) GrantableBy() []Role {
	switch r {
	case Operator, Treasurer, Teller, HomeroomTeacher, Teacher:
		return []Role{Operator, Principal}
	case Principal:
		return []Role{Principal}
	case FoundationBoard, Guardian, ConsoleStaff, Student:
		return nil
	}
	return nil
}

// MayGrantAll reports whether an account with the roles held, by unit, may grant every role in wanted in the unit where it
// applies. Nobody may vouch for an account without a role.
func MayGrantAll[U comparable](held, wanted map[U][]Role) bool {
	if len(wanted) == 0 {
		return false
	}
	for unit, roles := range wanted {
		if len(roles) == 0 {
			return false
		}
		for _, role := range roles {
			if !slices.ContainsFunc(role.GrantableBy(), func(r Role) bool { return slices.Contains(held[unit], r) }) {
				return false
			}
		}
	}
	return true
}

// Cell is one role's entry for one permission in the matrix.
type Cell uint8

// The matrix legend.
const (
	CellNone         Cell = iota // —: no
	CellAll                      // Y: every record of the unit
	CellOwn                      // own: records the relation allows
	CellSupportRead              // sR: console staff under a read or write support grant
	CellSupportWrite             // sW: console staff under a write support grant
	CellConsole                  // C: console operation, console staff only, no unit
)

// Cells is one row of the matrix, one cell per matrix role in column order.
type Cells [len(matrixRoles)]Cell

// Grant is one row of the matrix: a permission, the spec that uses it, the
// release that activates it ("" for the Pilot) and each role's cell.
type Grant struct {
	Permission string
	Spec       string
	Release    string
	Cells      Cells
	Note       string
}

// Cell returns r's cell in g; roles without a column hold nothing.
func (g Grant) Cell(r Role) Cell {
	if i := slices.Index(matrixRoles[:], r); i >= 0 {
		return g.Cells[i]
	}
	return CellNone
}

// implicit permissions belong to every signed-in account and are checked by
// the module that owns them, not by a role (spec 0005, matrix legend).
var implicit = []string{
	"auth.me.read", "auth.invitation.inspect", "auth.invitation.accept",
	"org.me.read", "org.level.read", "access.me.read", "notify.provider_event.receive", "finance.gateway_event.receive",
	// Somebody without an account proves an address or a code of their own (0039).
	"admission.portal.read", "admission.own_application.read", "admission.own_application.create",
	"admission.own_application.update", "admission.own_application.respond", "admission.evidence.create",
	// A school that wants to join asks before it has an account (0052).
	"billing.signup_catalogue.read", "billing.signup_application.read", "billing.signup_application.submit",
	"billing.signup_application.cancel",
	// A program proves itself with a key of the school it reads (0058).
	"attendance.device.connect",
	"integration.open.read",
	// Anybody reads what a school put on its public site (0072).
	"communication.public_site.read",
}

// family are the permissions of a guardian for one child (spec 0036). They hold in a child scope only, and there nothing
// else holds, whatever roles the account has as staff.
var family = []string{
	"finance.guardian_fee_invoice.read", "finance.collection_instruction.create", "finance.collection_instruction.read",
	"finance.account.read", "finance.passbook.read", "attendance.guardian_day.read", "grading.report_card.read",
	"communication.announcement.read", "communication.message.read", "communication.message.create",
	"attendance.leave_notice.read", "attendance.leave_notice.create", "attendance.leave_notice.cancel",
	"preschool.collector.read", "preschool.collector.create", "preschool.collector.withdraw", "preschool.diary.read", "tahfizh.progress.read",
	"boarding.dormitory.read", "boarding.leave.read", "boarding.leave.create", "boarding.leave.cancel", "boarding.health_record.read",
	"inclusive.plan.read", "inclusive.plan.approve", "course.progress.read", "vocational.progress.read",
	"admission.onward.read", "admission.onward.create", "admission.onward.respond",
	"learning.child_work.read", "academic.child_week.read",
	"canteen.pocket.read", "canteen.limit.update", "coop.shop.read", "coop.order.create",
	"transport.ride.read",
}

// self are the permissions of a student for themself (0038 FR-007): part of the guardian's, and nothing about money,
// messages, absence, leave, health or a learning plan. Only a student writes the journal of their internship (0066 BR-002),
// hands in work and takes exams (0047).
var self = []string{
	"attendance.guardian_day.read", "grading.report_card.read", "communication.announcement.read", "tahfizh.progress.read", "boarding.dormitory.read",
	"course.progress.read", "vocational.progress.read", "vocational.journal.update",
	"academic.child_week.read", "learning.child_work.read", "learning.child_work.submit", "exam.student_exam.read", "exam.student_exam.take",
}

// Family returns the role that holds permission in a family request: the student's when own, else the guardian's.
func Family(permission string, own bool) (Role, bool) {
	if own {
		return Student, slices.Contains(self, permission)
	}
	return Guardian, slices.Contains(family, permission)
}

// OwnChildren lets an account list its own children. An account that is no guardian gets an empty list.
const OwnChildren = "access.mobile_child.read"

// Implicit reports whether permission belongs to every signed-in account.
func Implicit(permission string) bool {
	return permission == OwnChildren || slices.Contains(implicit, permission)
}

// unbuilt are the rows of a granted later spec whose operations do not exist yet.
var unbuilt = []string{
	"people.card_print.read", "people.card_print_job.create", "people.card_print_job.read",
	"people.card_template.read", "people.card_template.create", "people.card_template.update", "people.card_template.activate",
	"people.photo.update", "people.photo.delete",
	"roster.rollover.reconcile", "roster.rollover_export.read",
	"finance.payout_line.cancel", "finance.payout_confirmation_code.create",
	"admission.portal.create", "admission.challenge.create",
	"admission.session.create", "admission.own_application.submit", "admission.evidence.read", "admission.slot.create", "admission.slot.read",
	"admission.offer.create", "admission.new_student_export.read",
}

// builtSpecs are the later specs whose operations exist.
var builtSpecs = []string{"0019", "0024", "0026", "0028", "0029", "0030", "0033", "0034", "0035", "0038", "0040", "0041", "0042", "0043", "0044", "0045", "0046", "0047", "0053", "0054", "0055", "0056", "0057", "0058", "0059", "0060", "0061", "0063", "0064", "0065", "0066", "0070", "0071", "0072", "0073", "0074", "0080", "0081", "0082", "0083", "0084", "0085", "0086"}

// builtRows are the rows whose operations exist while the rest of their spec does not: a school links a guardian to a
// sign-in (0036) before the mobile app (0025), a homeroom teacher writes to guardians (0037) before surveys (0023), and guardians send leave notices (0037) and
// the school reviews a semester (0022) before lesson registers and export jobs.
var builtRows = []string{
	"finance.gateway_bank_import.create", "finance.gateway_bank_import.read", "finance.gateway_payment.read",
	"finance.collection_refund.read", "finance.collection_refund.create", "finance.collection_refund.decide",
	"finance.gateway_settlement.read", "finance.gateway_reconciliation.read", "finance.gateway_reconciliation.retry",
	"finance.collection_instruction.create", "finance.collection_instruction.read", "finance.gateway_event.receive",
	"auth.guardian_pairing.confirm", "auth.guardian_account_link.read", "auth.guardian_account_link.revoke",
	"communication.thread.read", "communication.thread.create", "communication.message.read", "communication.message.create",
	"attendance.leave_notice.read", "attendance.leave_notice.create", "attendance.leave_notice.cancel",
	"attendance.correction_request.read", "attendance.correction_request.create", "attendance.correction_request.decide",
	"attendance.semester_recap.read", "attendance.foundation_report.read",
}

// granted reports whether the row is in force: every Pilot row, and those of a later spec once its operations are
// built. Fees (0019), the front office intake (0024), identity cards (0026), the year rollover (0028), savings payouts (0029),
// questions to Cendekia (0030), report cards (0033), announcements (0034), timetables (0035), student accounts (0038), exams on paper (0040),
// class work (0041), student affairs (0042), the school office (0043), the library (0044), staff records (0045), payroll (0046), work on screen (0047),
// the open API (0058), preschool (0060), tahfizh (0061), dormitories (0063), learning plans (0064), courses (0065), internships (0066), pocket money (0070), the cooperative (0071) and the school site (0072) stay off behind their feature
// flags.
func (g Grant) granted() bool {
	return g.Release == "" || slices.Contains(builtRows, g.Permission) ||
		slices.Contains(builtSpecs, g.Spec) && !slices.Contains(unbuilt, g.Permission)
}

// pilot is the Pilot row of each permission, by key.
var pilot = func() map[string]Grant {
	m := make(map[string]Grant, len(matrix))
	for _, g := range matrix {
		if g.granted() {
			m[g.Permission] = g
		}
	}
	return m
}()

// catalogue is every permission any row names, Pilot or later.
var catalogue = func() map[string]bool {
	m := make(map[string]bool, len(matrix))
	for _, g := range matrix {
		m[g.Permission] = true
	}
	return m
}()

// Known reports whether permission is in the catalogue (BR-010).
func Known(permission string) bool { return catalogue[permission] }

// Pilot returns the Pilot row of permission. Later-release rows are not active
// yet: they activate with their release (stories ST-04.11 to ST-04.13).
func Pilot(permission string) (Grant, bool) {
	g, ok := pilot[permission]
	return g, ok
}

// ConsoleOnly reports whether permission belongs to console operations only:
// console staff hold it and no unit role does. Such a permission may only
// guard a route under /console/ (FR-002).
func ConsoleOnly(permission string) bool {
	held := false
	for _, g := range matrix {
		if g.Permission != permission {
			continue
		}
		for _, r := range matrixRoles {
			switch c := g.Cell(r); {
			case c == CellNone:
			case r == ConsoleStaff && c == CellConsole:
				held = true
			default:
				return false
			}
		}
	}
	return held
}

// ConsoleGrant reports whether the permission's Pilot row grants CellConsole
// to console staff (whether or not unit roles also hold it).
func ConsoleGrant(permission string) bool {
	g, ok := pilot[permission]
	return ok && g.Cell(ConsoleStaff) == CellConsole
}

// IsRead reports whether permission only reads: its action is read or list
// (BR-001). A read-only membership holds nothing else (BR-003).
func IsRead(permission string) bool {
	i := strings.LastIndexByte(permission, '.')
	action := permission[i+1:]
	return action == "read" || action == "list"
}

// Holds returns the cell with which role r holds permission in the Pilot.
// A read-only role holds only reads (BR-003).
func Holds(r Role, permission string) Cell {
	g, ok := pilot[permission]
	if !ok || (r.ReadOnly() && !IsRead(permission)) {
		return CellNone
	}
	return g.Cell(r)
}

// Permissions returns the Pilot rows in which r holds any cell, in the spec's
// order.
func Permissions(r Role) []Grant {
	var out []Grant
	for _, g := range matrix {
		if g.granted() && Holds(r, g.Permission) != CellNone {
			out = append(out, g)
		}
	}
	return out
}

// Supports limits console staff to the explicit support cells of the matrix.
func Supports(level, permission string) bool {
	cell := Holds(ConsoleStaff, permission)
	return (level == "read" || level == "write") && cell == CellSupportRead || level == "write" && cell == CellSupportWrite
}
