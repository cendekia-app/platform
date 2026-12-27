package postgres

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

const authoritySelect = `SELECT id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,
 custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,jurisdiction,decreed_on,status,proposed_by,
 proposed_at,decided_by,decided_at,decision_note,version FROM org.fee_authority `

func scanAuthority(row pgx.CollectableRow) (domain.FeeAuthorityRecord, error) {
	var r domain.FeeAuthorityRecord
	err := row.Scan(&r.ID, &r.UnitID, &r.Revision, &r.Ownership, &r.Stream, &r.Kinds, &r.Voluntary, &r.Relief,
		&r.Custody, &r.Opening, &r.From, &r.Through, &r.Issuer, &r.DecreeNumber, &r.Jurisdiction, &r.DecreedOn, &r.Status, &r.ProposedBy,
		&r.ProposedAt, &r.DecidedBy, &r.DecidedAt, &r.Note, &r.Version)
	if err != nil {
		return r, fmt.Errorf("scan fee authority: %w", err)
	}
	return r, nil
}

func authorities(ctx context.Context, tx pgx.Tx, where string, args ...any) ([]domain.FeeAuthorityRecord, error) {
	rows, err := tx.Query(ctx, authoritySelect+where, args...)
	if err != nil {
		return nil, fmt.Errorf("read fee authorities: %w", err)
	}
	out, err := pgx.CollectRows(rows, scanAuthority)
	if err != nil {
		return nil, fmt.Errorf("read fee authorities: %w", err)
	}
	return out, nil
}

// authorityLock is held shared by a posting and exclusive by a change, so a rule cannot end between check and posting.
func authorityLock(unit value.ID) string { return "org.fee_authority:" + unit.String() }

// FeeAuthorities lists a unit's fee rules, newest first.
func (s Structure) FeeAuthorities(ctx context.Context, unit value.ID) ([]domain.FeeAuthorityRecord, error) {
	var out []domain.FeeAuthorityRecord
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1", unit); err != nil {
			return err
		}
		var err error
		out, err = authorities(ctx, tx, "WHERE unit_id=$1 ORDER BY revision DESC LIMIT 50", unit)
		return err
	})
	return out, err
}

type newFeeAuthority struct {
	Unit value.ID
	Rule domain.FeeRule
}

// ProposeFeeAuthority stores a rule that waits for another member of staff. It lets the unit collect nothing yet.
func (s Structure) ProposeFeeAuthority(ctx context.Context, actor value.ID, key string, unit value.ID, rule domain.FeeRule) (domain.FeeAuthorityRecord, bool, error) {
	rule, err := rule.Clean(value.Today(s.Clock))
	if err != nil {
		return domain.FeeAuthorityRecord{}, false, err
	}
	return createOnce(ctx, s, actor, key, newFeeAuthority{unit, rule}, func(tx pgx.Tx) (domain.FeeAuthorityRecord, error) {
		none := domain.FeeAuthorityRecord{}
		if _, err := one[domain.Summary](ctx, tx, unitSelect+"WHERE u.id=$1", unit); err != nil {
			return none, err
		}
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", authorityLock(unit)); err != nil {
			return none, fmt.Errorf("lock fee authority: %w", err)
		}
		past, err := authorities(ctx, tx, "WHERE unit_id=$1 AND (status='proposed' OR revision=(SELECT max(revision) FROM org.fee_authority WHERE unit_id=$1)) ORDER BY revision DESC", unit)
		if err != nil {
			return none, err
		}
		revision := int32(1)
		for i, r := range past {
			if r.Status == "proposed" {
				return none, domain.ErrAuthorityPending
			}
			if i == 0 {
				revision = r.Revision + 1
			}
		}
		id := value.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,
 relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,jurisdiction,decreed_on,proposed_by,proposed_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`, id, unit, revision, rule.Ownership, rule.Stream, rule.Kinds, rule.Voluntary,
			rule.Relief, rule.Custody, rule.Opening, rule.From, rule.Through, rule.Issuer, rule.DecreeNumber, rule.Jurisdiction, rule.DecreedOn, actor, s.Clock.Now()); err != nil {
			return none, fmt.Errorf("propose fee authority: %w", err)
		}
		return s.keptAuthority(ctx, tx, id, nil, "org.fee_authority.propose")
	})
}

// DecideFeeAuthority approves, rejects or stops a rule.
func (s Structure) DecideFeeAuthority(ctx context.Context, actor, unit, id value.ID, version int32, decision, note string) (domain.FeeAuthorityRecord, error) {
	if decision == "approve" {
		on := false
		if s.Approvals != nil {
			var err error
			if on, err = s.Approvals(ctx, unit); err != nil {
				return domain.FeeAuthorityRecord{}, err
			}
		}
		if !on {
			return domain.FeeAuthorityRecord{}, domain.ErrAuthorityApproval
		}
	}
	var out domain.FeeAuthorityRecord
	err := db.InConsoleTx(ctx, s.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", authorityLock(unit)); err != nil {
			return fmt.Errorf("lock fee authority: %w", err)
		}
		found, err := authorities(ctx, tx, "WHERE id=$1 AND unit_id=$2", id, unit)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return domain.ErrMissingNode
		}
		before := found[0]
		if before.Version != version {
			return domain.StaleError{Current: before.Version}
		}
		status, err := before.Decide(actor, decision)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE org.fee_authority SET status=$2,decided_by=$3,decided_at=$4,decision_note=$5,version=version+1 WHERE id=$1", id, status, actor, s.Clock.Now(), note); err != nil {
			return fmt.Errorf("decide fee authority: %w", err)
		}
		out, err = s.keptAuthority(ctx, tx, id, &before, "org.fee_authority.decide")
		return err
	})
	return out, err
}

func (s Structure) keptAuthority(ctx context.Context, tx pgx.Tx, id value.ID, before *domain.FeeAuthorityRecord, action string) (domain.FeeAuthorityRecord, error) {
	found, err := authorities(ctx, tx, "WHERE id=$1", id)
	if err != nil {
		return domain.FeeAuthorityRecord{}, err
	}
	if len(found) != 1 {
		return domain.FeeAuthorityRecord{}, domain.ErrMissingNode
	}
	fields := func(r *domain.FeeAuthorityRecord) map[string]string {
		if r == nil {
			return nil
		}
		return map[string]string{
			"authorityId": r.ID.String(), "revision": strconv.Itoa(int(r.Revision)), "status": r.Status, "ownership": r.Ownership,
			"allowedFeeKinds": strings.Join(r.Kinds, ","), "validFrom": r.From.String(), "validThrough": r.Through.String(),
		}
	}
	return found[0], s.Audit.RecordStructure(ctx, tx, action, found[0].UnitID, fields(before), fields(&found[0]))
}

// CurrentFeeAuthority reads the rule in force for the caller's unit inside its transaction and holds it until commit. The newest
// decided revision covering the day wins, so a stopped rule is never replaced by the one before it.
func CurrentFeeAuthority(ctx context.Context, tx pgx.Tx, on value.Date) (domain.FeeAuthorityRecord, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return domain.FeeAuthorityRecord{}, domain.ErrNoFeeAuthority
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock_shared(hashtextextended($1,0))", authorityLock(scope.Unit)); err != nil {
		return domain.FeeAuthorityRecord{}, fmt.Errorf("hold fee authority: %w", err)
	}
	found, err := authorities(ctx, tx, `WHERE unit_id=$1 AND status IN ('approved','revoked') AND valid_from<=$2 AND valid_through>=$2
 ORDER BY revision DESC LIMIT 1`, scope.Unit, on)
	if err != nil {
		return domain.FeeAuthorityRecord{}, err
	}
	if len(found) == 0 || found[0].Status != "approved" {
		return domain.FeeAuthorityRecord{}, domain.ErrNoFeeAuthority
	}
	return found[0], nil
}
