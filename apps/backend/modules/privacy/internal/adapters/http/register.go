package http

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	a "github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

func problem(err error) error {
	if err == nil {
		return nil
	}
	var code a.Problem
	if !errors.As(err, &code) {
		return app.Failure(503, "Data belum tersedia. Coba lagi nanti.", err)
	}
	type reason struct {
		status int
		title  string
	}
	r := map[a.Problem]reason{
		"audit-unavailable": {503, "Pencatatan aktivitas belum tersedia"},
		a.Past:              {422, "Tanggal berlaku sudah lewat"},
		a.Unprintable:       {422, "Ada huruf atau tanda yang tidak bisa dicetak. Pakai huruf Latin dan tanda baca biasa."},
		a.Missing:           {404, "Belum ada pemberitahuan privasi"},
		a.Foundation:        {404, "Yayasan tidak ditemukan"},
		a.Taken:             {409, "Kode tujuan sudah dipakai"},
		a.Disabled:          {409, "Tujuan sudah tidak aktif"},
		a.NotFound:          {404, "Data tidak ditemukan"},
		a.Replay:            {409, "Kunci permintaan sudah dipakai"},
		a.Invalid:           {422, "Periksa kembali data yang dimasukkan"},
		a.UnknownSubject:    {422, "Data orang yang dimaksud tidak ditemukan"},
		a.Transition:        {409, "Status tidak dapat diubah"},
	}[code]
	if r.status == 0 {
		return decisionProblem(err)
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(code), Status: r.status, Title: r.title}
}
func search(limit int32, cursor string) (a.Search, error) {
	q := a.Search{Limit: limit}
	if cursor != "" {
		n, err := strconv.ParseInt(cursor, 10, 32)
		if err != nil || n < 0 || n > 2147483447 {
			return q, problem(a.Invalid)
		}
		q.Offset = int32(n)
	}
	return q, nil
}
func page[T, R any](list []T, q a.Search, convert func(T) R) ([]R, *string) {
	var next *string
	if len(list) > int(q.Limit) {
		list = list[:q.Limit]
		s := strconv.Itoa(int(q.Offset + q.Limit))
		next = &s
	}
	items := make([]R, len(list))
	for i, item := range list {
		items[i] = convert(item)
	}
	return items, next
}
func (h Handler) notices(ctx context.Context, in *listNoticesInput) (*result[PrivacyNoticeList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	ns, err := h.Register.Notices(ctx, in.FoundationID, q)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(ns, q, func(n a.Notice) PrivacyNotice { return PrivacyNotice(n) })
	return &result[PrivacyNoticeList]{PrivacyNoticeList{items, next}}, nil
}
func (h Handler) publish(ctx context.Context, in *createNoticeInput) (*result[PrivacyNotice], error) {
	draft := a.Notice{FoundationID: in.FoundationID, EffectiveFrom: in.Body.EffectiveFrom, Title: in.Body.Title, Body: in.Body.Body}
	// A published notice never changes, so one a school could not print is refused here.
	if _, err := printNotice(draft); err != nil {
		return nil, problem(a.Unprintable)
	}
	n, err := h.Register.Publish(ctx, in.Key, draft)
	if err != nil {
		return nil, problem(err)
	}
	return &result[PrivacyNotice]{PrivacyNotice(n)}, nil
}
func (h Handler) addPurpose(ctx context.Context, in *createPurposeInput) (*result[ConsentPurpose], error) {
	p, err := h.Register.AddPurpose(ctx, in.Key, in.FoundationID, a.Purpose{Code: in.Body.Code, Title: in.Body.Title, Description: in.Body.Description})
	if err != nil {
		return nil, problem(err)
	}
	return &result[ConsentPurpose]{ConsentPurpose(p)}, nil
}
func (h Handler) deactivate(ctx context.Context, in *PurposePath) (*result[ConsentPurpose], error) {
	p, err := h.Register.Deactivate(ctx, in.PurposeID)
	if err != nil {
		return nil, problem(err)
	}
	return &result[ConsentPurpose]{ConsentPurpose(p)}, nil
}
func (h Handler) foundationPurposes(ctx context.Context, in *listFoundationPurposesInput) (*result[ConsentPurposeList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	ps, err := h.Register.FoundationPurposes(ctx, in.FoundationID, q)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(ps, q, func(p a.Purpose) ConsentPurpose { return ConsentPurpose(p) })
	return &result[ConsentPurposeList]{ConsentPurposeList{items, next}}, nil
}
func (h Handler) purposes(ctx context.Context, in *listPurposesInput) (*result[ConsentPurposeList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	if in.Active.IsSet {
		q.Active = &in.Active.Value
	}
	ps, err := h.Register.Purposes(ctx, q)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(ps, q, func(p a.Purpose) ConsentPurpose { return ConsentPurpose(p) })
	return &result[ConsentPurposeList]{ConsentPurposeList{items, next}}, nil
}
func (h Handler) decisions(ctx context.Context, in *listDecisionsInput) (*result[ConsentDecisionList], error) {
	q, err := search(in.Limit, in.Cursor)
	if err != nil {
		return nil, err
	}
	q.Student, q.Guardian, q.Purpose, q.Latest = in.StudentID, in.GuardianID, in.PurposeID, in.LatestOnly
	ds, err := h.Register.Decisions(ctx, q)
	if err != nil {
		return nil, problem(err)
	}
	items, next := page(ds, q, func(d a.Decision) ConsentDecision { return ConsentDecision(d) })
	return &result[ConsentDecisionList]{ConsentDecisionList{items, next}}, nil
}

type currentInput struct {
	Accept string `header:"Accept" hidden:"true"`
}
type currentResult struct{ Body func(huma.Context) }

func (h Handler) current(ctx context.Context, in *currentInput) (*currentResult, error) {
	n, err := h.Register.Current(ctx)
	if err != nil {
		return nil, problem(err)
	}
	mime := "application/json"
	data, err := json.Marshal(PrivacyNotice(n))
	if err != nil {
		return nil, problem(err)
	}
	if strings.Contains(in.Accept, "application/pdf") {
		mime = "application/pdf"
		data, err = printNotice(n)
		if err != nil {
			return nil, problem(err)
		}
	}
	return &currentResult{Body: func(c huma.Context) {
		c.SetHeader("Content-Type", mime)
		c.SetHeader("Vary", "Accept")
		_, _ = c.BodyWriter().Write(data)
	}}, nil
}
