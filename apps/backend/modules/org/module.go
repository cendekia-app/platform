// Package org owns the organisation tree: foundation → institution → unit
// (yayasan → lembaga → satuan pendidikan; catalog PL02, F01). A unit (a TK,
// MI or MTs) is the tenant: every tenant row carries its unit_id. Every other
// module refers to these IDs.
package org

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// Name is the module's name: its schema, URL segment and fx module name.
const Name = "org"

//go:embed migrations/*.sql
var migrations embed.FS

// Module exposes global levels, scoped organisation contracts and the console
// interface trusted internal callers use.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access"}},
	fx.Provide(
		fx.Private,
		func(r *postgres.ConsoleRepository, in structureIn) application.ConsoleRepository {
			r.Audit = in.Audit
			return r
		},
		fx.Annotate(postgres.NewConsoleRepository, fx.ParamTags(``, `optional:"true"`)),
		application.NewConsole,
		fx.Annotate(func(pool *pgxpool.Pool, clock value.Clock, console db.ConsolePool) *postgres.Directory {
			d := postgres.NewDirectory(pool, clock)
			d.Console = console
			return d
		}, fx.ParamTags(``, ``, `optional:"true"`)),
	),
	fx.Provide(
		fx.Annotate(func(c db.ConsolePool) access.BoardDirectory { return postgres.BoardDirectory{Console: c} }, fx.ParamTags(`optional:"true"`)),
		func(d *postgres.Directory) tenancy.Directory { return d },
		func(d *postgres.Directory) RelayDirectory { return d },
		func(d *postgres.Directory) TransferDirectory { return d },
		func(d *postgres.Directory) Jurisdiction { return &service{d} },
		func(d *postgres.Directory) Service { return &service{d} },
		func() FeeAuthorityReader { return feeAuthority{} },
		fx.Annotate(newConsole, fx.As(new(Console))),
		fx.Annotate(postgres.NewConsoleRepository, fx.ParamTags(``, `optional:"true"`), fx.As(new(ConsoleOwnership))),
		fx.Annotate(postgres.NewConsoleRepository, fx.ParamTags(``, `optional:"true"`), fx.As(new(ConsoleNames))),
		fx.Annotate(postgres.NewConsoleRepository, fx.ParamTags(``, `optional:"true"`), fx.As(new(ConsoleTargets))),
		fx.Annotate(postgres.NewConsoleRepository, fx.ParamTags(``, `optional:"true"`), fx.As(new(ConsoleUnits))),
	),
	app.ProvideRoutes(func(d *postgres.Directory, in accessIn) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Organisation API",
			Description: "The organisation tree: a foundation (yayasan) runs institutions, and each institution runs units " +
				"(TK, MI, MTs and so on). A unit is the tenant every other module's data belongs to.",
			Tags:     []*huma.Tag{{Name: "org", Description: "Foundations, institutions and units"}},
			Register: http.Register, Contracts: func(c app.Contracts) {
				http.RegisterContracts(c, d, in.Roles, func(ctx context.Context) ([]byte, error) {
					scope, ok := tenancy.From(ctx)
					if !ok || scope.Unit == (value.ID{}) || in.Preview == nil {
						return nil, ErrNotFound
					}
					h, err := (&service{d}).Letterhead(ctx, scope.Unit)
					if err != nil {
						return nil, err
					}
					body, err := in.Preview.RenderLetterhead(ctx, h)
					if err != nil && in.Log != nil {
						in.Log.ErrorContext(ctx, "letterhead preview failed", "unit_id", scope.Unit, "error", err)
					}
					return body, err
				}, postgres.Profiles{Directory: d, Logos: in.Logos, Audit: in.ProfileAudit}, postgres.Officials{Directory: d, Audit: in.Audit, Verify: in.Verify, Publish: func(ctx context.Context, tx pgx.Tx, unit value.ID, a domain.Appointment) error {
					data, err := json.Marshal(OfficialAppointedV1{UnitID: unit, AppointmentID: a.ID, Position: a.Position, EffectiveFrom: a.Start})
					if err != nil {
						return fmt.Errorf("encode appointment event: %w", err)
					}
					return event.Publish(ctx, tx, Name, event.Event{ID: value.NewID(), Name: OfficialAppointed, UnitID: unit, OccurredAt: d.Clock.Now(), Payload: data})
				}}, structure(d, in.Structure, in.Flags))
			},
		}
	}),
	app.ProvideOutbox(Name),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

// structure is nil without an auditor: a console write that cannot be audited is not offered.
func structure(d *postgres.Directory, auditor StructureAuditor, flags *flag.Store) http.StructureStore {
	if auditor == nil {
		return nil
	}
	publish := func(ctx context.Context, tx pgx.Tx, name string, unit value.ID, payload any) error {
		data, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("encode %s: %w", name, err)
		}
		return event.Publish(ctx, tx, Name, event.Event{ID: value.NewID(), Name: name, UnitID: unit, OccurredAt: d.Clock.Now(), Payload: data})
	}
	return postgres.Structure{
		Pool: d.ConsolePool(), Clock: d.Clock, Audit: auditor,
		Approvals: func(ctx context.Context, unit value.ID) (bool, error) {
			if flags == nil {
				return false, nil
			}
			return flags.Enabled(ctx, "org.fee_authority_approval", unit, false)
		},
		Created: func(ctx context.Context, tx pgx.Tx, u domain.Summary) error {
			return publish(ctx, tx, UnitCreated, u.ID, UnitCreatedV1{UnitID: u.ID, InstitutionID: u.InstitutionID, FoundationID: u.FoundationID, Level: u.Level})
		},
		Moved: func(ctx context.Context, tx pgx.Tx, u domain.Summary, from value.ID) error {
			return publish(ctx, tx, UnitMoved, u.ID, UnitMovedV1{UnitID: u.ID, FromInstitutionID: from, ToInstitutionID: u.InstitutionID, FoundationID: u.FoundationID})
		},
		Changed: func(ctx context.Context, tx pgx.Tx, unit value.ID, fields []string) error {
			return publish(ctx, tx, UnitIdentityChanged, unit, UnitIdentityChangedV1{UnitID: unit, ChangedFields: fields})
		},
	}
}

// feeAuthority reads the rule in force inside the caller's transaction.
type feeAuthority struct{}

func (feeAuthority) FeeAuthority(ctx context.Context, tx pgx.Tx, on value.Date) (FeeAuthority, error) {
	r, err := postgres.CurrentFeeAuthority(ctx, tx, on)
	if err != nil {
		return FeeAuthority{}, err
	}
	return FeeAuthority{
		Ownership: r.Ownership, EducationStream: r.Stream, AllowedFeeKinds: r.Kinds, AcceptVoluntary: r.Voluntary, ReliefApproved: r.Relief,
		CustodyApproved: r.Custody, OpeningApproved: r.Opening, ValidFrom: r.From, ValidThrough: r.Through, AuthorityRecordID: r.ID, Revision: r.Revision,
	}, nil
}

type consoleService struct{ app *application.Console }

func newConsole(c *application.Console) *consoleService { return &consoleService{app: c} }

func (s *consoleService) EnsureFoundation(ctx context.Context, id value.ID, name string) (Foundation, bool, error) {
	f, created, err := s.app.EnsureFoundation(ctx, id, name)
	if err != nil {
		return Foundation{}, false, err
	}
	return Foundation{ID: f.ID, Name: f.Name}, created, nil
}

func (s *consoleService) EnsureInstitution(ctx context.Context, id, foundationID value.ID, name string) (Institution, bool, error) {
	inst, created, err := s.app.EnsureInstitution(ctx, id, foundationID, name)
	if err != nil {
		return Institution{}, false, err
	}
	return Institution{ID: inst.ID, FoundationID: inst.FoundationID, Name: inst.Name}, created, nil
}

func (s *consoleService) EnsureUnit(ctx context.Context, in CreateUnitInput) (Unit, bool, error) {
	u, created, err := s.app.EnsureUnit(ctx, domain.Unit{
		ID:            in.ID,
		InstitutionID: in.InstitutionID,
		Name:          in.Name,
		Level:         in.Level,
		NPSN:          in.NPSN,
		Regency:       in.Regency,
	})
	if err != nil {
		return Unit{}, false, err
	}
	return Unit{
		ID:            u.ID,
		InstitutionID: u.InstitutionID,
		Name:          u.Name,
		Level:         u.Level,
		NPSN:          u.NPSN,
	}, created, nil
}

type service struct{ d *postgres.Directory }

func (s *service) Unit(ctx context.Context, id UnitID) (UnitInfo, error) {
	units, err := s.Units(ctx, []UnitID{id})
	if err != nil {
		return UnitInfo{}, err
	}
	if len(units) == 0 {
		return UnitInfo{}, ErrNotFound
	}
	return units[0], nil
}

func (s *service) Units(ctx context.Context, ids []UnitID) ([]UnitInfo, error) {
	if len(ids) == 0 {
		return []UnitInfo{}, nil
	}
	if len(ids) > 200 {
		return nil, errors.New("org: at most 200 units")
	}
	return s.visible(ctx, ids, FoundationID{})
}

func (s *service) UnitsOfFoundation(ctx context.Context, f FoundationID) ([]UnitInfo, error) {
	if f == (FoundationID{}) {
		return nil, ErrNotFound
	}
	return s.visible(ctx, nil, f)
}

func (s *service) visible(ctx context.Context, ids []UnitID, f FoundationID) ([]UnitInfo, error) {
	if _, ok := tenancy.From(ctx); !ok {
		return nil, ErrNotFound
	}
	rows, err := s.d.Visible(ctx, ids, f)
	if err != nil {
		return nil, err
	}
	out := make([]UnitInfo, len(rows))
	for i, r := range rows {
		out[i] = UnitInfo{ID: r.ID, InstitutionID: r.InstitutionID, FoundationID: r.FoundationID, Name: r.Name, Level: r.Level, NPSN: r.NPSN, NSM: r.NSM, TimeZone: r.TimeZone}
	}
	return out, nil
}

func (s *service) FoundationContacts(ctx context.Context, f FoundationID) (FoundationContacts, error) {
	if !tenancy.IsConsole(ctx) {
		return FoundationContacts{}, ErrNotFound
	}
	exists, err := s.d.FoundationExists(ctx, f)
	if err != nil {
		return FoundationContacts{}, err
	}
	if !exists {
		return FoundationContacts{}, ErrNotFound
	}
	return FoundationContacts{}, nil
}

func (s *service) Letterhead(ctx context.Context, id UnitID) (Letterhead, error) {
	return s.LetterheadOn(ctx, id, value.DayOf(s.d.Clock.Now()))
}
func (s *service) LetterheadOn(ctx context.Context, id UnitID, on value.Date) (Letterhead, error) {
	if _, ok := tenancy.From(ctx); !ok {
		return Letterhead{}, ErrNotFound
	}
	p, err := s.d.Profile(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Letterhead{}, ErrNotFound
	}
	if err != nil {
		return Letterhead{}, err
	}
	r := p.Unit
	h := Letterhead{FoundationName: r.FoundationName, Unit: UnitInfo{ID: r.ID, InstitutionID: r.InstitutionID, FoundationID: r.FoundationID, Name: r.Name, Level: r.Level, NPSN: r.NPSN, NSM: r.NSM, TimeZone: r.TimeZone}}
	h.Phone, h.Email, h.Website, h.Tagline, h.LogoKey, h.LogoType = p.Phone, p.Email, p.Website, p.Tagline, p.LogoKey, p.LogoType
	if a := p.Address; a != nil {
		h.AddressLines = []string{a.Street, a.Village + ", " + a.District, a.Regency + ", " + a.Province + " " + a.PostalCode}
	}
	appointments, err := s.d.Appointments(ctx, id, "", &on, false)
	if err != nil {
		return Letterhead{}, err
	}
	for _, a := range appointments {
		h.Officials = append(h.Officials, Official{Position: a.Position, Name: a.Name, IdentifierKind: a.Kind, IdentifierValue: a.Number})
	}
	return h, nil
}

func (s *service) Regency(ctx context.Context, unit UnitID) (string, error) {
	region, found, err := s.d.Regency(ctx, unit)
	if err == nil && !found {
		return "", ErrNotFound
	}
	return region, err
}

type accessIn struct {
	fx.In
	Log          *slog.Logger       `optional:"true"`
	Flags        *flag.Store        `optional:"true"`
	Preview      LetterheadRenderer `optional:"true"`
	Logos        LogoStore          `optional:"true"`
	ProfileAudit ProfileAuditor     `optional:"true"`
	Audit        OfficialAuditor    `optional:"true"`
	Structure    StructureAuditor   `optional:"true"`
	Verify       OfficialVerifier   `optional:"true"`
	Roles        access.Service     `optional:"true"`
}

type structureIn struct {
	fx.In
	Audit StructureAuditor `optional:"true"`
}
