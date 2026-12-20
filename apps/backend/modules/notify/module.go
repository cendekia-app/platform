// Package notify owns telling people what needs their attention: in-app and email notifications, delivery status
// and bounces. Roadmap: EP-17.
package notify

import (
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/config"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/notify/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "notify"

//go:embed migrations/*.sql
var migrations embed.FS

type inputs struct {
	fx.In
	Pool   *pgxpool.Pool
	Config config.Config
	Clock  value.Clock    `optional:"true"`
	Access access.Service `optional:"true"`
	Audit  audit.Service  `optional:"true"`
	People people.Service `optional:"true"`
}

func newStore(in inputs) *postgres.Store {
	s := &postgres.Store{Pool: in.Pool, Clock: in.Clock, Access: in.Access, Audit: in.Audit, People: in.People, DigestKey: []byte(in.Config.PeopleDigestKey)}
	s.BaseURL = schoolOrigin(in.Config)
	if in.Config.Env == config.Local {
		if len(s.DigestKey) == 0 {
			s.DigestKey = []byte("local-synthetic-notifications")
		}
		key := make([]byte, 32)
		rand.Read(key)
		s.Sender = application.FakeSender{SigningKey: key}
	}
	return s
}

// Module owns unit inboxes and the delivery queue.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit", "auth", "org", "people"}},
	app.ProvideMigrations(Name, migrations), app.ProvideOutbox(Name),
	fx.Provide(fx.Private, newStore),
	fx.Provide(invitationMailer),
	fx.Provide(func(s *postgres.Store) Service { return s }),
	fx.Provide(func(s *postgres.Store) SuppressionEraser { return s }),
	app.ProvideRoutes(func(s *postgres.Store, cfg config.Config) app.Routes {
		h := http.Handler{Clock: s.Clock, TrustedProxy: cfg.CloudRunService != "", BalancerIP: cfg.CloudRunBalancerIP}
		if s.Access != nil && s.Clock != nil && s.Audit != nil {
			h.Inbox = s
		}
		return app.Routes{
			Module: Name, Title: "Cendekia Notify API",
			Description: "Each staff member's inbox of notices, the unit's email delivery log with retry, and the " +
				"endpoint where the email provider reports delivery events.",
			Tags:      []*huma.Tag{{Name: "notify", Description: "Notifikasi"}},
			Contracts: h.RegisterContracts,
		}
	}),
)

// Worker runs the relay consumers only in the worker process.
var Worker = fx.Invoke(func(lc fx.Lifecycle, bus event.Bus, log *slog.Logger, service Service, accounts auth.Service, units org.Service, peers org.RelayDirectory) error {
	s, ok := service.(*postgres.Store)
	if !ok {
		return errors.New("notify: worker store unavailable")
	}
	c := postgres.Consumers{Store: s, Accounts: accounts, Org: units, Peers: peers, Log: log}
	if err := c.Subscribe(bus); err != nil {
		return err
	}
	var cancel context.CancelFunc
	done := make(chan struct{})
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		var run context.Context
		run, cancel = context.WithCancel(context.Background())
		go func() {
			defer close(done)
			tick := time.NewTicker(30 * time.Second)
			defer tick.Stop()
			for {
				select {
				case <-run.Done():
					return
				case <-tick.C:
					if err := s.Sweep(run); err != nil {
						log.ErrorContext(run, "notify sweep failed")
					}
				}
			}
		}()
		return nil
	}, OnStop: func(ctx context.Context) error {
		cancel()
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
	return nil
})

// Retain applies the unit retention schedule under the reconcile login.
func Retain(ctx context.Context, url string, clock value.Clock) error {
	pool, err := db.OpenPool(ctx, url, Name, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	return (&postgres.Store{Pool: pool, Clock: clock}).Retain(ctx)
}

func invitationMailer(service Service, units org.Service) auth.InvitationMailer {
	return func(ctx context.Context, tx pgx.Tx, mail auth.InvitationMail) error {
		unit, err := units.Unit(ctx, mail.UnitID)
		if err != nil {
			return fmt.Errorf("invitation unit: %w", err)
		}
		zone, err := time.LoadLocation(unit.TimeZone)
		if err != nil {
			return fmt.Errorf("invitation time zone: %w", err)
		}
		msg := Message{Template: Invitation, To: []Recipient{{Address: mail.Address}}, SourceKey: mail.ID.String(),
			Params:       map[string]string{"unitName": unit.Name, "expiresOn": mail.ExpiresAt.In(zone).Format(time.DateOnly)},
			SecretParams: map[string]string{"link": mail.Link}}
		if mail.Reset {
			msg.Template = SignInReset
		} else {
			msg.Params["roleLabel"] = mail.RoleLabel
		}
		return service.Enqueue(ctx, tx, msg)
	}
}

// Units share the school web app. Select its first configured origin, excluding the console.
func schoolOrigin(cfg config.Config) string {
	for _, origin := range cfg.CORSOrigins {
		u, err := url.Parse(origin)
		if err != nil || u.Hostname() == "" || u.User != nil {
			continue
		}
		host := strings.ToLower(u.Hostname())
		if strings.HasPrefix(host, "admin.") || strings.HasPrefix(host, "console.") {
			continue
		}
		if u.Scheme == "https" || (cfg.Env == config.Local && u.Scheme == "http") {
			return u.Scheme + "://" + u.Host
		}
	}
	return ""
}
