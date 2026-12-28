package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"

	a "github.com/cendekia-app/platform/apps/backend/modules/events/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/events/internal/domain"
)

type Handler struct{ service *a.Service }

func NewHandler(s *a.Service) Handler { return Handler{service: s} }

var noDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

var refusals = map[error]*app.ProblemDetails{
	a.ErrOff:       app.Refusal(403, "events-off", "Sekolah belum membuka pengelolaan acara"),
	a.ErrAccount:   app.Refusal(409, "events-staff", "Akun Anda belum terhubung ke data pegawai"),
	a.ErrStudent:   app.Refusal(422, "events-consent", "Periksa izin wali dan data murid"),
	a.ErrMissing:   app.Refusal(404, "not-found", "Acara tidak ditemukan"),
	a.ErrConflict:  app.Refusal(422, "idempotency-conflict", "Catatan berbeda sudah memakai nomor kiriman ini"),
	d.ErrCommittee: app.Refusal(403, "events-duty", "Periksa pembagian tugas panitia"),
	d.ErrInvalid:   app.Refusal(422, "events-fields", "Periksa isian dan pembagian tugas"),
	d.ErrSelf:      app.Refusal(403, "events-self", "Minta kepala sekolah lain memeriksa rencana ini"),
	d.ErrCalendar:  app.Refusal(409, "events-calendar", "Jadwal berubah. Periksa kalender dan susun rencana baru"),
	d.ErrFull:      app.Refusal(409, "events-full", "Kuota penuh. Periksa daftar peserta"),
	d.ErrDuplicate: app.Refusal(409, "events-repeat", "Peserta sudah terdaftar"),
	d.ErrLinked:    app.Refusal(409, "events-linked", "Jadwal sudah dipakai. Buka acara yang ada"),
	d.ErrStage:     app.Refusal(409, "events-stage", "Periksa tanggal dan status acara"),
	d.ErrPending:   app.Refusal(422, "events-incomplete", "Periksa semua tugas dan kehadiran sebelum menyimpan LPJ"),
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

type saved = app.CreatedBody[d.ProgrammeSaved]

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

func (h Handler) detail(ctx context.Context, in *programmePath) (*app.PrivateBody[d.ProgrammeDesk], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	desk, err := h.service.ReadProgramme(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(desk), nil
}
