// Package admission owns admissions (SPMB): the front office intake with its waves, applications, the decision about a
// wave and the hand-over of accepted applicants to people. Families apply online (0039), and the schools of a foundation take
// in each other's pupils (0057).
package admission

import (
	"context"
	"embed"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "admission"

const (
	officeFlag = "admission.office"
	onlineFlag = "admission.online"
	// centralFlag lets a school take part in the admissions of its foundation (0057).
	centralFlag = "admission.central"
)

// Module is the admission module. Everything it serves stays behind the flags admission.office, admission.online and admission.central.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "org", "people", "roster", "audit", "entitlement"}},
	fx.Provide(fx.Private, newService, newFamilies, newCentral, http.NewHandler),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ParamTags(`optional:"true"`), fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool   *pgxpool.Pool     `optional:"true"`
	Audit  audit.Service     `optional:"true"`
	Pupils people.Admissions `optional:"true"`
	Files  Files             `optional:"true"`
}

// Files is private storage for the photos families send.
type Files = postgres.Files

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	out := &application.Service{Clock: clock, Store: in.store(), School: unitFacts{sources: owners, clock: clock, audit: in.Audit}}
	if in.Files != nil {
		out.Photos = postgres.Photos{Files: in.Files}
	}
	return out
}

func (in storage) store() postgres.Store {
	return postgres.Store{Pool: in.Pool, Audit: in.Audit, People: in.Pupils}
}

// newFamilies returns nil without a database, like newService.
func newFamilies(in storage, office *application.Service) *application.Families {
	if office == nil {
		return nil
	}
	return &application.Families{Store: postgres.Families{Store: in.store(), Files: in.Files}, Office: office}
}

// newCentral returns nil without a database, like newService.
func newCentral(in storage, owners neighbours, office *application.Service, families *application.Families) *application.Central {
	if office == nil {
		return nil
	}
	return &application.Central{Office: office, Families: families, Store: in.store(), Foundation: foundation{units: owners.Org, peers: owners.Peers}, Pupils: pupils{records: owners.Leavers, people: owners.People}}
}

// neighbours are the modules that know the other schools and the pupils.
type neighbours struct {
	fx.In
	Org     org.Service           `optional:"true"`
	Peers   org.TransferDirectory `optional:"true"`
	People  people.Service        `optional:"true"`
	Leavers people.Leavers        `optional:"true"`
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service     `optional:"true"`
	People people.Service     `optional:"true"`
	Years  roster.IntakeYears `optional:"true"`
	Flags  *flag.Store        `optional:"true"`
	Org    org.Service        `optional:"true"`
}

type unitFacts struct {
	sources
	clock value.Clock
	audit audit.Service
}

// Caller returns the signed-in staff member once the unit uses admission.
func (s unitFacts) Caller(ctx context.Context) (domain.Person, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return domain.Person{}, domain.ErrOff
	}
	on, err := s.Flags.Enabled(ctx, officeFlag, scope.Unit, false)
	if err != nil {
		return domain.Person{}, fmt.Errorf("read admission flag: %w", err)
	}
	if !on {
		return domain.Person{}, domain.ErrOff
	}
	return s.Staff(ctx)
}

// Staff returns the signed-in staff member, whether or not the unit runs an intake of its own.
func (s unitFacts) Staff(ctx context.Context) (domain.Person, error) {
	var by domain.Person
	scope, ok := tenancy.From(ctx)
	if !ok {
		return by, domain.ErrNoStaff
	}
	var err error
	if s.Access == nil || s.People == nil || s.Years == nil {
		return by, domain.ErrUnavailable
	}
	if by.Account, err = value.ParseID(scope.Subject); err != nil {
		return by, domain.ErrNoStaff
	}
	by.At = s.clock.Now()
	by.Staff, err = s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) || err == nil && by.Staff == (value.ID{}) {
		return by, domain.ErrNoStaff
	}
	return by, err
}

// Online returns ErrOff unless the unit runs its intake here and takes families online.
func (s unitFacts) Online(ctx context.Context, unit value.ID) error {
	if s.Flags == nil {
		return domain.ErrOff
	}
	for _, key := range []string{officeFlag, onlineFlag} {
		on, err := s.Flags.Enabled(ctx, key, unit, false)
		if err != nil {
			return fmt.Errorf("read admission flag: %w", err)
		}
		if !on {
			return domain.ErrOff
		}
	}
	return nil
}

// Central returns ErrCentralOff unless the unit takes part in the admissions of its foundation.
func (s unitFacts) Central(ctx context.Context, unit value.ID) error {
	if s.Flags == nil {
		return domain.ErrCentralOff
	}
	on, err := s.Flags.Enabled(ctx, centralFlag, unit, false)
	if err != nil {
		return fmt.Errorf("read central admission flag: %w", err)
	}
	if !on {
		return domain.ErrCentralOff
	}
	return nil
}

// Biodata is the catalogue of people.
func (unitFacts) Biodata() []form.Part { return people.BiodataParts() }

// Sensitive asks for the permission that people wants for the same answers of a pupil.
func (s unitFacts) Sensitive(ctx context.Context, write bool) error {
	if s.Access == nil {
		return domain.ErrUnavailable
	}
	permission := "people.sensitive_biodata.read"
	if write {
		permission = "people.sensitive_biodata.update"
	}
	err := s.Access.Can(ctx, permission, access.Target{})
	if errors.Is(err, access.ErrForbidden) {
		return domain.ErrSensitive
	}
	return err
}

func (s unitFacts) Level(ctx context.Context) (string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil {
		return "", domain.ErrUnavailable
	}
	unit, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return "", fmt.Errorf("read level: %w", err)
	}
	return unit.Level, nil
}

func (s unitFacts) UnitName(ctx context.Context) (string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Org == nil {
		return "", domain.ErrUnavailable
	}
	unit, err := s.Org.Unit(ctx, scope.Unit)
	if err != nil {
		return "", fmt.Errorf("name unit: %w", err)
	}
	return unit.Name, nil
}

func (s unitFacts) Year(ctx context.Context, year, grade value.ID) (domain.Year, error) {
	y, err := s.Years.IntakeYear(ctx, year, grade, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return domain.Year{}, &domain.FieldError{Field: "body.gradeLevelId", Message: "Pilih tahun ajaran dan tingkat kelas dari daftar"}
	}
	if err != nil {
		return domain.Year{}, fmt.Errorf("read intake year: %w", err)
	}
	level, err := s.Level(ctx)
	if err != nil {
		return domain.Year{}, err
	}
	return domain.Year{ID: year, Name: y.Name, Ended: y.Ended, Grade: grade, GradeName: y.GradeName, FirstGrade: y.FirstGrade, Untested: domain.Untested(level, y.FirstGrade)}, nil
}

// ReadsAll asks for the permission of the admission office. A teacher has only the sessions they hold.
func (s unitFacts) ReadsAll(ctx context.Context) (bool, error) {
	if s.Access == nil {
		return false, domain.ErrUnavailable
	}
	err := s.Access.Can(ctx, "admission.application.read", access.Target{})
	if errors.Is(err, access.ErrForbidden) {
		return false, nil
	}
	return err == nil, err
}

func (s unitFacts) Examines(ctx context.Context, staff value.ID) error {
	err := s.People.StaffAssignable(ctx, staff, value.Today(s.clock))
	if errors.Is(err, people.ErrNotFound) {
		return &domain.FieldError{Field: "body.examinerId", Message: "Pilih penguji dari daftar pegawai aktif"}
	}
	if err != nil {
		return fmt.Errorf("check examiner: %w", err)
	}
	return nil
}

func (s unitFacts) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

func (s unitFacts) Seen(ctx context.Context, operation, kind string, records []value.ID) error {
	if len(records) == 0 {
		return nil
	}
	if s.audit == nil {
		return domain.ErrUnavailable
	}
	if err := s.audit.RecordRead(ctx, audit.Read{Operation: operation, Purpose: "view", TargetType: kind, TargetIDs: records, TargetCount: int32(min(len(records), 1<<30))}); err != nil {
		return fmt.Errorf("record admission read: %w", err)
	}
	return nil
}

// foundation names the schools around one of them.
type foundation struct {
	units org.Service
	peers org.TransferDirectory
}

func (f foundation) Beside(ctx context.Context) ([]application.Peer, error) {
	if f.peers == nil {
		return nil, domain.ErrUnavailable
	}
	rows, err := f.peers.TransferUnits(ctx)
	if err != nil {
		return nil, fmt.Errorf("list schools of the foundation: %w", err)
	}
	out := make([]application.Peer, len(rows))
	for n, r := range rows {
		out[n] = application.Peer{ID: r.ID, Name: r.Name}
	}
	return out, nil
}

func (f foundation) IsOffice(ctx context.Context) (bool, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || f.units == nil {
		return false, domain.ErrUnavailable
	}
	unit, err := f.units.Unit(ctx, scope.Unit)
	if err != nil {
		return false, fmt.Errorf("read unit: %w", err)
	}
	return unit.Level == org.OfficeLevel, nil
}

func (f foundation) Names(ctx context.Context) (map[value.ID]string, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || f.units == nil {
		return nil, domain.ErrUnavailable
	}
	rows, err := f.units.Units(ctx, scope.Units)
	if err != nil {
		return nil, fmt.Errorf("name schools: %w", err)
	}
	out := make(map[value.ID]string, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Name
	}
	return out, nil
}

// pupils reads the pupils of one school.
type pupils struct {
	records people.Leavers
	people  people.Service
}

func (p pupils) Leavers(ctx context.Context, students []value.ID, guardian value.ID) (map[value.ID]application.Leaver, error) {
	if p.records == nil {
		return nil, domain.ErrUnavailable
	}
	rows, err := p.records.Leavers(ctx, students, guardian)
	if err != nil {
		return nil, fmt.Errorf("read pupils: %w", err)
	}
	out := make(map[value.ID]application.Leaver, len(rows))
	for id, r := range rows {
		out[id] = application.Leaver{
			Active:   r.Active,
			Child:    domain.Child{Name: r.Name, Gender: r.Gender, BirthDate: r.BornOn, BirthPlace: r.BirthPlace, NISN: r.NISN},
			Guardian: domain.Guardian{Name: r.Guardian, Relationship: r.Relationship, Phone: r.Phone},
		}
	}
	return out, nil
}

// maxNamed is what people names in one call.
const maxNamed = 500

func (p pupils) Names(ctx context.Context, students []value.ID) (map[value.ID]string, error) {
	if p.people == nil {
		return nil, domain.ErrUnavailable
	}
	out := make(map[value.ID]string, len(students))
	for len(students) > 0 {
		n := min(len(students), maxNamed)
		rows, err := p.people.StudentsByIDs(ctx, students[:n])
		if err != nil {
			return nil, fmt.Errorf("name pupils: %w", err)
		}
		for _, r := range rows {
			out[r.ID] = r.FullName
		}
		students = students[n:]
	}
	return out, nil
}

// EraseApplications runs 0024/FR-013 and 0039/FR-011 with the reconcile login: it erases the details of children a closed wave did not turn
// into students. No schedule calls it before Fariz has decided the retention period.
func EraseApplications(ctx context.Context, url string, files Files) error {
	pool, err := db.OpenPool(ctx, url, Name, 1)
	if err != nil {
		return err
	}
	defer pool.Close()
	return postgres.EraseApplications(ctx, pool, files)
}
