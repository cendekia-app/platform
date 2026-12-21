package postgres

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// Accounts returns only identities named by the scoped membership transaction.
type Accounts interface {
	AccountForAccess(context.Context, pgx.Tx, value.ID) (application.Account, error)
}
type Auditor interface {
	RecordAccess(context.Context, pgx.Tx, string, value.ID, []string, []string) error
}

type Administration struct {
	*MembershipRepository
	Audit     Auditor
	Accounts  Accounts
	Directory tenancy.Directory
	Units     application.BoardDirectory
	Clock     value.Clock
}

func lockUnit(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended(tenancy.current_unit()::text,0))")
	if err != nil {
		return fmt.Errorf("lock unit memberships: %w", err)
	}
	return nil
}

func (r *Administration) transaction(ctx context.Context, write bool, fn func(pgx.Tx) error) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) || write && !scope.Write {
		return application.Denied
	}
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if write {
			if err := lockUnit(ctx, tx); err != nil {
				return err
			}
		}
		return fn(tx)
	})
	if err != nil {
		return fmt.Errorf("access transaction: %w", err)
	}
	return nil
}

func (r *Administration) record(ctx context.Context, tx pgx.Tx, action string, id value.ID, before, after []string) error {
	if r.Audit == nil {
		return application.Denied
	}
	return r.Audit.RecordAccess(ctx, tx, action, id, before, after)
}

func (r *Administration) account(ctx context.Context, tx pgx.Tx, id value.ID) (application.Account, error) {
	if r.Accounts == nil {
		return application.Account{}, application.Denied
	}
	a, err := r.Accounts.AccountForAccess(ctx, tx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, application.Missing
	}
	return a, err
}

func (r *Administration) members(ctx context.Context, tx pgx.Tx, status, role string, id value.ID) ([]domain.Membership, error) {
	scope, _ := tenancy.From(ctx)
	rows, err := tx.Query(ctx, `SELECT account_id,read_only,created_at,version,
 CASE WHEN ends_on <= $1 THEN 'revoked' ELSE status END,
 coalesce(revoked_at,CASE WHEN ends_on <= $1 THEN ends_on::timestamp AT TIME ZONE 'Asia/Jakarta' END),
 ARRAY(SELECT role FROM access.membership_role r WHERE r.unit_id=m.unit_id AND r.account_id=m.account_id ORDER BY role)
 FROM access.membership m WHERE unit_id=$2 AND account_id IS NOT NULL AND ($3::uuid IS NULL OR account_id=$3)
 ORDER BY created_at,account_id`, value.Today(r.Clock), scope.Unit, nullableID(id))
	if err != nil {
		return nil, fmt.Errorf("read memberships: %w", err)
	}
	out := []domain.Membership{}
	defer rows.Close()
	for rows.Next() {
		var m domain.Membership
		if err := rows.Scan(&m.AccountID, &m.ReadOnly, &m.CreatedAt, &m.Version, &m.Status, &m.RevokedAt, &m.Roles); err != nil {
			return nil, fmt.Errorf("read membership: %w", err)
		}
		if status != "" && status != m.Status || role != "" && !slices.Contains(m.Roles, role) {
			continue
		}
		m.AccountStatus = "active"
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	return out, nil
}

func nullableID(id value.ID) any {
	if id == (value.ID{}) {
		return nil
	}
	return id
}

func (r *Administration) List(ctx context.Context, status, role string, id value.ID) ([]domain.Membership, error) {
	var out []domain.Membership
	err := r.transaction(ctx, false, func(tx pgx.Tx) error {
		var err error
		out, err = r.members(ctx, tx, status, role, id)
		if err != nil {
			return err
		}
		for i, m := range out {
			a, err := r.account(ctx, tx, m.AccountID)
			if err != nil {
				return err
			}
			out[i].StaffID = a.Staff
			out[i].AccountStatus = a.Status
		}
		return nil
	})
	return out, err
}

func (r *Administration) actor(ctx context.Context, tx pgx.Tx, principal bool) (value.ID, []string, error) {
	scope, _ := tenancy.From(ctx)
	id, err := value.ParseID(scope.Subject)
	if err != nil || id == (value.ID{}) {
		return id, nil, application.ErrNoSession
	}
	if scope.Support != "" || tenancy.IsConsoleIdentity(ctx) {
		return id, nil, application.Denied
	}
	rows, err := r.members(ctx, tx, "active", "", id)
	if err != nil {
		return id, nil, err
	}
	if len(rows) != 1 || rows[0].ReadOnly {
		return id, nil, application.Denied
	}
	roles := rows[0].Roles
	if !slices.Contains(roles, "principal") && (principal || !slices.Contains(roles, "operator")) {
		return id, nil, application.Denied
	}
	return id, roles, nil
}

func (r *Administration) Change(ctx context.Context, c application.Change) (domain.Membership, bool, error) {
	var out domain.Membership
	var replay bool
	err := r.transaction(ctx, true, func(tx pgx.Tx) error {
		actor, roles, err := r.actor(ctx, tx, false)
		if err != nil {
			return err
		}
		if actor == c.Account {
			return application.SamePerson
		}
		if c.Account == (value.ID{}) {
			return application.Missing
		}
		return createOnce(ctx, tx, actor, "membership", c.Key, c, &out, &replay, func() error {
			var err error
			out, err = r.change(ctx, tx, c, actor, roles)
			return err
		})
	})
	return out, replay, err
}

func (r *Administration) change(ctx context.Context, tx pgx.Tx, c application.Change, actor value.ID, roles []string) (domain.Membership, error) {
	m, err := r.currentMember(ctx, tx, c, roles)
	if err != nil {
		return m, err
	}
	a, err := r.checkTarget(ctx, tx, c, m)
	if err != nil {
		return m, err
	}
	now := r.Clock.Now()
	action := "access.membership.update"
	switch {
	case c.Revoke:
		action = "access.membership.revoke"
		_, err = tx.Exec(ctx, "UPDATE access.membership SET status='revoked',revoked_at=$2,version=version+1 WHERE account_id=$1 AND unit_id=tenancy.current_unit()", c.Account, now)
	case c.Key != "":
		action = "access.membership.create"
		err = insertMember(ctx, tx, c.Account, actor, c.Roles, false, now)
	default:
		_, err = tx.Exec(ctx, "UPDATE access.membership SET version=version+1 WHERE account_id=$1 AND unit_id=tenancy.current_unit()", c.Account)
		if err == nil {
			err = replaceRoles(ctx, tx, c.Account, c.Roles)
		}
	}
	if err != nil {
		return m, fmt.Errorf("save membership: %w", err)
	}
	if err := r.record(ctx, tx, action, c.Account, m.Roles, c.Roles); err != nil {
		return m, err
	}
	rows, err := r.members(ctx, tx, "", "", c.Account)
	if err != nil {
		return m, err
	}
	if len(rows) != 1 {
		return m, application.Missing
	}
	m = rows[0]
	m.AccountStatus = a.Status
	m.StaffID = a.Staff
	return m, nil
}

func insertMember(ctx context.Context, tx pgx.Tx, id, actor value.ID, roles []string, readOnly bool, now time.Time) error {
	s, _ := tenancy.From(ctx)
	tag, err := tx.Exec(ctx, `INSERT INTO access.membership(account_id,foundation_id,created_by,read_only,created_at)
 VALUES ($1,$2,$3,$4,$5) ON CONFLICT (unit_id,account_id) DO UPDATE SET
 status='active',revoked_at=NULL,ends_on=NULL,version=membership.version+1,read_only=excluded.read_only,
 created_by=excluded.created_by,created_at=excluded.created_at,foundation_id=excluded.foundation_id
 WHERE membership.status='revoked' OR membership.ends_on<= $6`, id, s.Foundation, actor, readOnly, now, value.DayOf(now))
	if err != nil {
		return fmt.Errorf("create member: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return application.Exists
	}
	return replaceRoles(ctx, tx, id, roles)
}

func replaceRoles(ctx context.Context, tx pgx.Tx, id value.ID, roles []string) error {
	if len(roles) == 0 {
		return application.InvalidRole
	}
	if _, err := tx.Exec(ctx, "DELETE FROM access.membership_role WHERE unit_id=tenancy.current_unit() AND account_id=$1", id); err != nil {
		return fmt.Errorf("clear roles: %w", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO access.membership_role(account_id,role) SELECT $1,unnest($2::text[])", id, roles); err != nil {
		return fmt.Errorf("grant roles: %w", err)
	}
	return nil
}

// The unit lock serializes retries with the initial creation and its audit entry.
func createOnce[T any](ctx context.Context, tx pgx.Tx, actor value.ID, op, key string, request any, out *T, replay *bool, fn func() error) error {
	if key == "" {
		return fn()
	}
	var same bool
	err := tx.QueryRow(ctx, `SELECT request=$4::jsonb,response FROM access.creation WHERE actor=$1 AND operation=$2 AND key=$3`, actor, op, key, request).Scan(&same, out)
	if err == nil {
		if !same {
			return application.RetryConflict
		}
		*replay = true
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("load creation: %w", err)
	}
	if err := fn(); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO access.creation(actor,operation,key,request,response) VALUES($1,$2,$3,$4,$5)", actor, op, key, request, out)
	if err != nil {
		return fmt.Errorf("save creation: %w", err)
	}
	return nil
}

func (r *Administration) currentMember(ctx context.Context, tx pgx.Tx, c application.Change, roles []string) (domain.Membership, error) {
	var m domain.Membership
	rows, err := r.members(ctx, tx, "", "", c.Account)
	if err != nil {
		return m, err
	}
	if c.Key == "" && len(rows) == 0 {
		return m, application.Missing
	}
	if len(rows) > 0 {
		m = rows[0]
	}
	if c.Key != "" && m.Status == "active" {
		return m, application.Exists
	}
	if c.Key == "" {
		if m.Version != c.Version {
			return m, application.Stale
		}
		if m.Status != "active" {
			return m, application.Revoked
		}
		if err := application.AllowRoles(roles, m.Roles); err != nil {
			return m, err
		}
	}
	if err := application.AllowRoles(roles, c.Roles); err != nil {
		return m, err
	}
	return m, nil
}
func (r *Administration) checkTarget(ctx context.Context, tx pgx.Tx, c application.Change, m domain.Membership) (application.Account, error) {
	scope, _ := tenancy.From(ctx)
	a, err := r.account(ctx, tx, c.Account)
	if err != nil {
		return a, err
	}
	if a.Foundation != scope.Foundation {
		return a, application.WrongFoundation
	}
	if a.Kind != "staff" || (!c.Revoke && a.Status != "active") {
		return a, application.InvalidRole
	}
	if m.Status == "active" && slices.Contains(m.Roles, "operator") && !slices.Contains(c.Roles, "operator") {
		return a, checkOtherOperator(ctx, tx, c.Account, value.Today(r.Clock))
	}
	return a, nil
}

// Both mutation paths hold the unit lock until the write or refusal commits.
func checkOtherOperator(ctx context.Context, tx pgx.Tx, account value.ID, on value.Date) error {
	var found bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM access.membership m
 JOIN access.membership_role r USING(unit_id,account_id)
 WHERE m.unit_id=tenancy.current_unit() AND m.account_id<>$1 AND m.status='active'
 AND NOT m.read_only AND r.role='operator' AND (m.ends_on IS NULL OR m.ends_on>$2))`, account, on).Scan(&found)
	if err != nil {
		return fmt.Errorf("check remaining operators: %w", err)
	}
	if !found {
		return application.LastOperator
	}
	return nil
}

func LockOperators(ctx context.Context, tx pgx.Tx, on value.Date) ([]value.ID, error) {
	s, ok := tenancy.From(ctx)
	if !ok || !s.Write || s.Unit == (value.ID{}) {
		return nil, application.Denied
	}
	if err := lockUnit(ctx, tx); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT m.account_id FROM access.membership m JOIN access.membership_role r USING(unit_id,account_id)
 WHERE m.unit_id=tenancy.current_unit() AND m.status='active' AND NOT m.read_only AND r.role='operator'
 AND (m.ends_on IS NULL OR m.ends_on>$1)`, on)
	if err != nil {
		return nil, fmt.Errorf("list unit operators: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return nil, fmt.Errorf("read unit operators: %w", err)
	}
	return ids, nil
}
