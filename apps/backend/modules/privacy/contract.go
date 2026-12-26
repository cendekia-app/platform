package privacy

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// IncidentSummary is what other modules may know about a critical incident: no personal data.
type IncidentSummary struct {
	ID         value.ID
	OpenedAt   time.Time
	ResolvedAt *time.Time
	Severity   string // critical, major, minor
}

// Service is privacy's contract for other modules.
type Service interface {
	// CriticalIncidents lists a foundation's critical incidents opened in [from, to], for an authorised console scope.
	CriticalIncidents(ctx context.Context, foundation org.FoundationID, from, to value.Date) ([]IncidentSummary, error)
	// HasConsent applies FR-020 in the ctx unit. purpose is a purpose code, e.g. "guardian_email". student and
	// guardian take people.StudentID and people.GuardianID once 0007 declares them.
	HasConsent(ctx context.Context, student, guardian value.ID, purpose string) (bool, error)
}
type RoleReferences interface {
	ConsentRoles(ctx context.Context, foundation value.ID, on value.Date) (controller, processor value.ID, err error)
}

func PublishDue(ctx context.Context, pool *pgxpool.Pool, clock value.Clock) error {
	return postgres.Due(ctx, pool, clock.Now())
}

func AlertNotices(ctx context.Context, pool *pgxpool.Pool, log *slog.Logger, clock value.Clock) error {
	return postgres.Alerts(ctx, pool, log, clock.Now())
}

// ErrChildProcessingRefused means no guardian's consent covers this use of the child's data. It says nothing else.
var ErrChildProcessingRefused = application.Refused

// ChildProcessing checks, in the caller's transaction, that a child's data may be used for a purpose code such as
// "fee_administration". At least one guardian with verified authority has agreed and none has refused or withdrawn. Any other
// error means the check could not run.
type ChildProcessing interface {
	// CheckChildrenProcessing returns the children whose data may be used, by the same rule as CheckChildProcessing.
	CheckChildrenProcessing(ctx context.Context, tx pgx.Tx, students []value.ID, purpose string) (map[value.ID]bool, error)
	CheckChildProcessing(ctx context.Context, tx pgx.Tx, student value.ID, purpose string) error
}
