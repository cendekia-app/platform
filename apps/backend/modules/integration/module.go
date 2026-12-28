// Package integration lets other systems read a school and hear about changes: keys, the open API and webhooks (spec 0058).
package integration

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/messaging"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "integration"

// Module is the integration module. Everything it serves stays behind Flag.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "attendance", "audit", "org", "people", "roster"}},
	fx.Provide(fx.Private, newService, newReader, http.NewHandler),
	fx.Provide(newCourier),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideRoutes(http.Handler.Routes),
	app.ProvideMigrations(Name, migrations),
	fx.Invoke(subscribe),
)

type sources struct {
	fx.In
	Pool     *pgxpool.Pool         `optional:"true"`
	Audit    audit.Service         `optional:"true"`
	Access   access.Service        `optional:"true"`
	People   people.Service        `optional:"true"`
	Vault    people.Admissions     `optional:"true"`
	Units    org.Service           `optional:"true"`
	Roster   roster.Service        `optional:"true"`
	Terms    roster.Terms          `optional:"true"`
	Calendar attendance.SchoolDays `optional:"true"`
	Absent   attendance.Absences   `optional:"true"`
	Flags    *flag.Store           `optional:"true"`
	Bus      event.Bus             `optional:"true"`
	Clock    value.Clock
}

func (in sources) store() postgres.Store { return postgres.Store{Pool: in.Pool, Audit: in.Audit} }

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in sources) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Desk: desk(in), Store: in.store(), Secrets: secrets{in.Vault}}
}

func newReader(in sources) *application.Reader {
	if in.Pool == nil {
		return nil
	}
	return &application.Reader{Keys: postgres.Keyring{Store: in.store()}, Switch: schoolSwitch{in.Flags}, Live: records(in), Sample: application.Sample{}, Clock: in.Clock}
}

// schoolSwitch reads the flag of a school.
type schoolSwitch struct{ flags *flag.Store }

func (s schoolSwitch) On(ctx context.Context, unit value.ID) (bool, error) {
	if s.flags == nil {
		return false, nil
	}
	return s.flags.Enabled(ctx, Flag, unit, false)
}

// Reading leaves the write unit out of the scope, so row-level security refuses a write whatever a reader does (BR-002).
func (schoolSwitch) Reading(ctx context.Context, k domain.Key) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Subject: "integration:" + k.ID.String(), Unit: k.Unit})
}

// desk knows who works at the school.
type desk sources

func (d desk) Caller(ctx context.Context) (application.Person, error) {
	by := application.Person{Today: value.Today(d.Clock)}
	by.At = d.Clock.Now()
	scope, ok := tenancy.From(ctx)
	if !ok {
		return by, domain.ErrOff
	}
	on, err := schoolSwitch{d.Flags}.On(ctx, scope.Unit)
	if err != nil {
		return by, fmt.Errorf("read integration flag: %w", err)
	}
	if !on {
		return by, domain.ErrOff
	}
	if d.Access == nil || d.People == nil {
		return by, domain.ErrUnavailable
	}
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrUnavailable
	}
	staff, err := d.Access.CurrentStaff(ctx)
	switch {
	case errors.Is(err, access.ErrForbidden): // somebody without a staff record
	case err != nil:
		return by, fmt.Errorf("find caller: %w", err)
	default:
		by.Staff = &staff
	}
	return by, nil
}

func (d desk) Names(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := d.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

// secrets seals signing secrets with the key that protects what else is written about people.
type secrets struct{ vault people.Admissions }

const secretPurpose = "integration.webhook"

func (s secrets) Seal(ctx context.Context, webhook value.ID, secret string) (application.Sealed, error) {
	if s.vault == nil {
		return application.Sealed{}, domain.ErrUnavailable
	}
	text, version, err := s.vault.SealText(ctx, secretPurpose, webhook, secret)
	if err != nil {
		return application.Sealed{}, fmt.Errorf("seal webhook secret: %w", err)
	}
	return application.Sealed{Text: text, Version: version}, nil
}

func (s secrets) Open(ctx context.Context, webhook value.ID, sealed application.Sealed) (string, error) {
	if s.vault == nil {
		return "", domain.ErrUnavailable
	}
	secret, err := s.vault.OpenText(ctx, secretPurpose, webhook, sealed.Text, sealed.Version)
	if err != nil {
		return "", fmt.Errorf("open webhook secret: %w", err)
	}
	return secret, nil
}

// records reads a live school for its keys.
type records sources

func (r records) School(ctx context.Context) (domain.School, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || r.Units == nil {
		return domain.School{}, domain.ErrUnavailable
	}
	unit, err := r.Units.Unit(ctx, scope.Unit)
	if err != nil {
		return domain.School{}, fmt.Errorf("read school: %w", err)
	}
	out := domain.School{ID: unit.ID, Name: unit.Name, Level: unit.Level, NPSN: unit.NPSN, TimeZone: unit.TimeZone}
	term, running, err := r.semester(ctx)
	if running {
		out.SchoolYear, out.Semester = term.SchoolYearName, term.Number
	}
	return out, err
}

// semester returns false between two semesters.
func (r records) semester(ctx context.Context) (roster.SemesterInfo, bool, error) {
	if r.Roster == nil || r.Terms == nil {
		return roster.SemesterInfo{}, false, domain.ErrUnavailable
	}
	term, err := r.Roster.CurrentSemester(ctx, value.Today(r.Clock))
	if errors.Is(err, roster.ErrNoCurrentSemester) {
		return term, false, nil
	}
	if err != nil {
		return term, false, fmt.Errorf("read semester: %w", err)
	}
	return term, true, nil
}

func (r records) ClassGroups(ctx context.Context) ([]domain.ClassGroup, error) {
	term, running, err := r.semester(ctx)
	if err != nil || !running {
		return nil, err
	}
	rows, err := r.Terms.YearClasses(ctx, term.SchoolYearID, value.Today(r.Clock))
	if err != nil {
		return nil, fmt.Errorf("read classes: %w", err)
	}
	out := make([]domain.ClassGroup, len(rows))
	for i, c := range rows {
		out[i] = domain.ClassGroup{ID: c.ID, Name: c.Name, Grade: c.Grade}
	}
	return out, nil
}

func (r records) SchoolDays(ctx context.Context, p domain.Period) (domain.SchoolDays, error) {
	if r.Calendar == nil {
		return domain.SchoolDays{}, domain.ErrUnavailable
	}
	days, known, err := r.Calendar.SchoolDays(ctx, p.From, p.To)
	if err != nil {
		return domain.SchoolDays{}, fmt.Errorf("read school days: %w", err)
	}
	return domain.SchoolDays{Confirmed: known, Days: append([]value.Date{}, days...)}, nil
}

// class returns ErrNotFound for a class of another school and one of a closed year.
func (r records) class(ctx context.Context, id value.ID) error {
	if r.Terms == nil {
		return domain.ErrUnavailable
	}
	_, err := r.Terms.Class(ctx, id, value.Today(r.Clock))
	if errors.Is(err, roster.ErrNotFound) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("read class: %w", err)
	}
	return nil
}

func (r records) Students(ctx context.Context, class value.ID) ([]domain.Student, error) {
	if r.Roster == nil || r.People == nil {
		return nil, domain.ErrUnavailable
	}
	if err := r.class(ctx, class); err != nil {
		return nil, err
	}
	ids, err := r.Roster.StudentsIn(ctx, class, value.Today(r.Clock))
	if err != nil {
		return nil, fmt.Errorf("read students of a class: %w", err)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.People.StudentsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("read students: %w", err)
	}
	out := make([]domain.Student, len(rows))
	for i, s := range rows {
		out[i] = domain.Student{ID: s.ID, Name: s.FullName, NIS: s.NIS, Status: s.Status}
	}
	slices.SortFunc(out, domain.ByName)
	return out, nil
}

func (r records) Absences(ctx context.Context, class value.ID, p domain.Period) ([]domain.Absence, error) {
	if r.Absent == nil {
		return nil, domain.ErrUnavailable
	}
	if err := r.class(ctx, class); err != nil {
		return nil, err
	}
	rows, err := r.Absent.ClassAbsences(ctx, class, p.From, p.To)
	if err != nil {
		return nil, fmt.Errorf("count absences: %w", err)
	}
	out := make([]domain.Absence, 0, len(rows))
	for id, a := range rows {
		out = append(out, domain.Absence{Student: id, Sick: a.Sick, Excused: a.Excused, Unexcused: a.Unexcused, Complete: a.Complete})
	}
	slices.SortFunc(out, func(a, b domain.Absence) int { return strings.Compare(a.Student.String(), b.Student.String()) })
	return out, nil
}

// subscribe puts what happens to students in the outbox of webhooks. It runs wherever events are delivered.
func subscribe(in sources) error {
	if in.Bus == nil || in.Pool == nil {
		return nil
	}
	return errors.Join(
		queue(in, people.StudentCreated, func(e people.StudentCreatedV1, at time.Time) *domain.Delivery {
			return new(domain.AboutStudent(domain.StudentCreated, at, e.StudentID, nil))
		}),
		queue(in, people.StudentStatusChanged, func(e people.StudentStatusChangedV1, at time.Time) *domain.Delivery {
			return new(domain.AboutStudent(domain.StudentStatusChanged, at, e.StudentID, nil))
		}),
		queue(in, people.StudentTransferred, func(e people.StudentTransferredV1, at time.Time) *domain.Delivery {
			if e.Direction != "out" { // the school that takes the student in hears that one is created
				return nil
			}
			return new(domain.AboutStudent(domain.StudentStatusChanged, at, e.StudentID, nil))
		}),
		queue(in, roster.EnrolmentChanged, func(e roster.EnrolmentChangedV1, at time.Time) *domain.Delivery {
			return new(domain.AboutStudent(domain.StudentClassChanged, at, e.StudentID, e.ToClassGroupID))
		}),
	)
}

// queue subscribes to one event. message returns nil for an event nobody outside has to hear of.
func queue[T any](in sources, name string, message func(T, time.Time) *domain.Delivery) error {
	const handler = "integration.queue_webhooks"
	outbox, school := postgres.Outbox{Store: in.store()}, schoolSwitch{in.Flags}
	return in.Bus.Subscribe(name, handler, func(ctx context.Context, e event.Event) error {
		var payload T
		if err := json.Unmarshal(e.Payload, &payload); err != nil {
			return event.Poison(fmt.Errorf("read %s: %w", name, err))
		}
		x := message(payload, e.OccurredAt)
		if x == nil {
			return nil
		}
		if on, err := school.On(ctx, e.UnitID); err != nil || !on {
			return err
		}
		return outbox.Enqueue(ctx, handler, e, *x)
	})
}

// courier is what the worker runs. The module makes it, because its pool exists only inside the module.
type courier struct {
	outbox postgres.Outbox
	sender application.Sender
}

func newCourier(in sources, pool *pgxpool.Pool) courier {
	outbox := postgres.Outbox{Store: postgres.Store{Pool: pool, Audit: in.Audit}}
	return courier{outbox, application.Sender{
		Outbox: outbox, Carrier: messaging.New(domain.PublicAddress, nil), Secrets: secrets{in.Vault}, Switch: schoolSwitch{in.Flags}, Clock: in.Clock,
	}}
}

// Worker sends the messages that wait and removes what is older than 30 days.
var Worker = fx.Invoke(func(lc fx.Lifecycle, log *slog.Logger, c courier) {
	failed := func(err error) { log.Error("webhook worker failed", "err", err) }
	run, cancel := context.WithCancel(context.Background())
	var work sync.WaitGroup
	lc.Append(fx.Hook{OnStart: func(context.Context) error {
		work.Go(func() { c.sender.Run(run, pause, failed) })
		work.Go(func() { tidy(run, c.outbox, failed) })
		return nil
	}, OnStop: func(context.Context) error {
		cancel()
		work.Wait() // both end with run, and so does a request that is on its way
		return nil
	}})
})

const (
	pause      = 3 * time.Second // with the second of the relay, a message leaves well within the ten of NFR-004
	pruneEvery = time.Hour
)

// tidy removes what is older than 30 days (FR-006).
func tidy(ctx context.Context, outbox postgres.Outbox, failed func(error)) {
	tick := time.NewTicker(pruneEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := outbox.Prune(ctx); err != nil && ctx.Err() == nil {
				failed(err)
			}
		}
	}
}
