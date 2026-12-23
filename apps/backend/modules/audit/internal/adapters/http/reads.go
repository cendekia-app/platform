package http

import (
	"context"
	"encoding/base64"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
)

type Viewer struct {
	Enabled bool
	Exports application.Exports
	Trail   application.Trail
	List    func(context.Context, application.ReadFilter) ([]application.ReadEntry, error)
	Record  func(context.Context, string, string, []value.ID) error
}

func unavailable() error {
	return &app.ProblemDetails{Status: 503, Type: "https://cendekia.app/problems/audit-unavailable", Title: "Data belum bisa ditampilkan. Coba lagi sebentar lagi."}
}

func (v Viewer) listReads(ctx context.Context, in *listReadsInput) (*result[SensitiveReadList], error) {
	f := application.ReadFilter{From: in.From, To: in.To, Subject: in.ActorSubject, Limit: in.Limit}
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
	if err := readCursor(in.Cursor, &f); err != nil {
		return nil, err
	}
	entries, err := v.List(ctx, f)
	if err != nil {
		return nil, unavailable()
	}
	more := len(entries) > int(f.Limit)
	if more {
		entries = entries[:f.Limit]
	}
	ids := make([]value.ID, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	if err := v.Record(ctx, "listSensitiveReads", "audit.read_entry", ids); err != nil {
		return nil, unavailable()
	}
	page := SensitiveReadList{Items: make([]SensitiveRead, len(entries))}
	for i, e := range entries {
		item := SensitiveRead{ID: e.ID, OccurredAt: e.At, ActorKind: e.Actor.Kind, ActorSubject: e.Actor.Subject, Role: e.Actor.Role, Operation: e.Operation, Purpose: e.Purpose, TargetType: e.TargetType, TargetIDs: e.TargetIDs, TargetCount: e.TargetCount}
		if e.Actor.IP.IsValid() {
			item.SourceIP = e.Actor.IP.String()
		}
		page.Items[i] = item
	}
	if more {
		last := entries[len(entries)-1]
		next := base64.RawURLEncoding.EncodeToString([]byte(last.At.UTC().Format(time.RFC3339Nano) + "|" + last.ID.String()))
		page.NextCursor = &next
	}
	return &result[SensitiveReadList]{Body: page}, nil
}

func readCursor(cursor string, f *application.ReadFilter) error {
	if cursor != "" {
		raw, err := base64.RawURLEncoding.DecodeString(cursor)
		date, key, ok := strings.Cut(string(raw), "|")
		at, dateErr := time.Parse(time.RFC3339Nano, date)
		id, idErr := value.ParseID(key)
		if err != nil || !ok || dateErr != nil || idErr != nil {
			return app.Problem(422, "Penanda halaman tidak valid", nil)
		}
		f.Before = &application.ReadEntry{At: at, ID: id}
	}
	return nil
}
