package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// StructureStore keeps the organisation tree for console staff.
type StructureStore interface {
	Foundations(ctx context.Context, search string, cursor *value.ID, limit int32) ([]domain.FoundationRecord, error)
	Foundation(ctx context.Context, id value.ID) (domain.FoundationRecord, error)
	CreateFoundation(ctx context.Context, actor value.ID, key, name string) (domain.FoundationRecord, bool, error)
	RenameFoundation(ctx context.Context, id value.ID, version int32, name string) (domain.FoundationRecord, error)
	Institutions(ctx context.Context, foundation value.ID, cursor *value.ID, limit int32) ([]domain.InstitutionRecord, error)
	CreateInstitution(ctx context.Context, actor value.ID, key string, foundation value.ID, name string) (domain.InstitutionRecord, bool, error)
	RenameInstitution(ctx context.Context, id value.ID, version int32, name string) (domain.InstitutionRecord, error)
	Units(ctx context.Context, foundation value.ID, institution, cursor *value.ID, limit int32) ([]domain.Summary, error)
	CreateUnit(ctx context.Context, actor value.ID, key string, in domain.NewUnit) (domain.Summary, bool, error)
	ChangeIdentity(ctx context.Context, actor, id value.ID, version int32, c domain.IdentityChange) (domain.Summary, error)
	MoveUnit(ctx context.Context, id value.ID, version int32, institution value.ID) (domain.Summary, error)
	FeeAuthorities(ctx context.Context, unit value.ID) ([]domain.FeeAuthorityRecord, error)
	ProposeFeeAuthority(ctx context.Context, actor value.ID, key string, unit value.ID, rule domain.FeeRule) (domain.FeeAuthorityRecord, bool, error)
	DecideFeeAuthority(ctx context.Context, actor, unit, id value.ID, version int32, decision, note string) (domain.FeeAuthorityRecord, error)
}

type structureHandlers struct{ store StructureStore }

type created[T any] struct {
	Replayed string `header:"Idempotent-Replayed" enum:"true" doc:"True when returning the first answer to this key."`
	Body     T
}

func problem(status int, kind, title string, fields ...app.ProblemDetail) error {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title, Errors: fields}
}

func structureProblem(err error) error {
	var field domain.FieldError
	var stale domain.StaleError
	switch {
	case errors.As(err, &field):
		return problem(422, "validation-failed", field.Message, app.ProblemDetail{Location: "body." + field.Field, Message: field.Message})
	case errors.As(err, &stale):
		return &app.VersionConflict{ProblemDetails: app.ProblemDetails{Type: "https://cendekia.app/problems/version-conflict", Status: 412, Title: "Data sudah berubah, muat ulang halaman"}, CurrentVersion: stale.Current}
	case errors.Is(err, domain.ErrMissingNode):
		return problem(404, "not-found", "Data tidak ditemukan")
	case errors.Is(err, domain.ErrNumberTaken):
		return problem(409, "school-number-taken", "NPSN atau NSM sudah dipakai sekolah lain")
	case errors.Is(err, domain.ErrAcrossFoundation):
		return problem(422, "unit-move-across-foundation", "Sekolah tidak bisa dipindah ke yayasan lain")
	case errors.Is(err, domain.ErrAuthorityPending):
		return problem(409, "fee-authority-pending", "Masih ada izin biaya yang menunggu keputusan")
	case errors.Is(err, domain.ErrAuthorityDecided):
		return problem(409, "fee-authority-decided", "Izin biaya ini sudah diputuskan")
	case errors.Is(err, domain.ErrAuthoritySelf):
		return problem(403, "same-person-refused", "Pengusul tidak boleh menyetujui usulannya sendiri")
	case errors.Is(err, domain.ErrAuthorityApproval):
		return problem(409, "fee-authority-approval-off", "Persetujuan izin biaya belum dibuka untuk sekolah ini")
	case errors.Is(err, domain.ErrCursor):
		return problem(422, "validation-failed", "Penanda halaman tidak valid", app.ProblemDetail{Location: "query.cursor", Message: "Penanda halaman tidak valid"})
	case errors.Is(err, domain.ErrReplay):
		return problem(422, "idempotency-key-reused", "Kunci sudah dipakai untuk data lain")
	}
	return err
}

// caller returns the console context and account. The authorizer has already checked the console permission; this
// refuses a caller whose identity cannot be written to the audit trail.
func (h structureHandlers) caller(ctx context.Context, source writeSource) (context.Context, value.ID, error) {
	if h.store == nil {
		return nil, value.ID{}, problem(501, "not-implemented", "Fitur ini belum tersedia")
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	id, err := value.ParseID(subject)
	if err != nil || !tenancy.IsConsoleIdentity(ctx) {
		return nil, value.ID{}, problem(403, "forbidden", "Anda tidak punya akses")
	}
	return tenancy.WithConsole(source.actor(ctx)), id, nil
}

func pageCursor(raw string) (*value.ID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := value.ParseID(raw)
	if err != nil {
		return nil, domain.ErrCursor
	}
	return &id, nil
}

// cut keeps limit records and returns the cursor of the next page when the store found one more.
func cut[T any](rows []T, limit int32, id func(T) value.ID) ([]T, *string) {
	if len(rows) <= int(limit) {
		return rows, nil
	}
	rows = rows[:limit]
	next := id(rows[limit-1]).String()
	return rows, &next
}

func answer[T, W any](record T, err error, wire func(T) W) (*result[W], error) {
	if err != nil {
		return nil, structureProblem(err)
	}
	return &result[W]{Body: wire(record)}, nil
}

func first[T, W any](record T, replayed bool, err error, wire func(T) W) (*created[W], error) {
	if err != nil {
		return nil, structureProblem(err)
	}
	out := &created[W]{Body: wire(record)}
	if replayed {
		out.Replayed = "true"
	}
	return out, nil
}

func foundation(r domain.FoundationRecord) Foundation {
	return Foundation{ID: r.ID, Name: r.Name, CreatedAt: r.CreatedAt, Version: r.Version}
}

func institution(r domain.InstitutionRecord) Institution {
	return Institution{ID: r.ID, FoundationID: r.FoundationID, Name: r.Name, CreatedAt: r.CreatedAt, Version: r.Version}
}

func (h structureHandlers) listFoundations(ctx context.Context, in *listFoundationsInput) (*result[FoundationPage], error) {
	ctx, _, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	cursor, err := pageCursor(in.Cursor)
	if err != nil {
		return nil, structureProblem(err)
	}
	rows, err := h.store.Foundations(ctx, in.Q, cursor, in.Limit)
	if err != nil {
		return nil, structureProblem(err)
	}
	rows, next := cut(rows, in.Limit, func(r domain.FoundationRecord) value.ID { return r.ID })
	page := FoundationPage{Items: make([]Foundation, len(rows)), NextCursor: next}
	for i, r := range rows {
		page.Items[i] = foundation(r)
	}
	return &result[FoundationPage]{Body: page}, nil
}

func (h structureHandlers) getFoundation(ctx context.Context, in *getFoundationInput) (*result[Foundation], error) {
	ctx, _, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	r, err := h.store.Foundation(ctx, in.FoundationID)
	return answer(r, err, foundation)
}

func (h structureHandlers) createFoundation(ctx context.Context, in *createFoundationInput) (*created[Foundation], error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, replayed, err := h.store.CreateFoundation(ctx, actor, in.Key, in.Body.Name)
	return first(r, replayed, err, foundation)
}

func (h structureHandlers) updateFoundation(ctx context.Context, in *updateFoundationInput) (*result[Foundation], error) {
	ctx, _, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, err := h.store.RenameFoundation(ctx, in.FoundationID, in.version(), deref(in.Body.Name.Value))
	return answer(r, err, foundation)
}

func (h structureHandlers) listInstitutions(ctx context.Context, in *listInstitutionsInput) (*result[InstitutionPage], error) {
	ctx, _, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	cursor, err := pageCursor(in.Cursor)
	if err != nil {
		return nil, structureProblem(err)
	}
	parent, err := value.ParseID(in.FoundationID)
	if err != nil {
		return nil, structureProblem(domain.ErrMissingNode)
	}
	rows, err := h.store.Institutions(ctx, parent, cursor, in.Limit)
	if err != nil {
		return nil, structureProblem(err)
	}
	rows, next := cut(rows, in.Limit, func(r domain.InstitutionRecord) value.ID { return r.ID })
	page := InstitutionPage{Items: make([]Institution, len(rows)), NextCursor: next}
	for i, r := range rows {
		page.Items[i] = institution(r)
	}
	return &result[InstitutionPage]{Body: page}, nil
}

func (h structureHandlers) createInstitution(ctx context.Context, in *createInstitutionInput) (*created[Institution], error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, replayed, err := h.store.CreateInstitution(ctx, actor, in.Key, in.Body.FoundationID, in.Body.Name)
	return first(r, replayed, err, institution)
}

func (h structureHandlers) updateInstitution(ctx context.Context, in *updateInstitutionInput) (*result[Institution], error) {
	ctx, _, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, err := h.store.RenameInstitution(ctx, in.InstitutionID, in.version(), deref(in.Body.Name.Value))
	return answer(r, err, institution)
}

func (h structureHandlers) listUnits(ctx context.Context, in *listConsoleUnitsInput) (*result[UnitSummaryPage], error) {
	ctx, _, err := h.caller(ctx, writeSource{})
	if err != nil {
		return nil, err
	}
	cursor, err := pageCursor(in.Cursor)
	if err != nil {
		return nil, structureProblem(err)
	}
	parent, err := value.ParseID(in.FoundationID)
	if err != nil {
		return nil, structureProblem(domain.ErrMissingNode)
	}
	var under *value.ID
	if in.InstitutionID != "" {
		id, err := value.ParseID(in.InstitutionID)
		if err != nil {
			return nil, structureProblem(domain.ErrMissingNode)
		}
		under = &id
	}
	rows, err := h.store.Units(ctx, parent, under, cursor, in.Limit)
	if err != nil {
		return nil, structureProblem(err)
	}
	rows, next := cut(rows, in.Limit, func(r domain.Summary) value.ID { return r.ID })
	page := UnitSummaryPage{Items: make([]UnitSummary, len(rows)), NextCursor: next}
	for i, r := range rows {
		page.Items[i] = summary(r)
	}
	return &result[UnitSummaryPage]{Body: page}, nil
}

func (h structureHandlers) createUnit(ctx context.Context, in *createUnitInput) (*created[UnitSummary], error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	b := in.Body
	zone := deref(b.TimeZone.Value)
	if zone == "" {
		zone = "Asia/Jakarta"
	}
	r, replayed, err := h.store.CreateUnit(ctx, actor, in.Key, domain.NewUnit{
		InstitutionID: b.InstitutionID, Name: b.Name, Level: string(b.Level), NPSN: deref(b.NPSN.Value), NSM: deref(b.NSM.Value),
		TimeZone: zone, Checks: registerChecks(b.IdentifierChecks),
	})
	return first(r, replayed, err, summary)
}

func (h structureHandlers) updateUnit(ctx context.Context, in *updateUnitIdentityInput) (*result[UnitSummary], error) {
	ctx, actor, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	b := in.Body
	r, err := h.store.ChangeIdentity(ctx, actor, in.UnitID, in.version(), domain.IdentityChange{
		Name: b.Name.Value, NPSN: cleared(b.NPSN), NSM: cleared(b.NSM), Checks: registerChecks(deref(b.IdentifierChecks.Value)),
	})
	return answer(r, err, summary)
}

func (h structureHandlers) moveUnit(ctx context.Context, in *moveUnitInput) (*result[UnitSummary], error) {
	ctx, _, err := h.caller(ctx, in.Source)
	if err != nil {
		return nil, err
	}
	r, err := h.store.MoveUnit(ctx, in.UnitID, in.version(), in.Body.InstitutionID)
	return answer(r, err, summary)
}

func deref[T any](v *T) T {
	if v == nil {
		var none T
		return none
	}
	return *v
}

// cleared turns an explicit null into an empty number and keeps an omitted one nil.
func cleared(v server.Clearable[string]) *string {
	if v.Cleared() {
		return new(string)
	}
	return v.Value
}

func registerChecks(in []UnitIdentifierCheck) []domain.RegisterCheck {
	out := make([]domain.RegisterCheck, len(in))
	for i, c := range in {
		out[i] = domain.RegisterCheck{Namespace: c.Namespace, Evidence: c.EvidenceRef, CheckedOn: c.CheckedOn, UnitType: c.RegistryUnitType}
	}
	return out
}
