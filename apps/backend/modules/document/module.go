// Package document owns files and generated documents: uploads to object storage, letterhead, and PDFs such as
// passbooks and closing reports. Roadmap: EP-12.
package document

import (
	"context"
	"embed"
	"math"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"

	"github.com/danielgtaylor/huma/v2"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/document/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "document"

//go:embed migrations/*.sql
var migrations embed.FS

type claimInputs struct {
	fx.In
	Logo    LogoObjects     `optional:"true"`
	Objects EvidenceObjects `optional:"true"`
}

// Module declares upload contracts and binds unit logo operations.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"org", "access"}},
	app.ProvideMigrations(Name, migrations),
	fx.Provide(func(in logoInputs) org.LetterheadRenderer { return http.Preview{Objects: in.Objects} }),
	fx.Provide(func(lc fx.Lifecycle, cfg config.Config, in claimInputs) (UploadClaimer, error) {
		if in.Objects == nil {
			in.Objects = in.Logo
		}
		// Claims made on another module's transaction track staged objects on
		// their own connections, so callers holding every connection of that
		// pool cannot deadlock. The logo claim (logo.go) does the same from
		// document's pool while its caller holds an org transaction.
		ctx := context.Background()
		stagingPool, err := db.OpenPool(ctx, cfg.DatabaseURL, Name, 2)
		if err != nil {
			return nil, err
		}
		stagingConsole, err := db.OpenConsolePool(ctx, cfg.ConsoleDatabaseURL, 2)
		if err != nil {
			stagingPool.Close()
			return nil, err
		}
		lc.Append(fx.Hook{OnStop: func(context.Context) error {
			stagingPool.Close()
			if stagingConsole.Pool != nil {
				stagingConsole.Pool.Close()
			}
			return nil
		}})
		return postgres.Claims{Objects: in.Objects, Pool: stagingPool, Console: stagingConsole}, nil
	}),
	fx.Provide(func(pool *pgxpool.Pool, clock value.Clock, in logoInputs) postgres.Leases {
		return postgres.Leases{Pool: pool, Clock: clock, Objects: in.Objects, Console: in.Console, Units: in.Units, Authorizer: in.Authorizer, Access: in.Access}
	}, func(l postgres.Leases) UploadSigner { return signer{l} }, func(l postgres.Leases) org.LogoStore { return l }),
	app.ProvideRoutes(func(l postgres.Leases) app.Routes {
		return app.Routes{Module: Name, Title: "Cendekia Document API", Description: "Temporary uploads for units and the console.",
			Tags: []*huma.Tag{{Name: Name, Description: "Document uploads"}}, Contracts: func(c app.Contracts) {
				http.RegisterContracts(c, l)
			}}
	}))

type logoInputs struct {
	Console    db.ConsolePool   `optional:"true"`
	Units      org.ConsoleUnits `optional:"true"`
	Authorizer authz.Authorizer `optional:"true"`
	Objects    LogoObjects      `optional:"true"`
	fx.In
	Access access.Service `optional:"true"`
}

type signer struct{ postgres.Leases }

func (s signer) PresignUpload(ctx context.Context, target *org.UnitID, purpose, kind string, size int64) (Upload, error) {
	if reason := domain.Purposes[purpose].Check(kind, size); reason != "" {
		return Upload{}, domain.Invalid{Reason: reason}
	}
	if size < 1 || size > math.MaxInt32 {
		return Upload{}, domain.ErrUploadInvalid
	}
	l, err := s.Issue(ctx, target, value.NewID().String(), purpose, kind, int32(size))
	if err != nil {
		return Upload{}, err
	}
	return Upload{ID: l.ID, UploadURL: l.URL, Method: "PUT", Headers: map[string]string{"Content-Type": kind, "Content-Length": strconv.FormatInt(size, 10)}, ExpiresAt: l.ExpiresAt}, nil
}

// PurgeUploads runs document.purge_uploads with the nightly reconcile login.
func PurgeUploads(ctx context.Context, pool *pgxpool.Pool, objects PendingObjects) error {
	return postgres.PurgeUploads(ctx, pool, objects)
}
