// Package auth verifies Clerk sessions and maps Clerk users to Cendekia people
// (roadmap EP-02). It stores the signed-in subject with tenancy.WithSubject.
// Clerk handles identity only; roles and permissions live in the access module.
// CBT exam tokens are issued here, not by Clerk.
package auth

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "auth"

//go:embed migrations/*.sql
var migrations embed.FS

// identityIn takes the Clerk adapter when the composition root provides one.
type identityIn struct {
	Roles access.Service `optional:"true"`
	fx.In
	Directory tenancy.Directory            `optional:"true"`
	Identity  application.IdentityProvider `optional:"true"`
	Mailer    InvitationMailer             `optional:"true"`
}

// Module is the auth module. It puts session verification in front of every
// route under /api/. With an empty CLERK_SECRET_KEY (local development) every
// request passes and a warning is logged once. It serves the caller account and documents remaining operations
// (spec 0003) as contract stubs.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(http.NewInvitationLimits, func() access.Accounts { return postgres.Accounts{} }),
	fx.Provide(fx.Annotate(newDirectory, fx.As(new(Service)))),
	fx.Provide(fx.Annotate(
		func(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool, roles access.MFARequirements, clock value.Clock, limits *http.InvitationLimits) server.Middleware {
			return limits.Middleware(cfg.ClerkSecretKey, log, application.NewSessions(postgres.Accounts{Pool: pool}, roles, clock))
		},
		fx.ResultTags(`group:"api_middleware"`),
	)),
	fx.Provide(func(pool *pgxpool.Pool, clock value.Clock, in identityIn) *application.StaffInvitations {
		var identity application.IdentityProvider = application.UnwiredIdentity{}
		if in.Identity != nil {
			identity = in.Identity
		}
		// Unconfigured account, role and identity ports still fail closed.
		return &application.StaffInvitations{
			Store:       postgres.Invitations{Pool: pool, Effects: invitationEffects{AccessEffects: postgres.AccessEffects{Roles: in.Roles, Directory: in.Directory}, mail: in.Mailer}, Clock: clock},
			Permissions: application.UnwiredPermissions{}, Identity: identity, Units: application.UnwiredUnits{}, Clock: clock,
		}
	}),
	app.ProvideRoutes(func(invitations *application.StaffInvitations, limits *http.InvitationLimits) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Auth API",
			Description: "Sign-in, invitations and accounts. Staff get into Cendekia from an emailed invitation; " +
				"operators invite, deactivate and reset accounts of their unit.",
			Tags:      []*huma.Tag{{Name: "auth", Description: "Akun, undangan dan masuk"}},
			Contracts: limits.Contracts(invitations)}
	}),
)

type directory struct {
	accounts postgres.Accounts
	access   access.Service
}

func newDirectory(pool *pgxpool.Pool, permissions access.Service) *directory {
	return &directory{accounts: postgres.Accounts{Pool: pool}, access: permissions}
}

func (d *directory) lookup(ctx context.Context, ids []value.ID, staff *value.ID) ([]AccountInfo, error) {
	self, ok := Subject(ctx)
	scope, scoped := tenancy.From(ctx)
	if !ok && (!scoped || !isUnitRelay(scope)) {
		return nil, ErrNotFound
	}
	var allowed []value.ID
	if scope, scoped := tenancy.From(ctx); scoped && (staff != nil || len(ids) != 1 || ids[0] != self) {
		units := scope.Units
		if scope.Unit != (value.ID{}) {
			units = []value.ID{scope.Unit}
		}
		var err error
		allowed, err = d.access.AccountsInUnits(ctx, units)
		if err != nil {
			return nil, fmt.Errorf("account scope: %w", err)
		}
	}
	rows, err := d.accounts.Visible(ctx, self, allowed, ids, staff)
	if err != nil {
		return nil, err
	}
	out := make([]AccountInfo, 0, len(rows))
	for _, r := range rows {
		out = append(out, AccountInfo{ID: r.ID, Kind: AccountKind(r.Kind), Status: AccountStatus(r.Status), StaffID: r.StaffID, FoundationID: r.FoundationID})
	}
	return out, nil
}

func (d *directory) Accounts(ctx context.Context, ids []AccountID) ([]AccountInfo, error) {
	if len(ids) > 200 {
		return nil, errors.New("auth: at most 200 accounts")
	}
	if len(ids) == 0 {
		return []AccountInfo{}, nil
	}
	return d.lookup(ctx, ids, nil)
}

func (d *directory) Account(ctx context.Context, id AccountID) (AccountInfo, error) {
	return one(d.lookup(ctx, []value.ID{id}, nil))
}

func (d *directory) AccountOfStaff(ctx context.Context, staff value.ID) (AccountInfo, error) {
	return one(d.lookup(ctx, nil, &staff))
}

func one(rows []AccountInfo, err error) (AccountInfo, error) {
	if err != nil {
		return AccountInfo{}, err
	}
	if len(rows) != 1 {
		return AccountInfo{}, ErrNotFound
	}
	return rows[0], nil
}

var errNotImplemented = errors.New("auth: not implemented")

func (*directory) VerifiedEmail(context.Context, AccountID) (string, error) {
	return "", fmt.Errorf("ST-02.4 verified account email: %w", errNotImplemented)
}

type invitationEffects struct {
	postgres.AccessEffects
	mail InvitationMailer
}

func (e invitationEffects) Enqueue(ctx context.Context, tx pgx.Tx, i domain.Invitation, link string) error {
	if e.mail == nil {
		return e.UnwiredEffects.Enqueue(ctx, tx, i, link)
	}
	return e.mail(ctx, tx, InvitationMail{ID: i.ID, UnitID: i.UnitID, Address: i.Email, RoleLabel: strings.Join(i.Roles, ", "), ExpiresAt: i.ExpiresAt, Link: link, Reset: i.Purpose == "sign_in_reset"})
}

func isUnitRelay(scope tenancy.Scope) bool {
	return scope.Subject == event.RelaySubject && scope.Write && scope.Unit != (value.ID{}) && scope.Foundation != (value.ID{}) && len(scope.Units) == 0
}
