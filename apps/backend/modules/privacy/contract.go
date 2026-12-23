package privacy

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/adapters/postgres"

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
