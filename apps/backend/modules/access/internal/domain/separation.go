package domain

// excludesMaker lists the Pilot permissions whose cell is refused on a record
// the caller requested, recorded, holds or is: the "holder-not", "not own"
// and "Requester excluded" notes of the matrix (FR-014, FR-024, BR-004).
// Rows of later releases join the list when their release activates.
var excludesMaker = map[string]bool{
	"auth.account.deactivate":         true,
	"auth.account.reactivate":         true,
	"auth.account.reset":              true,
	"access.membership.update":        true,
	"access.membership.revoke":        true,
	"setting.policy.approve":          true,
	"finance.handover.count":          true,
	"finance.handover.resolve":        true,
	"finance.purpose.approve":         true,
	"finance.withdrawal.approve":      true,
	"finance.correction.approve":      true,
	"finance.deduction.approve":       true,
	"finance.purpose_payment.approve": true,
	"finance.payout_batch.approve":    true,
	"admission.intake.publish":        true,
	"admission.ranking.publish":       true,
}

// ExcludesMaker reports whether permission is never held on a record whose
// maker is the caller. Separation is checked per record, so one person may
// hold both the maker's and the checker's role (BR-004).
func ExcludesMaker(permission string) bool { return excludesMaker[permission] }
