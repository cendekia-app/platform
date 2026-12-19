// Package postgres implements access's application ports on PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// setSubject lets the self policies show the subject its own memberships and
// roles.
const setSubject = "SELECT set_config('app.subject', $1, true)"

// MembershipRepository reads memberships from access's pool.
type MembershipRepository struct{ pool *pgxpool.Pool }

// NewMembershipRepository returns a MembershipRepository.
func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}

// Membership implements application.MembershipRepository: one round trip, before
// any unit is in scope.
func (r *MembershipRepository) Membership(ctx context.Context, subject string, unit value.ID) (application.Access, error) {
	var row MembershipOfRow
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue(membershipOf, unit).QueryRow(func(pr pgx.Row) error { return pr.Scan(&row.ReadOnly, &row.Roles) })
	err := r.pool.SendBatch(ctx, b).Close()
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return application.Access{}, nil
	case err != nil:
		return application.Access{}, fmt.Errorf("read membership: %w", err)
	}
	roles, err := parseRoles(row.Roles)
	if err != nil {
		return application.Access{}, err
	}
	return application.Access{Member: true, ReadOnly: row.ReadOnly, Roles: roles}, nil
}

// Roles implements application.MembershipRepository: the subject's roles in
// every unit, in one round trip.
func (r *MembershipRepository) Roles(ctx context.Context, subject string) ([]domain.Role, error) {
	var keys []string
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue(rolesOf).Query(func(rows pgx.Rows) error {
		var err error
		keys, err = pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("collect roles: %w", err)
		}
		return nil
	})
	if err := r.pool.SendBatch(ctx, b).Close(); err != nil {
		return nil, fmt.Errorf("read roles: %w", err)
	}
	return parseRoles(keys)
}

// parseRoles turns stored role keys into roles. The table's check constraint
// allows only known keys, so an unknown one means the code and the database
// disagree.
func parseRoles(keys []string) ([]domain.Role, error) {
	roles := make([]domain.Role, 0, len(keys))
	for _, k := range keys {
		r, ok := domain.ParseRole(k)
		if !ok {
			return nil, fmt.Errorf("read roles: unknown role %q", k)
		}
		roles = append(roles, r)
	}
	return roles, nil
}

var _ application.MembershipRepository = (*MembershipRepository)(nil)

// MemberUnits reads only the caller's active memberships before any unit is selected.
func (r *MembershipRepository) MemberUnits(ctx context.Context, subject string) ([]value.ID, error) {
	var ids []value.ID
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue("SELECT unit_id FROM membership WHERE subject=tenancy.current_subject() AND status='active' ORDER BY unit_id").Query(func(rows pgx.Rows) error {
		var err error
		ids, err = pgx.CollectRows(rows, pgx.RowTo[value.ID])
		if err != nil {
			return fmt.Errorf("collect units: %w", err)
		}
		return nil
	})
	if err := r.pool.SendBatch(ctx, b).Close(); err != nil {
		return nil, fmt.Errorf("read member units: %w", err)
	}
	return ids, nil
}
