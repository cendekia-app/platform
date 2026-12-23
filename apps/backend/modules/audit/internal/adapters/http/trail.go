package http

import (
	"context"
	"math"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

func (v Viewer) listEntries(ctx context.Context, in *listEntriesInput) (*result[AuditEntryList], error) {
	f := application.Filter{Before: math.MaxInt64, From: in.From, To: in.To, Action: in.Action, Subject: in.ActorSubject, TargetType: in.TargetType, Limit: in.Limit}
	if in.To != "" && in.From > in.To {
		return nil, invalidPeriod()
	}
	if in.TargetID != "" {
		id, err := value.ParseID(in.TargetID)
		if err != nil {
			return nil, app.Problem(422, "ID tidak valid", nil)
		}
		f.Target = &id
	}
	if in.Cursor != "" {
		seq, err := strconv.ParseInt(in.Cursor, 10, 64)
		if err != nil || seq <= 0 {
			return nil, app.Problem(422, "Penanda halaman tidak valid", nil)
		}
		f.Before = seq
	}
	return v.search(ctx, f, "listAuditEntries")
}

func (v Viewer) getEntry(ctx context.Context, in *getEntryInput) (*result[AuditEntry], error) {
	page, err := v.search(ctx, application.Filter{ID: &in.EntryID, Limit: 1, Before: math.MaxInt64}, "getAuditEntry")
	if err != nil {
		return nil, err
	}
	if len(page.Body.Items) == 0 {
		return nil, app.Problem(404, "Catatan audit tidak ditemukan", nil)
	}
	return &result[AuditEntry]{Body: page.Body.Items[0]}, nil
}

func (v Viewer) search(ctx context.Context, f application.Filter, op string) (*result[AuditEntryList], error) {
	entries, err := v.Trail.Entries(ctx, f)
	if err != nil {
		return nil, unavailable()
	}
	var page AuditEntryList
	if len(entries) > int(f.Limit) {
		entries = entries[:f.Limit]
		cursor := strconv.FormatInt(entries[len(entries)-1].Seq, 10)
		page.NextCursor = &cursor
	}
	ids := make([]value.ID, len(entries))
	page.Items = make([]AuditEntry, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
		page.Items[i] = toEntry(e)
	}
	if err := v.Record(ctx, op, "audit.entry", ids); err != nil {
		return nil, unavailable()
	}
	return &result[AuditEntryList]{Body: page}, nil
}

func toEntry(e application.Entry) AuditEntry {
	item := AuditEntry{ID: e.ID, Seq: e.Seq, OccurredAt: e.At, ActorKind: e.Actor.Kind, ActorSubject: e.Actor.Subject, Role: e.Actor.Role, UserAgent: e.Actor.UserAgent, Action: e.Action, TargetType: e.TargetType, TargetID: &e.TargetID, Changes: make([]AuditChange, len(e.Changes)), Note: e.Note, Hash: e.Hash}
	if e.Actor.IP.IsValid() {
		item.SourceIP = e.Actor.IP.String()
	}
	for i, c := range e.Changes {
		item.Changes[i] = AuditChange{Field: c.Field, Secret: c.Secret}
		if !c.Secret && c.Old != nil {
			item.Changes[i].Old = c.Old
		}
		if !c.Secret && c.New != nil {
			item.Changes[i].New = c.New
		}
	}
	return item
}

func (v Viewer) status(ctx context.Context, _ *struct{}) (*result[ChainStatus], error) {
	s, err := v.Trail.Status(ctx)
	if err != nil {
		return nil, unavailable()
	}
	out := ChainStatus{EntryCount: s.Count, LastVerifiedAt: s.Verified, LastDigestDay: s.Digest, Breaks: make([]ChainBreak, len(s.Breaks))}
	for i, b := range s.Breaks {
		out.Breaks[i] = ChainBreak{ID: b.ID, UnitID: b.UnitID, Kind: b.Kind, Seq: b.Seq, Day: &b.Day, DetectedAt: b.DetectedAt}
	}
	return &result[ChainStatus]{Body: out}, nil
}

func invalidPeriod() error {
	return &app.ProblemDetails{Status: 422, Type: "https://cendekia.app/problems/invalid-date-range", Title: "Tanggal akhir harus sama dengan atau sesudah tanggal awal"}
}
