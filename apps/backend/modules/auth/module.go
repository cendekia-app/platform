// Package auth verifies Clerk sessions and maps Clerk users to Cendekia people
// (roadmap EP-02). It stores the signed-in subject with tenancy.WithSubject.
// Clerk handles identity only; roles and permissions live in the access module.
// CBT exam tokens are issued here, not by Clerk.
package auth

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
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
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "auth"

//go:embed migrations/*.sql
var migrations embed.FS

// identityIn takes the Clerk adapter when the composition root provides one.
// SessionKeys fetches the public keys of session tokens. Without one the module asks Clerk.
type SessionKeys = http.SessionKeys

type identityIn struct {
	Staff   people.Service        `optional:"true"`
	Org     org.Service           `optional:"true"`
	Audit   audit.Service         `optional:"true"`
	Boards  access.BoardDirectory `optional:"true"`
	Console db.ConsolePool        `optional:"true"`
	Roles   access.Service        `optional:"true"`
	fx.In
	Directory tenancy.Directory            `optional:"true"`
	Identity  application.IdentityProvider `optional:"true"`
	Mailer    InvitationMailer             `optional:"true"`
	Families  access.Families              `optional:"true"`
	Births    people.Births                `optional:"true"`
}

// Module is the auth module. It puts session verification in front of every
// route under /api/. With an empty CLERK_SECRET_KEY (local development) every
// request passes and a warning is logged once. It serves accounts and invitations (spec 0003).
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "org", "people"}},
	app.ProvideMigrations(Name, migrations), app.ProvideOutbox(Name),
	fx.Provide(func(pool *pgxpool.Pool, identity IdentityProvider, clock value.Clock) providerWorker {
		return providerWorker{postgres.Invitations{Pool: pool, Identity: identity, Clock: clock, Audit: audit.NewService(pool)}}
	}),
	fx.Provide(http.NewInvitationLimits, func() access.Accounts { return postgres.Accounts{} }),
	fx.Provide(fx.Annotate(newDirectory, fx.As(new(Service)))),
	fx.Provide(fx.Annotate(
		func(cfg config.Config, log *slog.Logger, pool *pgxpool.Pool, roles access.MFARequirements, clock value.Clock, limits *http.InvitationLimits, keys http.SessionKeys) server.Middleware {
			return limits.Middleware(cfg.ClerkSecretKey, log, application.NewSessions(postgres.Accounts{Pool: pool}, roles, clock), keys)
		},
		fx.ParamTags(``, ``, ``, ``, ``, ``, `optional:"true"`),
		fx.ResultTags(`group:"api_middleware"`),
	)),
	fx.Provide(func(pool *pgxpool.Pool, clock value.Clock, cfg config.Config, in identityIn) *application.StaffInvitations {
		var identity application.IdentityProvider = application.UnwiredIdentity{}
		if in.Identity != nil {
			identity = in.Identity
		}
		origin := config.SchoolOrigin(cfg)
		store := postgres.Invitations{Pool: pool, Clock: clock, Identity: identity, WebOrigin: origin, Roles: in.Roles, Audit: in.Audit, Console: in.Console, Boards: in.Boards,
			Effects: invitationEffects{AccessEffects: postgres.AccessEffects{Roles: in.Roles, Directory: in.Directory, Accounts: postgres.Accounts{Pool: pool}}, mail: in.Mailer}}
		var lifecycle application.Lifecycle
		if in.Roles != nil && in.Audit != nil {
			lifecycle = store
		}
		return &application.StaffInvitations{Store: store, Lifecycle: lifecycle, Permissions: in, Identity: identity, Units: in, Names: in, Clock: clock, WebOrigin: origin}
	}),
	fx.Provide(newCaller, newGuardianAccess, newStudentAccess, func(pool *pgxpool.Pool) FamilyLinks { return postgres.Accounts{Pool: pool} }),
	app.ProvideRoutes(func(invitations *application.StaffInvitations, guardians *application.GuardianAccess, students *application.StudentAccess, limits *http.InvitationLimits) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Auth API",
			Description: "Sign-in, invitations and accounts. Staff get into Cendekia from an emailed invitation; " +
				"operators invite, deactivate and reset accounts of their unit.",
			Tags:      []*huma.Tag{{Name: "auth", Description: "Akun, undangan dan masuk"}},
			Contracts: limits.Contracts(invitations, guardians, students)}
	}),
)

type identityOnly struct {
	fx.In
	Provider IdentityProvider `optional:"true"`
}
type directory struct {
	identity IdentityProvider
	accounts postgres.Accounts
	access   access.Service
}

func newDirectory(pool *pgxpool.Pool, permissions access.Service, in identityOnly) *directory {
	return &directory{identity: in.Provider, accounts: postgres.Accounts{Pool: pool}, access: permissions}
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

func (d *directory) VerifiedEmail(ctx context.Context, id AccountID) (string, error) {
	if _, err := d.Account(ctx, id); err != nil {
		return "", err
	}
	if d.identity == nil {
		return "", application.ErrIdentityUnavailable
	}
	user, err := d.accounts.Identity(ctx, id)
	if err != nil {
		return "", err
	}
	return d.identity.PrimaryVerifiedEmail(ctx, user)
}

func (in identityIn) CheckStaff(ctx context.Context, id value.ID, on value.Date) error {
	if in.Staff == nil {
		return application.ErrUnavailable
	}
	if err := in.Staff.StaffAssignable(ctx, id, on); err != nil {
		if errors.Is(err, people.ErrNotFound) {
			return application.ErrMissing
		}
		return err
	}
	return nil
}

func (in identityIn) CanGrant(ctx context.Context, roles []string) error {
	if in.Roles == nil {
		return application.ErrUnavailable
	}
	return in.Roles.CanGrant(ctx, roles)
}

func (in identityIn) UnitName(ctx context.Context, id value.ID) (string, error) {
	if in.Org == nil {
		return "", application.ErrUnavailable
	}
	u, err := in.Org.Unit(tenancy.With(ctx, tenancy.Scope{Unit: id}), id)
	return u.Name, err
}

func (in identityIn) PersonName(ctx context.Context, account, staff, foundation value.ID, on value.Date) string {
	if in.Roles == nil || in.Staff == nil {
		return ""
	}
	memberships, err := in.Roles.MembershipsOf(tenancy.WithSubject(ctx, account.String()), account)
	if err != nil {
		return ""
	}
	for _, m := range memberships {
		info, err := in.Staff.Staff(tenancy.With(ctx, tenancy.Scope{Unit: m.UnitID, Foundation: foundation, Subject: account.String()}), staff, on)
		if err == nil && info.FullName != "" {
			return info.FullName
		}
	}
	return ""
}

type invitationEffects struct {
	postgres.AccessEffects
	mail InvitationMailer
}

func (e invitationEffects) Enqueue(ctx context.Context, tx pgx.Tx, i domain.Invitation, link string) error {
	if e.mail == nil {
		return application.ErrUnavailable
	}
	if i.PreviousEmail != "" {
		if err := e.mail(ctx, tx, InvitationMail{ID: i.ID, UnitID: i.UnitID, Address: i.PreviousEmail, Moved: true}); err != nil {
			return err
		}
	}
	return e.mail(ctx, tx, InvitationMail{ID: i.ID, UnitID: i.UnitID, Address: i.Email, RoleLabel: roleLabel(i.Roles), ExpiresAt: i.ExpiresAt, Link: link, Reset: i.Purpose == "relink"})
}

func isUnitRelay(scope tenancy.Scope) bool {
	return scope.Subject == event.RelaySubject && scope.Write && scope.Unit != (value.ID{}) && scope.Foundation != (value.ID{}) && len(scope.Units) == 0
}

// Maintain expires outstanding links and reconciles durable provider work on the nightly job login.
func Maintain(ctx context.Context, url string, identity IdentityProvider, clock value.Clock) error {
	pool, err := db.OpenPool(ctx, url, Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	return (postgres.Invitations{Pool: pool, Clock: clock, Identity: identity, Audit: audit.NewService(pool)}).Maintain(ctx)
}

type providerWorker struct{ postgres.Invitations }

// Worker subscribes only in the process running the outbox relay.
var Worker = fx.Invoke(func(w providerWorker, bus event.Bus) error { return w.Subscribe(bus) })

func roleLabel(roles []string) string {
	labels := map[string]string{"operator": "Operator", "treasurer": "Bendahara", "teller": "Teller", "homeroom_teacher": "Wali kelas", "teacher": "Guru mapel", "principal": "Kepala sekolah", "foundation_board": "Pengurus yayasan"}
	names := make([]string, 0, len(roles))
	for _, role := range roles {
		names = append(names, labels[role])
	}
	return strings.Join(names, ", ")
}

// guardianLinkPurpose names in the PIN attempts why the PIN was asked.
const guardianLinkPurpose people.Purpose = "auth.guardian_link"

func newGuardianAccess(pool *pgxpool.Pool, clock value.Clock, cfg config.Config, in identityIn) *application.GuardianAccess {
	if in.Staff == nil || in.Audit == nil || in.Families == nil {
		return nil // an application without these modules describes the operations and serves none
	}
	records := guardianRecords{in}
	person, _ := newPersonAccess(pool, clock, cfg, in, postgres.Guardians, "/undangan-wali", "Wali murid")
	person.Admission = application.GuardianAdmission{Records: records}
	return &application.GuardianAccess{PersonAccess: person, Records: records}
}

func newStudentAccess(pool *pgxpool.Pool, clock value.Clock, cfg config.Config, in identityIn) *application.StudentAccess {
	if in.Births == nil || in.Audit == nil || in.Families == nil {
		return nil
	}
	records := studentRecords{in}
	person, store := newPersonAccess(pool, clock, cfg, in, postgres.Students, "/undangan-siswa", "Siswa")
	person.Admission = application.StudentAdmission{Records: records, Attempts: store}
	return &application.StudentAccess{PersonAccess: person, Records: records}
}

func newPersonAccess(pool *pgxpool.Pool, clock value.Clock, cfg config.Config, in identityIn, kind postgres.PersonKind, page, label string) (application.PersonAccess, postgres.People) {
	var identity application.IdentityProvider = application.UnwiredIdentity{}
	if in.Identity != nil {
		identity = in.Identity
	}
	store := postgres.People{Kind: kind, Pool: pool, Audit: in.Audit, Clock: clock}
	if in.Mailer != nil {
		store.Enqueue = func(ctx context.Context, tx pgx.Tx, i domain.PersonInvitation, email, link string) error {
			return in.Mailer(ctx, tx, InvitationMail{ID: i.ID, UnitID: i.UnitID, Address: email, RoleLabel: label, ExpiresAt: i.ExpiresAt, Link: link})
		}
	}
	return application.PersonAccess{Store: store, Identity: identity, Units: in, Foundations: postgres.AccessEffects{Directory: in.Directory}, Clock: clock,
		Page: strings.TrimRight(config.SchoolOrigin(cfg), "/") + page}, store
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

type studentRecords struct{ identityIn }

func (r studentRecords) Standing(ctx context.Context, student value.ID) (string, error) {
	standing, err := r.Families.StudentStanding(ctx, student)
	if errors.Is(err, access.ErrNoStudent) {
		return "", application.ErrMissing
	}
	return string(standing), err
}

func (r studentRecords) BornOn(ctx context.Context, student value.ID) (value.Date, error) {
	return r.Births.BornOn(ctx, student)
}

type caller struct{ identity IdentityProvider }

func newCaller(in identityOnly) Caller { return caller{identity: in.Provider} }

func (caller) Key(ctx context.Context) string {
	user := http.SignedInUser(ctx)
	if user == "" {
		return ""
	}
	sum := sha256.Sum256([]byte("cendekia.caller:" + user))
	return hex.EncodeToString(sum[:])
}

func (c caller) VerifiedEmail(ctx context.Context) (string, error) {
	user := http.SignedInUser(ctx)
	if user == "" || c.identity == nil {
		return "", application.ErrIdentityUnavailable
	}
	return c.identity.PrimaryVerifiedEmail(ctx, user) //nolint:wrapcheck // Callers compare auth's own errors.
}
