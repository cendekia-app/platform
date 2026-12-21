package http

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type OfficialStore interface {
	Save(context.Context, domain.AppointmentChange) (domain.Appointment, error)
	Appointments(context.Context, value.ID, string, *value.Date, bool) ([]domain.Appointment, error)
}
type officialHandlers struct{ store OfficialStore }

func officialProblem(err error) error {
	status, kind, title := 503, "unavailable", "Layanan belum tersedia."
	switch {
	case errors.Is(err, domain.ErrOrder):
		status, kind, title = 422, "appointment-out-of-order", "Tanggal harus setelah pengangkatan terakhir."
	case errors.Is(err, domain.ErrInEffect):
		status, kind, title = 409, "appointment-in-effect", "Pengangkatan sudah berlaku."
	case errors.Is(err, domain.ErrCancelled):
		status, kind, title = 409, "appointment-cancelled", "Pengangkatan sudah dibatalkan."
	case errors.Is(err, domain.ErrMissingOfficial):
		status, kind, title = 404, "not-found", "Pengangkatan tidak ditemukan."
	case errors.Is(err, domain.ErrStale):
		status, kind, title = 412, "version-conflict", "Data sudah berubah. Muat ulang halaman."
	case errors.Is(err, domain.ErrInvalidOfficial):
		status, kind, title = 422, "validation-failed", "Periksa data pengangkatan."
	case errors.Is(err, domain.ErrReplay):
		status, kind, title = 409, "idempotency-conflict", "Kunci sudah dipakai untuk data lain."
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title}
}

// Routine responses omit personal identifiers.
func official(a domain.Appointment) OfficialAppointment {
	return OfficialAppointment{ID: a.ID, Position: a.Position, Name: a.Name, StaffID: a.Staff, EffectiveFrom: a.Start, EffectiveTo: a.End, Status: a.Status, CreatedAt: a.Created, Version: a.Version}
}
func (o officialHandlers) list(ctx context.Context, in *listOfficialAppointmentsInput) (*result[OfficialAppointmentPage], error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return nil, officialProblem(domain.ErrMissingOfficial)
	}
	var on *value.Date
	if in.On != "" {
		date, err := value.ParseDate(in.On)
		if err != nil {
			return nil, officialProblem(domain.ErrInvalidOfficial)
		}
		on = &date
	}
	rows, err := o.store.Appointments(ctx, scope.Unit, in.Position, on, in.IncludeCancelled)
	if err != nil {
		return nil, officialProblem(err)
	}
	if in.Cursor != "" {
		i := slices.IndexFunc(rows, func(a domain.Appointment) bool { return a.ID.String() == in.Cursor })
		if i < 0 {
			return nil, officialProblem(domain.ErrInvalidOfficial)
		}
		rows = rows[i+1:]
	}
	page := OfficialAppointmentPage{Items: []OfficialAppointment{}}
	for i, a := range rows {
		if i == int(in.Limit) && i > 0 {
			next := rows[i-1].ID.String()
			page.NextCursor = &next
			break
		}
		page.Items = append(page.Items, official(a))
	}
	return &result[OfficialAppointmentPage]{Body: page}, nil
}

func (o officialHandlers) save(ctx context.Context, c domain.AppointmentChange) (*result[OfficialAppointment], error) {
	a, err := o.store.Save(ctx, c)
	if err != nil {
		return nil, officialProblem(err)
	}
	return &result[OfficialAppointment]{Body: official(a)}, nil
}
func (o officialHandlers) create(ctx context.Context, in *createOfficialAppointmentInput) (*result[OfficialAppointment], error) {
	b := in.Body
	c := domain.AppointmentChange{Key: in.Key, Name: &b.Name, Position: b.Position, Staff: b.StaffID.Value, Start: &b.EffectiveFrom, Evidence: b.IdentifierEvidenceRef.Value}
	if id := b.Identifier.Value; id != nil {
		c.Kind, c.Number = id.Kind, id.Value
	}
	return o.save(in.Source.actor(ctx), c)
}

func (v VersionHeaders) version() int32 {
	n, _ := strconv.ParseInt(strings.Trim(v.IfMatch, `"`), 10, 32)
	return int32(n)
}
func (o officialHandlers) update(ctx context.Context, in *updateOfficialAppointmentInput) (*result[OfficialAppointment], error) {
	b := in.Body
	c := domain.AppointmentChange{ID: in.AppointmentID, Version: in.version(), Name: b.Name.Value, Start: b.EffectiveFrom.Value, SetIdentifier: b.Identifier.Set, Evidence: b.IdentifierEvidenceRef.Value}
	if id := b.Identifier.Value; id != nil {
		c.Kind, c.Number = id.Kind, id.Value
	}
	return o.save(in.Source.actor(ctx), c)
}
func (o officialHandlers) cancel(ctx context.Context, in *cancelOfficialAppointmentInput) (*result[OfficialAppointment], error) {
	return o.save(in.Source.actor(ctx), domain.AppointmentChange{ID: in.AppointmentID, Version: in.version(), Cancel: true})
}
