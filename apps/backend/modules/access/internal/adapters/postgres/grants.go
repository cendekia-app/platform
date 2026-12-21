package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

func (r *Administration) GrantFromInvitation(ctx context.Context, tx pgx.Tx, unit, account, inviter value.ID, roles []string) error {
	s, ok := tenancy.From(ctx)
	subject, _ := tenancy.SubjectFrom(ctx)
	if !ok || !s.Write || s.Unit != unit || unit == (value.ID{}) || s.Foundation == (value.ID{}) {
		return application.Denied
	}
	return r.accept(ctx, tx, s, subject, account, inviter, roles)
}
func (r *Administration) accept(ctx context.Context, tx pgx.Tx, s tenancy.Scope, subject string, account, inviter value.ID, roles []string) error {
	if s.Subject != subject || account.String() != subject {
		return application.Denied
	}
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if err := lockUnit(ctx, tx); err != nil {
		return err
	}
	if err := r.checkInviter(ctx, tx, inviter, roles); err != nil {
		return err
	}
	a, err := r.account(ctx, tx, account)
	if err != nil {
		return err
	}
	if a.Kind != "staff" || a.Status != "active" || a.Foundation != s.Foundation {
		return application.Denied
	}
	if err := insertMember(ctx, tx, account, account, roles, false, r.Clock.Now()); err != nil {
		return err
	}
	return r.record(ctx, tx, "access.membership.create", account, nil, roles)
}

func (r *Administration) checkInviter(ctx context.Context, tx pgx.Tx, inviter value.ID, roles []string) error {
	if inviter == (value.ID{}) || len(roles) == 0 {
		return application.ErrInvalidInvitation
	}
	members, err := r.members(ctx, tx, "", "", inviter)
	if err != nil {
		return err
	}
	if len(members) == 0 {
		member, err := r.ConsoleMember(ctx, inviter.String())
		if err != nil {
			return err
		}
		if !member {
			return application.ErrInvalidInvitation
		}
		return r.onboardingInvite(ctx, tx, inviter, roles)
	}
	actor, err := r.account(ctx, tx, inviter)
	if errors.Is(err, application.Missing) {
		return application.ErrInvalidInvitation
	}
	if err != nil {
		return err
	}
	scope, _ := tenancy.From(ctx)
	if actor.Status != "active" || actor.Kind != "staff" || actor.Foundation != scope.Foundation {
		return application.ErrInvalidInvitation
	}
	m := members[0]
	if m.Status != "active" || m.ReadOnly || application.AllowRoles(m.Roles, roles) != nil {
		return application.ErrInvalidInvitation
	}
	return nil
}

// Board changes and unit-created deliveries serialize on the foundation
// before taking any unit locks. A new unit cannot miss a concurrent grant.
func boardScope(ctx context.Context, tx pgx.Tx, f value.ID) error {
	if f == (value.ID{}) {
		return application.Denied
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.foundation_id',$1,true),pg_advisory_xact_lock(hashtextextended($1,1))`, f.String()); err != nil {
		return fmt.Errorf("lock board: %w", err)
	}
	return nil
}

func (r *Administration) GrantBoard(ctx context.Context, tx pgx.Tx, f, id value.ID) error {
	subject, _ := tenancy.SubjectFrom(ctx)
	if subject != id.String() || tenancy.HasTenantOrigin(ctx) || r.Units == nil {
		return application.Denied
	}
	if err := boardScope(ctx, tx, f); err != nil {
		return err
	}
	a, err := r.account(ctx, tx, id)
	if err != nil {
		return err
	}
	if a.Kind != "board" || a.Status != "active" || a.Foundation != f {
		return application.Denied
	}
	tag, err := tx.Exec(ctx, `INSERT INTO access.board_grant(foundation_id,account_id,created_at) VALUES($1,$2,$3)
 ON CONFLICT(foundation_id,account_id) DO UPDATE SET revoked_at=NULL,created_at=excluded.created_at WHERE board_grant.revoked_at IS NOT NULL`, f, id, r.Clock.Now())
	if err != nil {
		return fmt.Errorf("grant board: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return application.Exists
	}
	return r.boardUnits(ctx, tx, f, id, false)
}

func (r *Administration) boardUnits(ctx context.Context, tx pgx.Tx, f, id value.ID, revoke bool) error {
	units, err := r.Units.BoardUnits(ctx, f)
	if err != nil {
		return err
	}
	subject, _ := tenancy.SubjectFrom(ctx)
	for _, unit := range units {
		scoped := tenancy.With(ctx, tenancy.Scope{Unit: unit, Foundation: f, Write: true, Subject: subject})
		if err := db.ScopeTx(scoped, tx); err != nil {
			return err
		}
		if err := lockUnit(scoped, tx); err != nil {
			return err
		}
		if err := r.boardMember(scoped, tx, id, revoke); err != nil {
			return err
		}
	}
	return db.ScopeTx(tenancy.With(ctx, tenancy.Scope{}), tx)
}

func (r *Administration) boardMember(ctx context.Context, tx pgx.Tx, id value.ID, revoke bool) error {
	roles := []string{"foundation_board"}
	if revoke {
		tag, err := tx.Exec(ctx, `UPDATE access.membership SET status='revoked',revoked_at=$2,version=version+1
 WHERE account_id=$1 AND unit_id=tenancy.current_unit() AND read_only AND status='active'
 AND EXISTS(SELECT FROM access.membership_role WHERE account_id=$1 AND role='foundation_board' AND unit_id=tenancy.current_unit())`, id, r.Clock.Now())
		if err != nil {
			return fmt.Errorf("revoke board membership: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		return r.record(ctx, tx, "access.membership.revoke", id, roles, nil)
	}
	if err := insertMember(ctx, tx, id, id, roles, true, r.Clock.Now()); err != nil {
		if errors.Is(err, application.Exists) {
			return nil
		}
		return err
	}
	return r.record(ctx, tx, "access.membership.create", id, nil, roles)
}

func readBoard(ctx context.Context, tx pgx.Tx, f value.ID) ([]domain.BoardMember, error) {
	rows, err := tx.Query(ctx, `SELECT account_id,foundation_id,created_at FROM access.board_grant
 WHERE foundation_id=$1 AND revoked_at IS NULL ORDER BY created_at,account_id`, f)
	if err != nil {
		return nil, fmt.Errorf("list board: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.BoardMember])
	if err != nil {
		return nil, fmt.Errorf("collect board: %w", err)
	}
	return out, nil
}

func (r *Administration) Board(ctx context.Context, f value.ID) ([]domain.BoardMember, error) {
	var out []domain.BoardMember
	if !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) {
		return nil, application.Denied
	}
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := boardScope(ctx, tx, f); err != nil {
			return err
		}
		var err error
		out, err = readBoard(ctx, tx, f)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("board accounts: %w", err)
	}
	return out, nil
}

func (r *Administration) RevokeBoard(ctx context.Context, f, id value.ID) (domain.BoardMember, error) {
	var out domain.BoardMember
	if !tenancy.IsConsoleIdentity(ctx) || tenancy.HasTenantOrigin(ctx) || r.Units == nil {
		return out, application.Denied
	}
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := boardScope(ctx, tx, f); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `UPDATE access.board_grant SET revoked_at=$3 WHERE foundation_id=$1 AND account_id=$2 AND revoked_at IS NULL
 RETURNING account_id,foundation_id,created_at`, f, id, r.Clock.Now()).Scan(&out.AccountID, &out.FoundationID, &out.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.Missing
		}
		if err != nil {
			return fmt.Errorf("revoke board grant: %w", err)
		}
		return r.boardUnits(ctx, tx, f, id, true)
	})
	if err != nil {
		return out, fmt.Errorf("revoke board: %w", err)
	}
	return out, nil
}

func (r *Administration) eventScope(ctx context.Context, e event.Event, unit value.ID) (context.Context, error) {
	if unit != e.UnitID || unit == (value.ID{}) || r.Directory == nil {
		return ctx, application.Denied
	}
	if s, ok := tenancy.From(ctx); ok && s.Unit != unit {
		return ctx, application.Denied
	}
	s := tenancy.Scope{Unit: unit, Write: true}
	bindings, err := r.Directory.Bindings(tenancy.With(ctx, s))
	if err != nil {
		return ctx, err
	}
	s.Foundation = bindings[unit]
	if s.Foundation == (value.ID{}) {
		return ctx, application.Missing
	}
	return tenancy.WithActor(tenancy.With(ctx, s), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "access"}), nil
}

func (r *Administration) UnitCreated(ctx context.Context, e event.Event) error {
	var p struct {
		Unit       value.ID `json:"unitId"`
		Foundation value.ID `json:"foundationId"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return fmt.Errorf("decode unit: %w", err)
	}
	ctx, err := r.eventScope(ctx, e, p.Unit)
	if err != nil {
		return err
	}
	s, _ := tenancy.From(ctx)
	if p.Foundation != s.Foundation {
		return application.Denied
	}
	return event.Once(ctx, r.pool, "access.extend_board", e, func(ctx context.Context, tx pgx.Tx) error {
		if err := boardScope(ctx, tx, p.Foundation); err != nil {
			return err
		}
		if err := lockUnit(ctx, tx); err != nil {
			return err
		}
		members, err := readBoard(ctx, tx, p.Foundation)
		if err != nil {
			return err
		}
		for _, m := range members {
			if err := r.boardMember(ctx, tx, m.AccountID, false); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Administration) AssignmentEnded(ctx context.Context, e event.Event) error {
	var p struct {
		Unit      value.ID   `json:"unitId"`
		Staff     value.ID   `json:"staffId"`
		Ends      value.Date `json:"endsOn"`
		Remaining int32      `json:"activeAssignmentsLeft"`
	}
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return fmt.Errorf("decode assignment: %w", err)
	}
	ctx, err := r.eventScope(ctx, e, p.Unit)
	if err != nil {
		return err
	}
	if p.Staff == (value.ID{}) || p.Ends.IsZero() || p.Remaining < 0 {
		return application.Denied
	}
	return event.Once(ctx, r.pool, "access.end_assignment", e, func(ctx context.Context, tx pgx.Tx) error {
		if p.Remaining > 0 {
			return nil
		}
		if err := lockUnit(ctx, tx); err != nil {
			return err
		}
		members, err := r.members(ctx, tx, "active", "", value.ID{})
		if err != nil {
			return err
		}

		for _, m := range members {
			if slices.Contains(m.Roles, "foundation_board") {
				continue
			}
			a, err := r.account(ctx, tx, m.AccountID)
			if err != nil {
				return err
			}
			if a.Staff == nil || *a.Staff != p.Staff {
				continue
			}
			return r.expireAssignment(ctx, tx, m, p.Unit, p.Ends)
		}
		return nil
	})
}

func (r *Administration) refuseExpiry(ctx context.Context, tx pgx.Tx, p domain.OperatorExpiryRefusedV1) error {
	if err := r.record(ctx, tx, "access.membership.expiry_refused", p.AccountID, nil, nil); err != nil {
		return err
	}
	alert, err := event.New(domain.OperatorExpiryRefused, p.UnitID, r.Clock.Now(), p)
	if err != nil {
		return err
	}
	return event.Publish(ctx, tx, "access", alert)
}

func (r *Administration) expireAssignment(ctx context.Context, tx pgx.Tx, m domain.Membership, unit value.ID, ends value.Date) error {
	end := ends.AddDays(1)
	if slices.Contains(m.Roles, "operator") {
		on := end
		if today := value.Today(r.Clock); on.Before(today) {
			on = today
		}
		if err := r.checkOtherOperator(ctx, tx, m.AccountID, on); errors.Is(err, application.LastOperator) {
			return r.refuseExpiry(ctx, tx, domain.OperatorExpiryRefusedV1{UnitID: unit, AccountID: m.AccountID, EndsOn: ends})
		} else if err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE access.membership SET ends_on=least(ends_on,$1),version=version+1 WHERE account_id=$2 AND unit_id=tenancy.current_unit()`, end, m.AccountID); err != nil {
		return fmt.Errorf("end assignment: %w", err)
	}
	return r.record(ctx, tx, "access.membership.expire", m.AccountID, m.Roles, nil)
}

func ScopeBoardInvitations(ctx context.Context, tx pgx.Tx, f value.ID) error {
	scope, ok := tenancy.From(ctx)
	if !ok || !tenancy.IsConsoleIdentity(ctx) || scope.Foundation != f || !scope.Write {
		return application.Denied
	}
	return boardScope(ctx, tx, f)
}
