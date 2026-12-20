package http

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/finance/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// CheckStore persists console decisions for the explicitly selected unit.
type CheckStore interface {
	RecordRegionalCheck(context.Context, domain.RegionalCheck, string) (domain.RegionalCheck, error)
	RegionalChecks(context.Context, value.ID, int32, string) ([]domain.RegionalCheck, string, error)
}

func regionalProblem(err error) error {
	switch {
	case errors.Is(err, org.ErrNotFound):
		return cashError(404, "not-found", "Sekolah tidak ditemukan")
	case errors.Is(err, domain.ErrCursor):
		return cashError(422, "invalid-cursor", "Muat ulang riwayat pemeriksaan")
	case errors.Is(err, domain.ErrIdempotencyKeyReused):
		return cashError(422, "idempotency-key-reused", "Kunci sudah dipakai untuk pemeriksaan lain")
	case errors.Is(err, domain.ErrUnavailable):
		return unavailable()
	case errors.Is(err, domain.ErrForbidden):
		return cashError(403, "forbidden", "Anda tidak punya akses")
	}
	return err
}

func checkBody(c domain.RegionalCheck) RegionalCheck {
	return RegionalCheck{ID: c.ID, UnitID: c.UnitID, CheckedOn: c.CheckedOn, ReviewBy: c.ReviewBy, Region: c.Region, Authority: c.Authority, Scope: c.Scope, Outcome: c.Outcome, Sources: c.Sources, EvidenceUploadID: c.EvidenceUploadID, RecordedBy: c.RecordedBy, RecordedAt: c.RecordedAt}
}

func (h *Savings) recordCheck(ctx context.Context, in *recordRegionalCheckInput) (*result[RegionalCheck], error) {
	if h.Checks == nil {
		return nil, unavailable()
	}
	sub, _ := tenancy.SubjectFrom(ctx)
	who, err := value.ParseID(sub)
	if err != nil || who == (value.ID{}) {
		return nil, regionalProblem(domain.ErrForbidden)
	}
	b := in.Body
	b.Sources = strings.TrimSpace(b.Sources)
	b.Authority = strings.TrimSpace(b.Authority)
	b.Region = strings.TrimSpace(b.Region)
	if !b.CheckedOn.Before(b.ReviewBy) || b.Authority == "" || utf8.RuneCountInString(b.Region) < 2 || utf8.RuneCountInString(b.Sources) < 20 {
		return nil, cashError(422, "validation-failed", "Periksa tanggal, wilayah, instansi, dan sumber aturan")
	}
	check, err := h.Checks.RecordRegionalCheck(tenancy.WithConsole(ctx), domain.RegionalCheck{UnitID: in.UnitID, CheckedOn: b.CheckedOn, ReviewBy: b.ReviewBy, Region: b.Region, Authority: b.Authority, Scope: b.Scope, Outcome: b.Outcome, Sources: b.Sources, EvidenceUploadID: b.EvidenceUploadID, RecordedBy: who}, in.IdempotencyKey)
	if err != nil {
		return nil, regionalProblem(err)
	}
	return &result[RegionalCheck]{Body: checkBody(check)}, nil
}

func (h *Savings) listChecks(ctx context.Context, in *listRegionalChecksInput) (*result[RegionalCheckList], error) {
	if h.Checks == nil {
		return nil, unavailable()
	}
	rows, next, err := h.Checks.RegionalChecks(tenancy.WithConsole(ctx), in.UnitID, in.Limit, in.Cursor)
	if err != nil {
		return nil, regionalProblem(err)
	}
	page := RegionalCheckList{Items: make([]RegionalCheck, len(rows))}
	for i, c := range rows {
		page.Items[i] = checkBody(c)
	}
	if next != "" {
		page.NextCursor = &next
	}
	return &result[RegionalCheckList]{Body: page}, nil
}
