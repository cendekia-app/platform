package domain

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrInvalidActivation     = errors.New("invalid activation")
	ErrBackdatedCorrection   = errors.New("correction predates activation")
	ErrActivationExists      = errors.New("activation exists or stale predecessor")
	ErrFirstUnit             = errors.New("no proven first unit")
	ErrRegional              = errors.New("regional clearance missing")
	ErrDeployment            = errors.New("deployment clearance missing")
	ErrEvidence              = errors.New("invalid signed document")
	ErrActivationKey         = errors.New("activation key reused")
	ErrActivationUnavailable = errors.New("activation provider unavailable")
)

type Incomplete struct{ Students, Groups int32 }

func (*Incomplete) Error() string { return "incomplete import" }

func (r CreateActivationRecordRequest) Validate(today value.Date) error {
	if r.UnitID == (value.ID{}) || r.SignedDocumentUploadID == (value.ID{}) || r.ActivatedOn.Before(today.AddDays(-7)) || r.ActivatedOn.After(today.AddDays(7)) ||
		(r.Supersedes == nil) != (r.SupersedeReason == "") {
		return ErrInvalidActivation
	}
	for _, s := range []string{r.OverrideReason, r.SupersedeReason} {
		if s != "" && (utf8.RuneCountInString(strings.TrimSpace(s)) < 20 || utf8.RuneCountInString(s) > 500 || strings.IndexFunc(s, func(r rune) bool { return r < 32 }) >= 0) {
			return ErrInvalidActivation
		}
	}
	return nil
}

func basisPoints(recorded, submitted int32) int32 {
	if submitted <= 0 || recorded < 0 || recorded > submitted {
		return 0
	}
	points := int64(recorded) * 10000 / int64(submitted)
	if points < 0 || points > 10000 {
		return 0
	}
	return int32(points)
}

func (r *ActivationRecord) CheckCounts() error {
	r.StudentCompleteness = basisPoints(r.StudentsRecorded, r.StudentsSubmitted)
	r.ClassGroupCompleteness = basisPoints(r.ClassGroupsRecorded, r.ClassGroupsSubmitted)
	if r.StudentCompleteness < 9500 || r.ClassGroupCompleteness < 9500 {
		return &Incomplete{r.StudentCompleteness, r.ClassGroupCompleteness}
	}
	return nil
}

func (r ActivationRecord) CheckCorrectionDate(previous value.Date) error {
	if r.ActivatedOn.Before(previous) {
		return ErrBackdatedCorrection
	}
	return nil
}
