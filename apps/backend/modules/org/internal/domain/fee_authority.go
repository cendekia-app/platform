package domain

import (
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	// ErrNoFeeAuthority means no approved rule covers the day.
	ErrNoFeeAuthority    = errors.New("org: no approved fee authority")
	ErrAuthorityPending  = errors.New("org: a fee authority already waits for a decision")
	ErrAuthorityDecided  = errors.New("org: fee authority is not in a state that allows this decision")
	ErrAuthoritySelf     = errors.New("org: the proposer cannot approve a fee authority")
	ErrAuthorityApproval = errors.New("org: fee authority approval is switched off")
)

// FeeRule is what a signed decree lets one unit collect.
type FeeRule struct {
	Ownership, Stream                  string
	Kinds                              []string
	Voluntary, Relief, Custody         bool
	Opening                            bool
	From, Through                      value.Date
	Issuer, DecreeNumber, Jurisdiction string
	DecreedOn                          value.Date
}

// FeeAuthorityRecord is one revision of a unit's fee rule.
type FeeAuthorityRecord struct {
	ID, UnitID value.ID
	Revision   int32
	FeeRule
	Status     string
	ProposedBy value.ID
	ProposedAt time.Time
	DecidedBy  *value.ID
	DecidedAt  *time.Time
	Note       *string
	Version    int32
}

// Canonical puts equivalent sets of fee kinds in the same order for idempotency.
func (r FeeRule) Canonical() FeeRule {
	r.Kinds = slices.Clone(r.Kinds)
	slices.Sort(r.Kinds)
	r.Kinds = slices.Compact(r.Kinds)
	if r.Kinds == nil {
		r.Kinds = []string{}
	}
	return r
}

// Clean checks the rule. A public unit never charges a compulsory fee, and a private one only with a relief scheme.
func (r FeeRule) Clean(today value.Date) (FeeRule, error) {
	if !slices.Contains([]string{"public", "private"}, r.Ownership) {
		return r, FieldError{Field: "ownership", Message: "Pilih status sekolah negeri atau swasta"}
	}
	if !slices.Contains([]string{"sekolah", "madrasah"}, r.Stream) {
		return r, FieldError{Field: "educationStream", Message: "Pilih jalur sekolah atau madrasah"}
	}
	r = r.Canonical()
	for _, kind := range r.Kinds {
		if !slices.Contains([]string{"spp", "admission", "reenrolment", "activity"}, kind) {
			return r, FieldError{Field: "allowedFeeKinds", Message: "Jenis biaya tidak dikenal"}
		}
	}
	return r, r.check(today)
}

func (r FeeRule) check(today value.Date) error {
	switch {
	case r.Ownership == "public" && len(r.Kinds) > 0:
		return FieldError{Field: "allowedFeeKinds", Message: "Sekolah negeri hanya boleh menerima sumbangan sukarela"}
	case len(r.Kinds) == 0 && !r.Voluntary:
		return FieldError{Field: "allowedFeeKinds", Message: "Pilih minimal satu jenis biaya atau sumbangan sukarela"}
	case len(r.Kinds) > 0 && !r.Relief:
		return FieldError{Field: "reliefApproved", Message: "Biaya wajib hanya boleh dipungut bersama skema keringanan"}
	case r.Opening && (!r.Custody || r.Ownership != "private"):
		return FieldError{Field: "openingApproved", Message: "Tunggakan awal butuh sekolah swasta dan pemisahan kas yang disetujui"}
	}
	return r.checkDates(today)
}

func (r FeeRule) checkDates(today value.Date) error {
	switch {
	case r.From.IsZero() || r.Through.Before(r.From) || r.Through.After(r.From.AddDays(3*366)):
		return FieldError{Field: "validThrough", Message: "Masa berlaku harus setelah tanggal mulai dan paling lama tiga tahun"}
	case r.Through.Before(today):
		return FieldError{Field: "validThrough", Message: "Masa berlaku sudah lewat"}
	case r.DecreedOn.IsZero() || r.DecreedOn.After(today):
		return FieldError{Field: "decreedOn", Message: "Tanggal SK tidak boleh setelah hari ini"}
	}
	return nil
}

// Decide checks that staff may take the record to the decision's state. Anyone on the console may stop a rule; only
// someone other than its proposer may put it in force.
func (r FeeAuthorityRecord) Decide(staff value.ID, decision string) (string, error) {
	switch {
	case decision == "approve" && r.Status == "proposed":
		if staff == r.ProposedBy {
			return "", ErrAuthoritySelf
		}
		return "approved", nil
	case decision == "reject" && r.Status == "proposed":
		return "rejected", nil
	case decision == "revoke" && r.Status == "approved":
		return "revoked", nil
	}
	return "", ErrAuthorityDecided
}
