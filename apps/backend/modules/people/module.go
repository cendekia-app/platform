// Package people owns the people a school works with: students with their status history, guardians linked across
// units, and staff with their positions. Roadmap: EP-06.
package people

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "people"

//go:embed migrations/*.sql
var migrations embed.FS

// Module serves students. Guardian, transfer and staff operations follow in their stories.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "audit", "setting", "entitlement"}},
	fx.Provide(fx.Private, postgres.NewVault, newStore, newStaffStore, newHTTP),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)))),
	app.ProvideOutbox(Name),
	app.ProvideRoutes(func(h *http.Students) app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia People API",
			Description: "Students, guardians and staff of a unit. A person belongs to the foundation, " +
				"and each unit sees only its own students, links and assignments.",
			Tags:             []*huma.Tag{{Name: "people", Description: "Students, guardians and staff"}},
			Contracts:        h.RegisterContracts,
			WriteConventions: true,
		}
	}),
	app.ProvideMigrations(Name, migrations),
)

type inputs struct {
	fx.In
	Pool     *pgxpool.Pool
	Clock    value.Clock
	Vault    *postgres.Vault
	Access   access.Service      `optional:"true"`
	Audit    audit.Service       `optional:"true"`
	Settings setting.Service     `optional:"true"`
	Quota    entitlement.Service `optional:"true"`
}

func newStore(in inputs) *postgres.StudentStore {
	s := postgres.NewStudentStore(in.Pool, in, in, in)
	s.Vault = in.Vault
	s.Quota = in.Quota
	return s
}

func newStaffStore(s *postgres.StudentStore) *postgres.StaffStore { return postgres.NewStaffStore(s) }

func newHTTP(in inputs, s *postgres.StudentStore, staff *postgres.StaffStore) *http.Students {
	return &http.Students{
		Use: application.NewStudents(s, in.Vault, nil, in, in.Clock), Directory: s, Access: in.Access, Audit: in.Audit, Core: in.Quota,
		Staff: application.NewStaff(staff, in.Vault, in, in.Clock), Clock: in.Clock,
	}
}

// FoundationOf uses the authenticated unit binding supplied by tenancy.
func (inputs) FoundationOf(ctx context.Context, unit value.ID) (value.ID, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit != unit || scope.Foundation == (value.ID{}) {
		return value.ID{}, tenancy.ErrForbidden
	}
	return scope.Foundation, nil
}

func (in inputs) NextNIS(ctx context.Context, tx pgx.Tx) (string, bool, error) {
	if in.Settings == nil {
		return "", false, application.ErrUnavailable
	}
	var on bool
	today := value.Today(in.Clock)
	if err := in.Settings.Policy(ctx, "people.nis_auto_number", today, &on); err != nil || !on {
		return "", false, err
	}
	n, err := in.Settings.NextNumber(ctx, tx, "people.nis", today)
	return n, true, err
}

func (in inputs) Record(ctx context.Context, tx pgx.Tx, a application.AuditEntry) error {
	if in.Audit == nil {
		return application.ErrAudit
	}
	e := audit.Entry{Action: a.Permission, TargetType: "people.student", TargetID: a.TargetID}
	if strings.HasPrefix(a.Permission, "people.staff") {
		e.TargetType = "people.staff"
	}
	for _, c := range a.Changes {
		old, err := json.Marshal(c.Old)
		if err != nil {
			return application.ErrAudit
		}
		next, err := json.Marshal(c.New)
		if err != nil {
			return application.ErrAudit
		}
		if c.Field == "status" && a.Permission == application.PermStudentStatus {
			switch c.New {
			case "graduated":
				e.Action = "people.student.graduate"
			case "withdrawn":
				e.Action = "people.student.withdraw"
			}
		}
		e.Changes = append(e.Changes, audit.Change{Field: c.Field, Old: old, New: next})
	}
	if err := in.Audit.Record(ctx, tx, e); err != nil {
		return application.ErrAudit
	}
	return nil
}

func (inputs) StudentCreated(ctx context.Context, s domain.Student, admission string, at time.Time) (event.Event, error) {
	scope, _ := tenancy.From(ctx)
	return event.New(StudentCreated, scope.Unit, at, StudentCreatedV1{StudentID: s.ID, UnitID: scope.Unit, FoundationID: scope.Foundation, Admission: admission, OccurredOn: s.StatusSince})
}

// AssignmentEnded publishes the staff member's remaining active assignments in this unit for roster (FR-055).
func (inputs) AssignmentEnded(ctx context.Context, a domain.StaffAssignment, staff value.ID, left int32, at time.Time) (event.Event, error) {
	scope, _ := tenancy.From(ctx)
	return event.New(StaffAssignmentEnded, scope.Unit, at, StaffAssignmentEndedV1{AssignmentID: a.ID, StaffID: staff, UnitID: scope.Unit, Position: a.Position, EndsOn: a.EndsOn, ActiveAssignmentsLeft: left})
}

func (inputs) StudentStatusChanged(ctx context.Context, s domain.Student, e domain.StatusEntry, id value.ID, at time.Time) (event.Event, error) {
	scope, _ := tenancy.From(ctx)
	return event.New(StudentStatusChanged, scope.Unit, at, StudentStatusChangedV1{StudentID: s.ID, UnitID: scope.Unit, Event: string(e.Event), FromStatus: string(e.From), ToStatus: string(e.To), EffectiveOn: e.EffectiveOn, StatusEntryID: id})
}

type service struct {
	store *postgres.StudentStore
	staff *postgres.StaffStore
	clock value.Clock
}

func newService(store *postgres.StudentStore, staff *postgres.StaffStore, clock value.Clock) *service {
	return &service{store, staff, clock}
}

func (s *service) Student(ctx context.Context, id StudentID) (StudentInfo, error) {
	rows, err := s.StudentsByIDs(ctx, []StudentID{id})
	if err != nil {
		return StudentInfo{}, err
	}
	if len(rows) == 0 {
		return StudentInfo{}, ErrNotFound
	}
	return rows[0], nil
}

func (s *service) StudentsByIDs(ctx context.Context, ids []StudentID) ([]StudentInfo, error) {
	if len(ids) > 500 {
		return nil, errors.New("people: at most 500 students")
	}
	rows, err := s.store.Directory(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]StudentInfo, len(rows))
	for i, r := range rows {
		out[i] = StudentInfo{ID: r.ID, UnitID: r.UnitID, FoundationID: r.FoundationID, FullName: r.FullName, NIS: r.Nis.String, NISN: r.Nisn.String, Status: r.Status, StatusSince: db.ReadDate(r.StatusSince)}
	}
	return out, nil
}

func pending(story string) error { return fmt.Errorf("%s: %w", story, ErrNotImplemented) }

func (*service) Guardian(context.Context, GuardianID) (GuardianInfo, error) {
	return GuardianInfo{}, pending("ST-06.4")
}

func (*service) GuardianAuthority(context.Context, StudentID, GuardianID, value.Date) (value.ID, value.Date, *value.Date, error) {
	return value.ID{}, value.Date{}, nil, pending("ST-06.4")
}

func (*service) GuardiansOf(context.Context, StudentID) ([]GuardianInfo, error) {
	return nil, pending("ST-06.4")
}

func (*service) VerifyGuardianPIN(context.Context, GuardianID, string) error {
	return pending("ST-06.8")
}

func (*service) VerifyGuardianPINFor(context.Context, GuardianID, string, Purpose) error {
	return pending("ST-06.8")
}

// Staff returns the staff member with the positions active in the scoped unit on the date.
func (s *service) Staff(ctx context.Context, id StaffID, on value.Date) (StaffInfo, error) {
	st, err := s.staff.Get(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return StaffInfo{}, ErrNotFound
	}
	if err != nil {
		return StaffInfo{}, fmt.Errorf("staff %s: %w", id, err)
	}
	return StaffInfo{ID: st.ID, FullName: st.FullName, Email: st.Email, Positions: st.Positions(on)}, nil
}

// StaffAssignable is nil only when the staff member holds an active assignment in the scoped unit on the date, so a
// departed teacher cannot be given a homeroom.
func (s *service) StaffAssignable(ctx context.Context, id StaffID, on value.Date) error {
	info, err := s.Staff(ctx, id, on)
	if err != nil {
		return err
	}
	if len(info.Positions) == 0 {
		return ErrNotFound
	}
	return nil
}

func (*service) ActiveStudentsInFoundation(context.Context, value.ID) (int32, error) {
	return 0, pending("ST-06.10")
}

func (*service) ImportStaff(context.Context, pgx.Tx, []StaffRow) ([]RowOutcome, error) {
	return nil, pending("ST-07.3 staff import")
}

func (*service) ImportStudents(context.Context, pgx.Tx, []StudentRow) ([]RowOutcome, error) {
	return nil, pending("ST-07.3 student import")
}

func (*service) ImportGuardians(context.Context, pgx.Tx, []GuardianRow) ([]RowOutcome, error) {
	return nil, pending("ST-07.3 guardian import")
}

func (*service) CompletenessCounts(context.Context) (Completeness, error) {
	return Completeness{}, pending("ST-07.7 completeness")
}

// PurgeIdentifiers runs the nightly retention routine with the reconcile login.
func PurgeIdentifiers(ctx context.Context, url string) error {
	pool, err := db.OpenPool(ctx, url, Name, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	return postgres.PurgeIdentifiers(ctx, pool)
}
