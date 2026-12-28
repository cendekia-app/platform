package http

import (
	"context"
	"encoding/base64"
	"errors"
	nethttp "net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// Numbering serves the number series operations.
type Numbering struct{ numbering *application.Numbering }

// NewNumbering returns the number series operations backed by the use cases.
func NewNumbering(n *application.Numbering) *Numbering { return &Numbering{numbering: n} }

const problemBase = "https://cendekia.app/problems/"

func problem(status int, kind, title string) error {
	return &app.ProblemDetails{Type: problemBase + kind, Title: title, Status: status}
}

// numberingProblem maps a domain error to its problem; anything else stays an unexpected error.
func numberingProblem(err error) error {
	var format *domain.FormatError
	switch {
	case errors.As(err, &format):
		return problem(nethttp.StatusUnprocessableEntity, "invalid-number-format", format.Rule)
	case errors.Is(err, domain.ErrSeriesInUse):
		return problem(nethttp.StatusConflict, "series-in-use", "Seri ini sudah dipakai. Aturan periode dan awal urutan tidak bisa diubah.")
	case errors.Is(err, domain.ErrStaleVersion):
		return problem(nethttp.StatusPreconditionFailed, "version-mismatch", "Seri sudah berubah. Muat ulang halaman, lalu coba lagi.")
	case errors.Is(err, domain.ErrAuditUnavailable):
		return problem(nethttp.StatusServiceUnavailable, "audit-unavailable", "Perubahan belum bisa dicatat. Coba lagi sebentar lagi.")
	case errors.Is(err, domain.ErrSeriesNotFound):
		return problem(nethttp.StatusNotFound, "not-found", "Seri penomoran tidak ditemukan")
	default:
		return err
	}
}

func encodeCursor(s string) *string {
	c := base64.RawURLEncoding.EncodeToString([]byte(s))
	return &c
}

func decodeCursor(c string) (string, error) {
	if c == "" {
		return "", nil
	}
	b, err := base64.RawURLEncoding.DecodeString(c)
	if err != nil {
		return "", problem(nethttp.StatusUnprocessableEntity, "invalid-cursor", "Muat ulang daftar, lalu coba lagi")
	}
	return string(b), nil
}

// versionOf reads the version out of an If-Match value such as "3".
func versionOf(ifMatch string) (int32, error) {
	if len(ifMatch) < 3 {
		return 0, problem(nethttp.StatusPreconditionRequired, "precondition-required", "Muat ulang halaman, lalu coba lagi")
	}
	v, err := strconv.ParseInt(ifMatch[1:len(ifMatch)-1], 10, 32)
	if err != nil || v < 1 {
		return 0, problem(nethttp.StatusPreconditionRequired, "precondition-required", "Muat ulang halaman, lalu coba lagi")
	}
	return int32(v), nil
}

func toSeries(s domain.Series) NumberSeries {
	return NumberSeries{ID: s.ID, Code: s.Code, Title: s.Title, Format: s.Format, ResetPeriod: string(s.Reset),
		StartAt: s.StartAt, NextNumber: s.NextNumber, Version: s.Version}
}

func (h *Numbering) list(ctx context.Context, in *listSeriesInput) (*result[NumberSeriesList], error) {
	after, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := h.numbering.List(ctx, after, int(in.Limit)+1)
	if err != nil {
		return nil, numberingProblem(err)
	}
	out := NumberSeriesList{Items: []NumberSeries{}}
	for i, s := range rows {
		if i == int(in.Limit) {
			out.NextCursor = encodeCursor(out.Items[i-1].Code)
			break
		}
		out.Items = append(out.Items, toSeries(s))
	}
	return &result[NumberSeriesList]{Body: out}, nil
}

func (h *Numbering) update(ctx context.Context, in *updateSeriesInput) (*result[NumberSeries], error) {
	version, err := versionOf(in.IfMatch)
	if err != nil {
		return nil, err
	}
	var ch domain.SeriesChange
	ch.Format = in.Body.Format.Value
	if v := in.Body.ResetPeriod.Value; v != nil {
		r := domain.Reset(*v)
		ch.Reset = &r
	}
	ch.StartAt = in.Body.StartAt.Value
	s, err := h.numbering.Update(ctx, in.SeriesID, version, ch)
	if err != nil {
		return nil, numberingProblem(err)
	}
	return &result[NumberSeries]{Body: toSeries(s)}, nil
}

func (h *Numbering) issued(ctx context.Context, in *listIssuedInput) (*result[IssuedNumberList], error) {
	raw, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	var after int64
	if raw != "" {
		if after, err = strconv.ParseInt(raw, 10, 64); err != nil {
			return nil, problem(nethttp.StatusUnprocessableEntity, "invalid-cursor", "Muat ulang daftar, lalu coba lagi")
		}
	}
	rows, err := h.numbering.Issued(ctx, in.SeriesID, in.Period, after, int(in.Limit)+1)
	if err != nil {
		return nil, numberingProblem(err)
	}
	out := IssuedNumberList{Items: []IssuedNumber{}}
	for i, r := range rows {
		if i == int(in.Limit) {
			out.NextCursor = encodeCursor(strconv.FormatInt(out.Items[i-1].Seq, 10))
			break
		}
		out.Items = append(out.Items, IssuedNumber{Seq: r.Seq, Number: r.Number, Period: r.Period, IssuedOn: r.IssuedOn, IssuedAt: r.IssuedAt})
	}
	return &result[IssuedNumberList]{Body: out}, nil
}

// Register serves the number series operations (ST-09.2).
func (h *Numbering) Register(c app.Contracts) {
	app.Handle(c, "unit", "setting.numbering.read", huma.Operation{
		OperationID: "listNumberSeries", Method: "GET", Path: "/number-series",
		Summary: "Daftar seri penomoran", Description: "Ordered by code.",
	}, h.list)
	app.Handle(c, "unit", "setting.numbering.update", huma.Operation{
		OperationID: "updateNumberSeries", Method: "PATCH", Path: "/number-series/{seriesId}",
		Summary: "Ubah seri penomoran", Description: "Problems: invalid-number-format, series-in-use.",
		Errors:      []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	}, h.update)
	app.Handle(c, "unit", "setting.numbering.read", huma.Operation{
		OperationID: "listIssuedNumbers", Method: "GET", Path: "/number-series/{seriesId}/issued",
		Summary: "Daftar nomor yang terbit", Description: "Ordered by sequence.",
	}, h.issued)
}
