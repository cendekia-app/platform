package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

type Profiles struct {
	*Directory
	Logos interface {
		ClaimLogo(context.Context, pgx.Tx, value.ID) (key, contentType, reason string, err error)
		DownloadURL(context.Context, string) (string, error)
	}
	Audit interface {
		RecordProfile(context.Context, pgx.Tx, value.ID, map[string]string, map[string]string) error
	}
}

const profileSQL = `SELECT u.id,u.institution_id,i.foundation_id,u.name,u.level,coalesce(u.npsn,''),coalesce(u.nsm,''),u.time_zone,u.version,f.name,
 u.address,coalesce(u.phone,''),coalesce(u.email,''),coalesce(u.website,''),coalesce(u.letterhead_tagline,''),coalesce(u.logo_key,''),coalesce(u.logo_type,'')
 FROM unit u JOIN institution i ON i.id=u.institution_id JOIN foundation f ON f.id=i.foundation_id WHERE u.id=$1`

func profileTargets(p *domain.Profile) []any {
	u := &p.Unit
	return []any{&u.ID, &u.InstitutionID, &u.FoundationID, &u.Name, &u.Level, &u.NPSN, &u.NSM, &u.TimeZone, &u.Version, &u.FoundationName, &p.Address, &p.Phone, &p.Email, &p.Website, &p.Tagline, &p.LogoKey, &p.LogoType}
}
func (d *Directory) Profile(ctx context.Context, id value.ID) (domain.Profile, error) {
	var p domain.Profile
	err := db.InTenantBatch(ctx, d.pool, func(b *pgx.Batch) {
		b.Queue(profileSQL, id).QueryRow(func(row pgx.Row) error {
			if err := row.Scan(profileTargets(&p)...); err != nil {
				return fmt.Errorf("read unit profile: %w", err)
			}
			return nil
		})
	})
	return p, err
}
func (s Profiles) sign(ctx context.Context, p *domain.Profile) error {
	if p.LogoKey == "" {
		return nil
	}
	if s.Logos == nil {
		return db.ErrNoUnit
	}
	url, err := s.Logos.DownloadURL(ctx, p.LogoKey)
	if err != nil {
		return fmt.Errorf("sign unit logo: %w", err)
	}
	p.LogoURL = url
	return nil
}
func (s Profiles) Current(ctx context.Context) (domain.Profile, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return domain.Profile{}, db.ErrNoUnit
	}
	p, err := s.Profile(ctx, scope.Unit)
	if err == nil {
		err = s.sign(ctx, &p)
	}
	return p, err
}
func (s Profiles) Update(ctx context.Context, version int32, edit func(*domain.Profile), logo *value.ID) (domain.Profile, error) {
	var p domain.Profile
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) || s.Audit == nil {
		return p, db.ErrNoUnit
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := db.ScopeTx(ctx, tx); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, profileSQL+" FOR UPDATE OF u", scope.Unit).Scan(profileTargets(&p)...); err != nil {
			return fmt.Errorf("lock unit profile: %w", err)
		}
		if p.Unit.Version != version {
			return domain.ErrStale
		}
		before := p.Fields()
		edit(&p)
		if logo != nil {
			if s.Logos == nil {
				return db.ErrNoUnit
			}
			key, kind, reason, err := s.Logos.ClaimLogo(ctx, tx, *logo)
			if err != nil {
				return fmt.Errorf("claim logo: %w", err)
			}
			if reason != "" {
				return domain.InvalidLogo{Reason: reason}
			}
			p.LogoKey, p.LogoType = key, kind
		}
		if err := tx.QueryRow(ctx, `UPDATE unit SET address=$1,phone=nullif($2,''),email=nullif($3,''),website=nullif($4,''),letterhead_tagline=nullif($5,''),logo_key=nullif($6,''),logo_type=nullif($7,''),time_zone=$8,version=version+1 WHERE id=tenancy.current_unit() RETURNING version`, p.Address, p.Phone, p.Email, p.Website, p.Tagline, p.LogoKey, p.LogoType, p.Unit.TimeZone).Scan(&p.Unit.Version); err != nil {
			return fmt.Errorf("save profile: %w", err)
		}
		if err := s.Audit.RecordProfile(ctx, tx, scope.Unit, before, p.Fields()); err != nil {
			return fmt.Errorf("audit profile: %w", err)
		}
		return s.sign(ctx, &p)
	})
	if err != nil {
		return p, fmt.Errorf("commit profiles: %w", err)
	}
	return p, nil
}
