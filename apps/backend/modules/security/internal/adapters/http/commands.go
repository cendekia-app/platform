package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"

	a "github.com/cendekia-app/platform/apps/backend/modules/security/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/security/internal/domain"
)

type Handler struct{ service *a.Service }

func NewHandler(s *a.Service) Handler { return Handler{service: s} }

var noDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

var refusals = map[error]*app.ProblemDetails{
	a.ErrOff:      app.Refusal(403, "gate-off", "Sekolah belum membuka buku gerbang"),
	a.ErrAccount:  app.Refusal(409, "gate-staff", "Akun Anda belum terhubung ke data pegawai"),
	a.ErrStudent:  app.Refusal(422, "gate-consent", "Periksa data murid dan wewenang wali"),
	a.ErrMissing:  app.Refusal(404, "not-found", "Catatan tidak ditemukan"),
	a.ErrConflict: app.Refusal(422, "idempotency-conflict", "Catatan berbeda sudah memakai nomor kiriman ini"),
	d.ErrDuty:     app.Refusal(403, "gate-duty", "Anda tidak sedang piket di gerbang"),
	d.ErrInvalid:  app.Refusal(422, "gate-fields", "Periksa isian dan konfirmasi petugas"),
	d.ErrBusy:     app.Refusal(409, "gate-busy", "Jadwal piket bertabrakan atau izin sudah tercatat"),
	d.ErrClosed:   app.Refusal(409, "gate-closed", "Catatan sudah ditutup atau kedaluwarsa"),
	d.ErrLeave:    app.Refusal(409, "gate-leave", "Gunakan menu Penjemputan untuk mencatat kepulangan"),
	d.ErrCheck:    app.Refusal(422, "gate-check", "Penjemput harus sesuai izin wali dan diperiksa petugas lain"),
}

func problem(err error) error {
	if stale, ok := errors.AsType[*a.Stale](err); ok {
		return app.StaleVersion(stale.Current)
	}
	for reason, p := range refusals {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Catatan sekolah belum bisa diproses", err)
}

func read[T any](h Handler, call func(*a.Service, context.Context) (T, error)) func(context.Context, *struct{}) (*app.PrivateBody[T], error) {
	return func(ctx context.Context, _ *struct{}) (*app.PrivateBody[T], error) {
		if h.service == nil {
			return nil, noDatabase
		}
		out, err := call(h.service, ctx)
		if err != nil {
			return nil, problem(err)
		}
		return app.Private(out), nil
	}
}

type saved = app.CreatedBody[d.GateSaved]

func (h Handler) write(ctx context.Context, c a.Command) (*saved, error) {
	if h.service == nil {
		return nil, noDatabase
	}
	out, replay, err := h.service.Write(ctx, c)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(out, replay), nil
}

func create[T any](h Handler, action string) func(context.Context, *creation[T]) (*saved, error) {
	return func(ctx context.Context, in *creation[T]) (*saved, error) {
		return h.write(ctx, a.Command{Key: in.Key, Action: action, Body: in.Body})
	}
}

func revise[T any](h Handler, action string) func(context.Context, *change[T]) (*saved, error) {
	return func(ctx context.Context, in *change[T]) (*saved, error) {
		return h.write(ctx, a.Command{Key: in.Key, ID: in.ID, Action: action, Version: in.Version(), Body: in.Body})
	}
}
