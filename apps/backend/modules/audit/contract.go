package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/audit/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// PlatformChain is the chain for entries with no unit (agreements, global flags, foundations).
var PlatformChain = value.ID{} // the nil UUID

// Change is one field of an audited write.
type Change struct {
	Field    string          // JSON field name, e.g. "endsOn" or "lines[3].amount"
	Old, New json.RawMessage // nil when absent
	Secret   bool            // Force omission. Record also applies the central action-and-field allowlist (FR-005).
}

// NewValues lists the new values of an audited write by field name.
func NewValues(fields map[string]any) ([]Change, error) {
	out := make([]Change, 0, len(fields))
	for _, field := range slices.Sorted(maps.Keys(fields)) {
		v, err := json.Marshal(fields[field])
		if err != nil {
			return nil, fmt.Errorf("audit field %s: %w", field, err)
		}
		out = append(out, Change{Field: field, New: v})
	}
	return out, nil
}

// Entry is one audited write.
type Entry struct {
	Unit       *org.UnitID // console and system transactions only; ignored in a tenant scope (FR-004)
	Action     string      // the operation's permission, e.g. "finance.deposit.create"
	TargetType string      // module.resource, e.g. "finance.deposit"
	TargetID   value.ID
	Changes    []Change
	Note       string // at most 500 characters, no personal data
}

// ExportDetails carries the source schema only. Filter values never enter the audit trail.
type ExportDetails struct {
	Format      string   `json:"format"`
	Filters     []string `json:"filters"`
	Columns     []string `json:"columns"`
	QueryLength *int     `json:"queryLength,omitempty"`
}

// Read is one read of a child's sensitive data.
type Read struct {
	Export         *ExportDetails
	Operation      string     // operationId, e.g. "getStudent"
	Purpose        string     // view, export, print, support
	TargetType     string     // module.resource
	TargetIDs      []value.ID // first 200 kept; the count is always kept
	SupportGrantID *value.ID  // set from the access resolver for support reads
	TargetCount    int32
}

// Service is what other modules may ask of audit.
type Service interface {
	// Record appends e in tx, the caller's own transaction. Actor kind, subject, role, IP and user agent come from
	// ctx (tenancy.ActorFrom). It returns an error, never panics; the caller fails its write on error.
	Record(ctx context.Context, tx pgx.Tx, e Entry) error
	// RecordRead commits a read entry in its own transaction before the caller responds (FR-010, FR-011).
	RecordRead(ctx context.Context, r Read) error
}

// DigestObjects is a job-only store. Use separate credentials for write and verify.
type DigestObjects interface {
	CreateDigest(context.Context, string, []byte) error
	ReadDigest(context.Context, string) ([]byte, error)
}

func RunNightly(ctx context.Context, pool *pgxpool.Pool, clock value.Clock, log *slog.Logger, store DigestObjects, verify bool) error {
	n := postgres.Nightly{Pool: pool, Clock: clock, Log: log, Store: store, Publish: func(ctx context.Context, tx pgx.Tx, f postgres.Finding) error {
		e, err := event.New(ChainBroken, f.Unit, f.At, ChainBrokenV1{UnitID: f.Unit, BreakID: f.ID, Kind: f.Kind, Seq: f.Seq, DetectedAt: f.At})
		if err != nil {
			return err
		}
		return event.Publish(ctx, tx, Name, e)
	}}
	if verify {
		return n.Verify(ctx)
	}
	err := application.RetryDigest(ctx, clock, n.Write, func(ctx context.Context, d time.Duration) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(d):
			return nil
		}
	})
	if err != nil {
		log.ErrorContext(ctx, "audit-digest-failed", "severity", "CRITICAL")
	}
	return err
}

type TrailFiles interface {
	PutTrail(context.Context, string, io.Reader, int64) error
	DownloadURL(context.Context, string) (string, error)
}

// RecordChildRead logs a read about the child of the request, by a guardian (0036 FR-014) or the child (0038 FR-011).
func RecordChildRead(ctx context.Context, s Service, operation string) error {
	scope, ok := tenancy.From(ctx)
	if s == nil || !ok || !scope.Family() {
		return ErrNoActor
	}
	return s.RecordRead(ctx, Read{Operation: operation, Purpose: "view", TargetType: "people.student", TargetIDs: []value.ID{scope.Child}, TargetCount: 1})
}
