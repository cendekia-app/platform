package domain

// Relation limits an own cell of the matrix to some records of the unit
// (spec 0005, "Relations").
type Relation uint8

// The relations of the matrix's last column.
const (
	// RelationNone: the cell is not own, or its relation is checked by the
	// module that owns the record (own exports, own notifications, a teller's
	// own request: the maker's account, FR-024).
	RelationNone Relation = iota
	// RelationClass: class groups the caller leads on the day, their enrolled
	// students and those students' guardians (FR-007).
	RelationClass
	// RelationCustody: records whose holder or creator is the caller's staff
	// record (FR-009).
	RelationCustody
)

// String names the relation as getMyAccess reports it.
func (r Relation) String() string {
	switch r {
	case RelationClass:
		return "class"
	case RelationCustody:
		return "custody"
	case RelationNone:
	}
	return "none"
}

// relations restates the matrix's relation column for every own cell the
// access module resolves. A permission whose own cells differ by role lists
// those roles in byRole.
var relations = map[string]Relation{
	"procurement.request.read":            RelationCustody,
	"procurement.repair.read":             RelationCustody,
	"transport.shuttle.read":              RelationCustody,
	"transport.trip.start":                RelationCustody,
	"transport.trip.mark":                 RelationCustody,
	"transport.trip.finish":               RelationCustody,
	"security.book.read":                  RelationCustody,
	"security.visit.create":               RelationCustody,
	"security.visit.finish":               RelationCustody,
	"security.incident.create":            RelationCustody,
	"security.leave.finish":               RelationCustody,
	"events.plan.read":                    RelationCustody,
	"events.plan.view":                    RelationCustody,
	"events.task.update":                  RelationCustody,
	"events.roll.update":                  RelationCustody,
	"roster.class_group.read":             RelationClass,
	"roster.enrolment.read":               RelationClass,
	"people.student.read":                 RelationClass,
	"people.guardian.read":                RelationClass,
	"people.biodata.read":                 RelationClass,
	"importer.export.create":              RelationClass, // rows limited to what the role reads
	"finance.account.read":                RelationClass,
	"finance.passbook.read":               RelationClass,
	"finance.deposit.create":              RelationClass,
	"finance.receipt.read":                RelationClass,
	"finance.custody.read":                RelationCustody,
	"finance.handover.create":             RelationCustody,
	"finance.handover.read":               RelationCustody,
	"finance.handover.correct":            RelationCustody, // holder only
	"finance.handover.cancel":             RelationCustody,
	"finance.cash_difference.read":        RelationCustody,
	"finance.shortage.settle":             RelationCustody,
	"finance.deduction.read":              RelationClass,
	"finance.withdrawal.read":             RelationClass,
	"finance.payout.read":                 RelationClass,
	"finance.correction.read":             RelationClass,
	"finance.correction.create":           RelationClass,
	"finance.report.read":                 RelationClass,
	"finance.report.export":               RelationClass,
	"finance.deposit_suggestion.read":     RelationClass,
	"communication.announcement.create":   RelationClass,
	"communication.announcement.update":   RelationClass,
	"communication.announcement.publish":  RelationClass,
	"communication.announcement.withdraw": RelationClass,
	"communication.thread.read":           RelationClass,
	"communication.thread.create":         RelationClass,
	"communication.message.read":          RelationClass,
	"communication.message.create":        RelationClass,
	"grading.report_card.read":            RelationClass,
	"grading.report_card.update":          RelationClass,
	"grading.report_card.submit":          RelationClass,
	"grading.gradebook.return":            RelationClass,
	"preschool.gate_record.read":          RelationClass,
	"preschool.gate_record.create":        RelationClass,
	"preschool.gate_record.void":          RelationClass,
	"preschool.collector.read":            RelationClass,
	"preschool.collector.create":          RelationClass,
	"preschool.collector.withdraw":        RelationClass,
	"preschool.diary.read":                RelationClass,
	"preschool.diary.update":              RelationClass,
	"preschool.observation.read":          RelationClass,
	"preschool.observation.update":        RelationClass,
}

var byRole = map[string]map[Role]Relation{
	"finance.deposit.read": {Teller: RelationCustody, HomeroomTeacher: RelationClass},
	// Whoever teaches a subject reads it: grading checks that against the teaching rows.
	"grading.gradebook.read": {HomeroomTeacher: RelationClass},
	// The teacher of a circle reads its pupils: tahfizh checks that against the circle.
	"tahfizh.progress.read": {HomeroomTeacher: RelationClass},
}

// RelationOf returns the relation that limits r's cell for permission, or
// RelationNone when the cell is not own or its owner module checks it.
func RelationOf(r Role, permission string) Relation {
	if Holds(r, permission) != CellOwn {
		return RelationNone
	}
	if rs, ok := byRole[permission]; ok {
		return rs[r]
	}
	return relations[permission]
}
