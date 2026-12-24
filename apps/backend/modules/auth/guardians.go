package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// guardianLinkPurpose names in the PIN attempts why the PIN was asked.
const guardianLinkPurpose people.Purpose = "auth.guardian_link"

func newGuardianAccess(pool *pgxpool.Pool, clock value.Clock, cfg config.Config, in identityIn) *application.GuardianAccess {
	if in.Staff == nil || in.Audit == nil || in.Families == nil {
		return nil // an application without these modules describes the operations and serves none
	}
	var identity application.IdentityProvider = application.UnwiredIdentity{}
	if in.Identity != nil {
		identity = in.Identity
	}
	store := postgres.Guardians{Pool: pool, Audit: in.Audit, Clock: clock}
	if in.Mailer != nil {
		store.Enqueue = func(ctx context.Context, tx pgx.Tx, i domain.GuardianInvitation, email, link string) error {
			return in.Mailer(ctx, tx, InvitationMail{ID: i.ID, UnitID: i.UnitID, Address: email, RoleLabel: "Wali murid", ExpiresAt: i.ExpiresAt, Link: link})
		}
	}
	return &application.GuardianAccess{Store: store, Records: guardianRecords{in}, Identity: identity, Units: in, Clock: clock, WebOrigin: config.SchoolOrigin(cfg)}
}

type guardianRecords struct{ identityIn }

func (r guardianRecords) GuardianPIN(ctx context.Context, guardian value.ID) (bool, error) {
	g, err := r.Staff.Guardian(ctx, guardian)
	if errors.Is(err, people.ErrNotFound) {
		return false, application.ErrMissing
	}
	return err == nil && g.PINStatus != "not_set", err
}

func (r guardianRecords) CheckPIN(ctx context.Context, guardian value.ID, pin string) error {
	return r.Staff.VerifyGuardianPINFor(ctx, guardian, pin, guardianLinkPurpose)
}

func (r guardianRecords) VisibleChildren(ctx context.Context, guardian value.ID) ([]application.VisibleChild, error) {
	children, err := r.Families.Visible(ctx, guardian)
	if err != nil {
		return nil, err
	}
	out := make([]application.VisibleChild, len(children))
	for i, c := range children {
		out[i] = application.VisibleChild{ID: c.ID, Name: c.Name}
	}
	return out, nil
}

func (r guardianRecords) Foundation(ctx context.Context, unit value.ID) (value.ID, error) {
	return postgres.AccessEffects{Directory: r.Directory}.Foundation(ctx, unit)
}
