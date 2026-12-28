package postgres

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// feePurpose is the consent purpose that covers billing a child.
const feePurpose = "fee_administration"

// feeCohort is one more than the largest cohort a bill run accepts.
const feeCohort = 2001

// FeeSources answers what fees need from other modules. Rules, years, placements and consent are read in the posting's own
// transaction and stay held until it ends. A missing answer refuses; it never allows.
type FeeSources struct {
	Rules    org.FeeAuthorityReader
	Org      org.Service
	Roster   roster.FeeRoster
	Calendar roster.Service
	Consent  privacy.ChildProcessing
	People   people.Service
	Access   access.Service
	Numbers  setting.Service
	Clock    value.Clock
}

// FeeAuthority reads the unit's rule in force on a day.
func (s FeeSources) FeeAuthority(ctx context.Context, tx pgx.Tx, on value.Date) (org.FeeAuthority, error) {
	if s.Rules == nil {
		return org.FeeAuthority{}, a.FeeUnauthorised
	}
	rule, err := s.Rules.FeeAuthority(ctx, tx, on)
	if errors.Is(err, org.ErrNoFeeAuthority) {
		return rule, a.FeeUnauthorised
	}
	return rule, err
}

// Year reads the school year a plan belongs to.
func (s FeeSources) Year(ctx context.Context, tx pgx.Tx, id value.ID) (a.FeeYear, error) {
	if s.Roster == nil {
		return a.FeeYear{}, a.FeeDependency
	}
	y, err := s.Roster.FeeYear(ctx, tx, id)
	if errors.Is(err, roster.ErrNotFound) {
		return a.FeeYear{}, a.FeeInvalid
	}
	if err != nil {
		return a.FeeYear{}, err
	}
	out := a.FeeYear{Start: y.StartsOn.String(), End: y.EndsOn.String(), Status: y.Status, Revision: int64(y.Revision)}
	for _, term := range y.Semesters {
		out.Semesters = append(out.Semesters, [2]string{term.StartsOn.String(), term.EndsOn.String()})
	}
	return out, nil
}

// Child reads where a pupil stands on a day and whether their data may be used for billing.
func (s FeeSources) Child(ctx context.Context, tx pgx.Tx, student, year value.ID, on value.Date) (FeePupil, error) {
	found, err := s.Children(ctx, tx, []value.ID{student}, year, on)
	if err != nil {
		return FeePupil{}, err
	}
	out, ok := found[student]
	if !ok {
		return out, a.FeeNotFound
	}
	return out, nil
}

// Children answers Child for many pupils in a fixed number of trips. A pupil the year does not know is left out.
func (s FeeSources) Children(ctx context.Context, tx pgx.Tx, students []value.ID, year value.ID, on value.Date) (map[value.ID]FeePupil, error) {
	if s.Roster == nil || s.Consent == nil {
		return nil, a.FeeDependency
	}
	placements, err := s.Roster.FeePlacements(ctx, tx, year, students, on)
	if err != nil {
		return nil, err
	}
	permitted, err := s.Consent.CheckChildrenProcessing(ctx, tx, students, feePurpose)
	if err != nil {
		return nil, err
	}
	out := make(map[value.ID]FeePupil, len(placements))
	for id, p := range placements {
		out[id] = FeePupil{
			Grade: p.GradeLevelID, AdmissionYear: p.AdmissionYearID, Active: p.Active, EnrolledOn: p.EnrolledOn, Revision: p.Revision,
			FirstAdmission: p.Admission == "first_admission", AdmissionUnknown: p.Admission == "unknown", Permitted: permitted[id],
		}
	}
	return out, nil
}

// Cohort lists the pupils a plan or a set of classes may bill.
func (s FeeSources) Cohort(ctx context.Context, tx pgx.Tx, year value.ID, classes []value.ID, _ value.Date) ([]value.ID, error) {
	if s.Roster == nil {
		return nil, a.FeeDependency
	}
	return s.Roster.FeeCandidates(ctx, tx, year, classes, feeCohort)
}

// Names maps pupils to their names. One the unit may not see is left out.
func (s FeeSources) Names(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	if s.People == nil {
		return nil, a.FeeDependency
	}
	out := make(map[value.ID]string, len(ids))
	for part := range slices.Chunk(ids, 500) {
		found, err := s.People.StudentsByIDs(ctx, part)
		if err != nil {
			return nil, err
		}
		for _, p := range found {
			out[p.ID] = p.FullName
		}
	}
	return out, nil
}

// BillingNames maps pupils to their names while a guardian's consent to billing stands.
func (s FeeSources) BillingNames(ctx context.Context, tx pgx.Tx, ids []value.ID) (map[value.ID]string, error) {
	if s.Consent == nil {
		return nil, a.FeeDependency
	}
	names, err := s.Names(ctx, ids)
	if err != nil {
		return nil, err
	}
	permitted, err := s.Consent.CheckChildrenProcessing(ctx, tx, ids, feePurpose)
	if err != nil {
		return nil, err
	}
	for id := range names {
		if !permitted[id] {
			delete(names, id)
		}
	}
	return names, nil
}

// MaySeeFeeBalances binds the read to a staff record. The cash trail further limits what that person may see.
func (s FeeSources) MaySeeFeeBalances(ctx context.Context, _ pgx.Tx, subject, staff value.ID) (bool, error) {
	if s.Access == nil {
		return false, a.FeeDependency
	}
	current, err := s.Access.CurrentStaff(ctx)
	signed, ok := tenancy.SubjectFrom(ctx)
	return ok && subject.String() == signed && current != (value.ID{}) && current == staff, err
}

// OwnOnly limits a teller to the receipts they wrote.
func (s FeeSources) OwnOnly(ctx context.Context, _ pgx.Tx, staff value.ID) (bool, error) {
	for _, role := range []string{"treasurer", "principal"} {
		holds, err := s.holds(ctx, role, staff)
		if err != nil || holds {
			return false, err
		}
	}
	return true, nil
}

func (s FeeSources) holds(ctx context.Context, role string, staff value.ID) (bool, error) {
	if s.Access == nil {
		return false, a.FeeDependency
	}
	members, err := s.Access.MembersWithRole(ctx, role)
	return slices.Contains(members, staff), err
}

// StaffNames maps staff to the names shown on a handover.
func (s FeeSources) StaffNames(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	if s.People == nil {
		return nil, a.FeeDependency
	}
	return s.People.StaffNames(ctx, ids)
}

// DecidesDifferences reports whether staff is the principal, who rules on a count that did not match.
func (s FeeSources) DecidesDifferences(ctx context.Context, staff value.ID) (bool, error) {
	return s.holds(ctx, "principal", staff)
}

// Pocket names where money goes: the receiver's own cash, or a school bank account that only a treasurer may credit.
func (s FeeSources) Pocket(ctx context.Context, tx pgx.Tx, staff value.ID, stream, channel string, bank *value.ID) (ledger.AccountSpec, error) {
	cash, account := ledger.KindFeeCash, ledger.KindFeeBank
	if stream == "contribution" {
		cash, account = ledger.KindContributionCash, ledger.KindContributionBank
	}
	if channel == "cash" && bank == nil {
		return ledger.AccountSpec{Kind: cash, Holder: ledger.HolderStaff, HolderID: staff}, nil
	}
	if channel != "bank_transfer" || bank == nil {
		return ledger.AccountSpec{}, a.FeeCustodyUnavailable
	}
	treasurer, err := s.holds(ctx, "treasurer", staff)
	if err != nil {
		return ledger.AccountSpec{}, err
	}
	if !treasurer {
		return ledger.AccountSpec{}, a.FeeForbidden
	}
	// The custody list names a bank account by its ledger account, so both IDs are accepted.
	var id value.ID
	err = tx.QueryRow(ctx, `SELECT b.id FROM finance.bank_account b JOIN finance.ledger_account l ON (l.unit_id,l.id)=(b.unit_id,b.ledger_account_id)
 WHERE b.unit_id=tenancy.current_unit() AND (b.id=$1 OR b.ledger_account_id=$1) AND l.status='open'`, *bank).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ledger.AccountSpec{}, a.FeeCustodyUnavailable
	}
	if err != nil {
		return ledger.AccountSpec{}, feeStorageError("find bank account", err)
	}
	return ledger.AccountSpec{Kind: account, Holder: ledger.HolderBankAccount, HolderID: id}, nil
}

// BankDigest identifies one credit on one account. Case, spaces and punctuation in the reference do not make it another credit.
func (FeeSources) BankDigest(_ context.Context, _ pgx.Tx, bank value.ID, reference string) ([]byte, error) {
	canonical := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToUpper(r)
		}
		return -1
	}, reference)
	if canonical == "" {
		return nil, a.FeeError("bank-credit-unverified")
	}
	h := hmac.New(sha256.New, bank[:])
	h.Write([]byte(canonical))
	return h.Sum(nil), nil
}

// ReceiptHeader fills the school, the receiver and the pupil's class as they are when the receipt is written.
func (s FeeSources) ReceiptHeader(ctx context.Context, tx pgx.Tx, staff value.ID, student *value.ID) (a.FeeReceipt, error) {
	var out a.FeeReceipt
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil || s.People == nil {
		return out, a.FeeDependency
	}
	today := value.Today(s.Clock)
	head, err := s.Org.LetterheadOn(ctx, scope.Unit, today)
	if err != nil {
		return out, err
	}
	out.UnitName = head.Unit.Name
	if address := strings.Join(head.AddressLines, ", "); address != "" {
		out.UnitAddress = &address
	}
	if actor, ok := tenancy.ActorFrom(ctx); staff == (value.ID{}) && ok && actor.Kind == tenancy.ActorSystem && actor.Subject == "finance.gateway" {
		out.IssuedBy = "Layanan pembayaran sekolah"
	} else {
		names, err := s.People.StaffNames(ctx, []value.ID{staff})
		if err != nil {
			return out, err
		}
		out.IssuedBy = names[staff]
	}
	if student == nil {
		return out, nil
	}
	pupils, err := s.Names(ctx, []value.ID{*student})
	if err != nil {
		return out, err
	}
	if name, found := pupils[*student]; found {
		out.StudentDisplay = &name
	}
	return out, s.receiptClass(ctx, tx, &out, *student, today)
}

// receiptClass leaves the class out between school years and for a pupil without one.
func (s FeeSources) receiptClass(ctx context.Context, tx pgx.Tx, out *a.FeeReceipt, student value.ID, today value.Date) error {
	if s.Calendar == nil || s.Roster == nil {
		return a.FeeDependency
	}
	term, err := s.Calendar.CurrentSemester(ctx, today)
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return nil
	}
	if err != nil {
		return err
	}
	out.SchoolYearLabel = &term.SchoolYearName
	p, err := s.Roster.FeePlacement(ctx, tx, term.SchoolYearID, student, today)
	if errors.Is(err, roster.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if p.ClassGroupName != "" {
		out.ClassGroupName = &p.ClassGroupName
	}
	return nil
}

// NextNumber takes the next number of a series in the posting's transaction.
func (s FeeSources) NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error) {
	if s.Numbers == nil {
		return "", a.FeeDependency
	}
	return s.Numbers.NextNumber(ctx, tx, series, on)
}
