package domain

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var ErrCandidateUnavailable = errors.New("data pengenal tidak tersedia untuk diperiksa")

// Candidate identifies an immutable revision. The value stays sealed in
// storage until an authorized confirmation promotes it (FR-071).
type Candidate struct {
	ID, EntityID          value.ID
	EntityKind, Namespace string
	Version               int32
	HasValue, Purged      bool
}

type IssuerCheck struct {
	CandidateID, VerifiedBy value.ID
	Source, Outcome         string
	CheckedOn               value.Date
}

// IdentityReview is the decision about a single candidate. A conflict
// records evidence but must never overwrite the last confirmed revision.
type IdentityReview struct {
	Check   IssuerCheck
	Promote bool
}

func (c Candidate) Review(check IssuerCheck, today value.Date) (IdentityReview, error) {
	if c.Purged || !c.HasValue || c.ID == (value.ID{}) || c.ID != check.CandidateID || c.Version < 1 ||
		c.EntityID == (value.ID{}) || check.VerifiedBy == (value.ID{}) {
		return IdentityReview{}, ErrCandidateUnavailable
	}
	if !c.accepts(check.Source) {
		return IdentityReview{}, &FieldError{Location: "body.identityChecks.source", Message: "Gunakan sumber resmi yang sesuai dengan pengenal"}
	}
	if check.CheckedOn.IsZero() || today.Before(check.CheckedOn) {
		return IdentityReview{}, &FieldError{Location: "body.identityChecks.checkedOn", Message: "Isi tanggal pemeriksaan yang tidak melewati hari ini"}
	}
	if check.Outcome != "confirmed" && check.Outcome != "conflict" {
		return IdentityReview{}, &FieldError{Location: "body.identityChecks.result", Message: "Pilih hasil pemeriksaan"}
	}
	return IdentityReview{Check: check, Promote: check.Outcome == "confirmed"}, nil
}

func (c Candidate) accepts(source string) bool {
	switch c.Namespace {
	case "nisn":
		return c.EntityKind == "student" && (source == "nisn_reference" || source == "verval_pd")
	case "origin_npsn":
		return c.EntityKind == "student" && source == "education_registry"
	case "nik":
		return (c.EntityKind == "student" || c.EntityKind == "guardian" || c.EntityKind == "staff") && source == "dukcapil_civil_record"
	case "nip":
		return c.EntityKind == "staff" && source == "bkn"
	case "nuptk":
		return c.EntityKind == "staff" && source == "education_authority"
	}
	return false
}
