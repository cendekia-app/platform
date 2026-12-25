package http

import (
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:         app.Refusal(409, "integration-off", "Integrasi belum dinyalakan untuk sekolah ini"),
	domain.ErrInvalidKey:  app.Refusal(401, "key-invalid", "Kunci API tidak berlaku"),
	domain.ErrLacksData:   app.Refusal(403, "key-lacks-data", "Kunci API ini tidak mencakup data yang diminta"),
	domain.ErrDecided:     app.Refusal(409, "key-state", "Kunci ini sudah diputuskan"),
	domain.ErrSamePerson:  app.Refusal(403, "same-person", "Harus disetujui orang lain"),
	domain.ErrAddress:     app.Refusal(422, "address-forbidden", "Alamat ini tidak bisa dipakai"),
	domain.ErrFull:        app.Refusal(409, "integration-full", "Jumlahnya sudah mencapai batas"),
	domain.ErrStopped:     app.Refusal(409, "webhook-stopped", "Alamat ini sedang berhenti"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable: app.Refusal(503, "integration-unavailable", "Data integrasi belum bisa diperiksa"),
}

func problem(err error) error {
	if field, ok := errors.AsType[*domain.FieldError](err); ok {
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Data integrasi belum bisa diproses", err)
}

// private runs a use case and shows what it returns to its reader only.
func private[D, T any](h Handler, run func() (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func created[D, T any](h Handler, run func() (D, bool, error), show func(D) T) (*app.CreatedBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, replay, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(show(out), replay), nil
}

func each[A, B any](in []A, turn func(A) B) []B {
	out := make([]B, len(in))
	for i, a := range in {
		out[i] = turn(a)
	}
	return out
}
