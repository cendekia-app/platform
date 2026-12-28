package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"

	a "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

type Handler struct{ service *a.Service }

func NewHandler(s *a.Service) Handler { return Handler{service: s} }

var noDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

var refusals = map[error]*app.ProblemDetails{
	a.ErrOff:        app.Refusal(403, "meals-off", "Sekolah belum membuka layanan makan"),
	a.ErrAccount:    app.Refusal(409, "meals-staff", "Akun Anda belum terhubung ke data pegawai"),
	a.ErrMissing:    app.Refusal(404, "not-found", "Menu tidak ditemukan"),
	a.ErrConflict:   app.Refusal(422, "idempotency-conflict", "Catatan berbeda sudah memakai nomor kiriman ini"),
	a.ErrRestricted: app.Refusal(403, "meals-duty", "Minta petugas yang bertanggung jawab memeriksa data"),
	d.ErrInvalid:    app.Refusal(422, "meals-fields", "Periksa menu, rombel, dan jumlah porsi"),
	d.ErrDuplicate:  app.Refusal(409, "meals-repeat", "Menu sudah ada. Buka menu yang tersimpan"),
	d.ErrStage:      app.Refusal(409, "meals-stage", "Periksa tanggal dan tahap pembagian"),
	d.ErrShortage:   app.Refusal(422, "meals-balance", "Porsi melebihi jatah atau sisa makanan. Periksa jumlahnya"),
	d.ErrPending:    app.Refusal(422, "meals-incomplete", "Catat pembagian untuk setiap rombel lebih dulu"),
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

type saved = app.CreatedBody[d.MealSaved]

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

func (h Handler) week(ctx context.Context, in *weekQuery) (*app.PrivateBody[d.MealWeek], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	result, err := h.service.Week(ctx, in.Day)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(result), nil
}
func (h Handler) allergies(ctx context.Context, in *healthPath) (*app.PrivateBody[d.AllergyCheck], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	result, err := h.service.Check(ctx, in.ID, in.Group)
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(result), nil
}
