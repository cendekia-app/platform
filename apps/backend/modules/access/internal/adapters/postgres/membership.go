// Package postgres implements access's application ports on PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// setSubject lets the self policy show the subject its own memberships.
const setSubject = "SELECT set_config('app.subject', $1, true)"

// MembershipRepository reads memberships from access's pool.
type MembershipRepository struct{ pool *pgxpool.Pool }

// NewMembershipRepository returns a MembershipRepository.
func NewMembershipRepository(pool *pgxpool.Pool) *MembershipRepository {
	return &MembershipRepository{pool: pool}
}

// Membership implements application.MembershipRepository: one round trip, before
// any unit is in scope.
func (r *MembershipRepository) Membership(ctx context.Context, subject string, unit value.ID) (member, readOnly bool, err error) {
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue(membershipOf, unit).QueryRow(func(row pgx.Row) error { return row.Scan(&readOnly) })
	err = r.pool.SendBatch(ctx, b).Close()
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return false, false, nil
	case err != nil:
		return false, false, fmt.Errorf("read membership: %w", err)
	}
	return true, readOnly, nil
}
