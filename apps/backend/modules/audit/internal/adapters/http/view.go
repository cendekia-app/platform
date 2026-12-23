package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

// Viewer reads the trail and logs each of its own reads.
type Viewer interface {
	Entries(context.Context, application.Filter) ([]application.Entry, error)
	Entry(context.Context, value.ID) (application.Entry, error)
	Reads(context.Context, application.Filter) ([]application.SensitiveRead, error)
	Platform(context.Context, *value.ID, application.Filter) ([]application.Entry, error)
	Status(context.Context) (application.Status, error)
	Breaks(ctx context.Context, unit *value.ID, resolved *bool, cursor *value.ID, limit int32) ([]application.Break, error)
}

type viewHandlers struct {
	viewer  Viewer
	archive application.Exports
}

// readSource keeps where an audit read came from, for its own log entry.
type readSource struct {
	ip    netip.Addr
	agent string
}

func (s *readSource) Resolve(c huma.Context) []error {
	s.agent, s.ip = c.Header("User-Agent"), server.ClientIP(c.Context())
	return nil
}

func (s readSource) console(ctx context.Context) (context.Context, error) {
	subject, ok := tenancy.SubjectFrom(ctx)
	if !ok || !tenancy.IsConsoleIdentity(ctx) {
		return nil, problem(403, "forbidden", "Anda tidak punya akses")
	}
	return tenancy.WithConsole(tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorUser, Subject: subject, Role: "console_staff", IP: s.ip, UserAgent: s.agent})), nil
}

func problem(status int, kind, title string, fields ...app.ProblemDetail) error {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title, Errors: fields}
}

func viewProblem(err error) error {
	switch {
	case errors.Is(err, application.ErrPeriod):
		const title = "Tanggal akhir tidak boleh sebelum tanggal awal"
		return problem(422, "invalid-date-range", title, app.ProblemDetail{Location: "query.to", Message: title})
	case errors.Is(err, application.ErrCursor):
		const title = "Penanda halaman tidak valid"
		return problem(422, "validation-failed", title, app.ProblemDetail{Location: "query.cursor", Message: title})
	case errors.Is(err, application.ErrMissing):
		return problem(404, "not-found", "Catatan tidak ditemukan")
	case errors.Is(err, application.ErrUnlogged):
		return problem(503, "audit-unavailable", "Data belum bisa ditampilkan. Coba lagi sebentar lagi.")
	}
	return err
}

func (h viewHandlers) ready() error {
	if h.viewer == nil {
		return problem(501, "not-implemented", "Fitur ini belum tersedia")
	}
	return nil
}

func optionalID(raw string) (*value.ID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := value.ParseID(raw)
	if err != nil {
		return nil, application.ErrCursor
	}
	return &id, nil
}

func narrow(page PageParams, period Period, target string) (application.Filter, error) {
	f := application.Filter{Limit: page.Limit}
	if err := f.Period(period.From, period.To); err != nil {
		return f, err
	}
	var err error
	if f.Cursor, err = optionalID(page.Cursor); err != nil {
		return f, err
	}
	f.Target, err = optionalID(target)
	return f, err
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

func wireEntry(e application.Entry) (AuditEntry, error) {
	out := AuditEntry{
		ID: e.ID, Seq: e.Seq, OccurredAt: e.OccurredAt, ActorKind: e.Kind, ActorSubject: e.Subject, Role: e.Role,
		SourceIP: e.IP, UserAgent: e.Agent, Action: e.Action, TargetType: e.TargetType, TargetID: &e.Target,
		Changes: []AuditChange{}, Note: e.Note, Hash: e.Hash,
	}
	if err := json.Unmarshal(e.Changes, &out.Changes); err != nil {
		return out, fmt.Errorf("decode audit changes: %w", err)
	}
	for i, c := range out.Changes {
		if c.Secret { // never stored; dropped here too, so a stored mistake is not shown
			out.Changes[i].Old, out.Changes[i].New = nil, nil
		}
	}
	return out, nil
}

func entryPage(rows []application.Entry, limit int32, console bool) (*result[AuditEntryList], error) {
	rows, next := cut(rows, limit, func(e application.Entry) value.ID { return e.ID })
	page := AuditEntryList{Items: make([]AuditEntry, len(rows)), NextCursor: next}
	for i, r := range rows {
		item, err := wireEntry(r)
		if err != nil {
			return nil, err
		}
		if console && r.Unit != (value.ID{}) {
			item.UnitID = &r.Unit
		}
		page.Items[i] = item
	}
	return &result[AuditEntryList]{Body: page}, nil
}

func (h viewHandlers) entries(ctx context.Context, in *listEntriesInput) (*result[AuditEntryList], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	f, err := narrow(in.PageParams, in.Period, in.TargetID)
	if err != nil {
		return nil, viewProblem(err)
	}
	f.Actor, f.Action, f.TargetType = in.ActorSubject, in.Action, in.TargetType
	rows, err := h.viewer.Entries(ctx, f)
	if err != nil {
		return nil, viewProblem(err)
	}
	return entryPage(rows, in.Limit, false)
}

func (h viewHandlers) entry(ctx context.Context, in *getEntryInput) (*result[AuditEntry], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	e, err := h.viewer.Entry(ctx, in.EntryID)
	if err != nil {
		return nil, viewProblem(err)
	}
	out, err := wireEntry(e)
	if err != nil {
		return nil, err
	}
	return &result[AuditEntry]{Body: out}, nil
}

func (h viewHandlers) reads(ctx context.Context, in *listReadsInput) (*result[SensitiveReadList], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	f, err := narrow(in.PageParams, in.Period, in.TargetID)
	if err != nil {
		return nil, viewProblem(err)
	}
	f.Actor = in.ActorSubject
	rows, err := h.viewer.Reads(ctx, f)
	if err != nil {
		return nil, viewProblem(err)
	}
	rows, next := cut(rows, in.Limit, func(r application.SensitiveRead) value.ID { return r.ID })
	page := SensitiveReadList{Items: make([]SensitiveRead, len(rows)), NextCursor: next}
	for i, r := range rows {
		page.Items[i] = SensitiveRead{
			ID: r.ID, OccurredAt: r.OccurredAt, ActorKind: r.Kind, ActorSubject: r.Subject, Role: r.Role, SourceIP: r.IP,
			Operation: r.Operation, Purpose: r.Purpose, TargetType: r.TargetType, TargetCount: r.TargetCount, TargetIDs: r.Targets,
		}
	}
	return &result[SensitiveReadList]{Body: page}, nil
}

func (h viewHandlers) platform(ctx context.Context, in *listPlatformEntriesInput) (*result[AuditEntryList], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	ctx, err := in.Source.console(ctx)
	if err != nil {
		return nil, err
	}
	f, err := narrow(in.PageParams, in.Period, "")
	if err != nil {
		return nil, viewProblem(err)
	}
	f.Actor, f.Action = in.ActorSubject, in.Action
	unit, err := optionalID(in.UnitID)
	if err != nil {
		return nil, viewProblem(err)
	}
	rows, err := h.viewer.Platform(ctx, unit, f)
	if err != nil {
		return nil, viewProblem(err)
	}
	return entryPage(rows, in.Limit, true)
}

func wireBreak(b application.Break) ChainBreak {
	out := ChainBreak{ID: b.ID, UnitID: b.Unit, Kind: b.Kind, Day: &b.Day, DetectedAt: b.DetectedAt, Resolved: b.Resolved}
	if b.Seq != nil {
		out.Seq = *b.Seq
	}
	return out
}

func wireBreaks(rows []application.Break) []ChainBreak {
	out := make([]ChainBreak, len(rows))
	for i, b := range rows {
		out[i] = wireBreak(b)
	}
	return out
}

func (h viewHandlers) status(ctx context.Context, _ *struct{}) (*result[ChainStatus], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	s, err := h.viewer.Status(ctx)
	if err != nil {
		return nil, viewProblem(err)
	}
	return &result[ChainStatus]{Body: ChainStatus{
		EntryCount: s.Count, LastVerifiedAt: s.Verified, LastDigestDay: s.Digest, Breaks: wireBreaks(s.Breaks),
	}}, nil
}

func (h viewHandlers) breaks(ctx context.Context, in *listChainBreaksInput) (*result[ChainBreakList], error) {
	if err := h.ready(); err != nil {
		return nil, err
	}
	ctx, err := in.Source.console(ctx)
	if err != nil {
		return nil, err
	}
	unit, err := optionalID(in.UnitID)
	if err != nil {
		return nil, viewProblem(err)
	}
	cursor, err := optionalID(in.Cursor)
	if err != nil {
		return nil, viewProblem(err)
	}
	var resolved *bool
	if in.Resolved.IsSet {
		resolved = &in.Resolved.Value
	}
	rows, err := h.viewer.Breaks(ctx, unit, resolved, cursor, in.Limit)
	if err != nil {
		return nil, viewProblem(err)
	}
	rows, next := cut(rows, in.Limit, func(b application.Break) value.ID { return b.ID })
	return &result[ChainBreakList]{Body: ChainBreakList{Items: wireBreaks(rows), NextCursor: next}}, nil
}
