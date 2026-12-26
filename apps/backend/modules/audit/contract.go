package audit

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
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
