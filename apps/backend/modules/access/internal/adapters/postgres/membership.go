// Package postgres implements access's application ports on PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// setSubject lets the self policies show the subject its own memberships and
// roles.
const setSubject = "SELECT set_config('app.subject', $1, true)"

// MembershipRepository reads memberships from access's pool.
type MembershipRepository struct {
	pool  *pgxpool.Pool
	clock value.Clock
}

// NewMembershipRepository returns a MembershipRepository.
func NewMembershipRepository(pool *pgxpool.Pool, clock value.Clock) *MembershipRepository {
	return &MembershipRepository{pool: pool, clock: clock}
}

// Membership implements application.MembershipRepository: one round trip, before
// any unit is in scope.
func (r *MembershipRepository) Membership(ctx context.Context, subject string, unit value.ID) (application.Access, error) {
	var row MembershipOfRow
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue(membershipOf, unit, value.Today(r.clock)).QueryRow(func(pr pgx.Row) error { return pr.Scan(&row.ReadOnly, &row.Roles) })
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
	b.Queue(rolesOf, value.Today(r.clock)).Query(func(rows pgx.Rows) error {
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

// FoundationAccess loads the active memberships and roles visible to the
// subject in one round trip, before org filters them by foundation.
func (r *MembershipRepository) FoundationAccess(ctx context.Context, subject string) (map[value.ID]application.Access, error) {
	members := make(map[value.ID]application.Access)
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue(`SELECT m.unit_id,m.read_only,
 coalesce(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL), '{}')::text[]
 FROM membership m LEFT JOIN membership_role r USING (unit_id,subject)
 WHERE m.subject=tenancy.current_subject() AND m.status='active' AND (m.ends_on IS NULL OR m.ends_on>$1)
 GROUP BY m.unit_id,m.read_only`, value.Today(r.clock)).Query(func(rows pgx.Rows) error {
		for rows.Next() {
			var id value.ID
			var readOnly bool
			var keys []string
			if err := rows.Scan(&id, &readOnly, &keys); err != nil {
				return fmt.Errorf("scan foundation membership: %w", err)
			}
			roles, err := parseRoles(keys)
			if err != nil {
				return err
			}
			members[id] = application.Access{Member: true, ReadOnly: readOnly, Roles: roles}
		}
		return rows.Err()
	})
	if err := r.pool.SendBatch(ctx, b).Close(); err != nil {
		return nil, fmt.Errorf("read foundation memberships: %w", err)
	}
	return members, nil
}

// Member is an active account visible in the tenant scope.
type Member struct {
	Unit, Account value.ID
	ReadOnly      bool
	Roles         []string
}

func (r *MembershipRepository) Members(ctx context.Context) ([]Member, error) {
	var members []Member
	err := db.InTenantBatch(ctx, r.pool, func(b *pgx.Batch) {
		b.Queue(`SELECT m.unit_id,m.account_id,m.read_only,
 coalesce(array_agg(r.role ORDER BY r.role) FILTER (WHERE r.role IS NOT NULL),'{}')::text[]
 FROM membership m LEFT JOIN membership_role r USING(unit_id,account_id)
 WHERE m.status='active' AND (m.ends_on IS NULL OR m.ends_on>$1) AND m.account_id IS NOT NULL
 AND (m.unit_id=tenancy.current_unit() OR m.unit_id=ANY(tenancy.readable_units()))
 GROUP BY m.unit_id,m.account_id,m.read_only ORDER BY m.unit_id,m.account_id`, value.Today(r.clock)).Query(func(rows pgx.Rows) error {
			var err error
			members, err = pgx.CollectRows(rows, pgx.RowToStructByPos[Member])
			if err != nil {
				return fmt.Errorf("collect members: %w", err)
			}
			return nil
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list active accounts: %w", err)
	}
	return members, nil
}

func (r *MembershipRepository) Invalidate(ctx context.Context, e event.Event, drop func()) error {
	return event.Once(ctx, r.pool, "access.relations", e, func(context.Context, pgx.Tx) error { drop(); return nil })
}

// ConsoleMember reads the authenticated account's own operations grant.
func (r *MembershipRepository) ConsoleMember(ctx context.Context, subject string) (bool, error) {
	var ok bool
	b := &pgx.Batch{}
	b.Queue(setSubject, subject)
	b.Queue("SELECT EXISTS(SELECT FROM console_member WHERE account_id=$1)", subject).QueryRow(func(row pgx.Row) error { return row.Scan(&ok) })
	if err := r.pool.SendBatch(ctx, b).Close(); err != nil {
		return false, fmt.Errorf("read console membership: %w", err)
	}
	return ok, nil
}
