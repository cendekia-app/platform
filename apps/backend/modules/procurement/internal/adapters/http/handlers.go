package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

type Handler struct{ service *a.Service }

func NewHandler(s *a.Service) Handler { return Handler{service: s} }

var noDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

var refusals = map[error]*app.ProblemDetails{
	d.ErrOff:         app.Refusal(403, "operations-off", "Fitur ini belum dibuka untuk sekolah Anda"),
	d.ErrState:       app.Refusal(409, "operations-state", "Status sudah berubah. Muat ulang untuk melanjutkan"),
	d.ErrForbidden:   app.Refusal(403, "forbidden", "Anda tidak memiliki akses ke catatan ini"),
	d.ErrStaff:       app.Refusal(409, "operations-staff", "Akun Anda belum terhubung ke data pegawai"),
	d.ErrOwn:         app.Refusal(403, "own-request", "Orang lain yang harus menyetujui"),
	d.ErrPolicy:      app.Refusal(409, "purchase-policy", "Kepala sekolah perlu mencatat aturan pengadaan dulu"),
	d.ErrTotal:       app.Refusal(422, "purchase-total", "Periksa jumlah dan harga barang"),
	d.ErrQuotes:      app.Refusal(422, "purchase-quotes", "Periksa penawaran dari pemasok yang berbeda"),
	d.ErrDelivery:    app.Refusal(422, "purchase-delivery", "Periksa jumlah barang yang belum diterima"),
	d.ErrEvidence:    app.Refusal(409, "evidence-used", "Bukti ini sudah dicatat. Periksa nomor dokumen"),
	d.ErrCode:        app.Refusal(409, "goods-code", "Kode barang sudah dipakai. Pilih kode lain"),
	d.ErrQuantity:    app.Refusal(422, "goods-quantity", "Periksa jumlah barang dan sisa stok"),
	d.ErrEmployee:    app.Refusal(422, "goods-staff", "Pilih pegawai yang masih bertugas"),
	d.ErrSource:      app.Refusal(422, "goods-source", "Periksa barang yang sudah diterima dari pesanan"),
	d.ErrPhoto:       app.Refusal(422, "repair-photo", "Gunakan foto JPG yang lebih kecil"),
	d.ErrInvalid:     app.Refusal(422, "operations-fields", "Periksa tanggal dan lengkapi keterangan"),
	d.ErrMissing:     app.Refusal(404, "not-found", "Data tidak ditemukan"),
	d.ErrUnavailable: app.Refusal(503, "service-unavailable", "Data sekolah belum bisa diperiksa"),
	d.ErrKey:         app.Refusal(422, "idempotency-conflict", "Permintaan ini sudah dipakai untuk isian lain"),
	d.ErrBusy:        app.Refusal(409, "operations-busy", "Petugas lain sedang menyimpan. Coba lagi sebentar"),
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

func list[T any](h Handler, read func(*a.Service, context.Context, *value.ID) (T, error)) func(context.Context, *page) (*app.PrivateBody[T], error) {
	return func(ctx context.Context, in *page) (*app.PrivateBody[T], error) {
		if h.service == nil {
			return nil, noDatabase
		}
		var cursor *value.ID
		if in.Cursor != "" {
			id, err := value.ParseID(in.Cursor)
			if err != nil {
				return nil, problem(d.ErrInvalid)
			}
			cursor = &id
		}
		out, err := read(h.service, ctx, cursor)
		if err != nil {
			return nil, problem(err)
		}
		return app.Private(out), nil
	}
}

type saved = app.CreatedBody[d.ProcurementSaved]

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

func (h Handler) rules(ctx context.Context, in *rules) (*saved, error) {
	return h.write(ctx, a.Command{Key: in.Key, Action: a.SetPurchaseRules, Version: in.Version(), Body: in.Body})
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
