// Package communication owns announcements and teacher-guardian messages with service hours, and the news shown on
// school websites.
package communication

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Name is the module's name: its database schema, URL segment and log field.
const Name = "communication"

// announcementsFlag switches announcements on for a unit (0034).
const announcementsFlag = "communication.announcements"

// messagesFlag switches messages between guardians and homeroom teachers on for a unit (0037).
const messagesFlag = "communication.family_messages"

// siteFlag switches the public site on for a unit (0072).
const siteFlag = "communication.school_site"

// The policies that make the service hours of a unit (0037 BR-003).
const (
	serviceDays        = "communication.service_days"
	serviceOpen        = "communication.service_open"
	serviceClose       = "communication.service_close"
	serviceClosedDates = "communication.service_closed_dates"
)

func serviceHours() fx.Option {
	return setting.ProvidePolicies(
		setting.KeyDef{Key: serviceDays, Module: Name, Type: "weekdays", MinItems: 1, MaxItems: 7, Default: []int32{1, 2, 3, 4, 5}},
		setting.KeyDef{Key: serviceOpen, Module: Name, Type: "time_of_day", Default: setting.TimeOfDay{Hour: 7}, Earliest: setting.TimeOfDay{Hour: 5}, Latest: setting.TimeOfDay{Hour: 12}},
		setting.KeyDef{Key: serviceClose, Module: Name, Type: "time_of_day", Default: setting.TimeOfDay{Hour: 16}, Earliest: setting.TimeOfDay{Hour: 12, Minute: 1}, Latest: setting.TimeOfDay{Hour: 21}},
		setting.KeyDef{Key: serviceClosedDates, Module: Name, Type: "dates", Default: []value.Date{}, MaxItems: 50},
	)
}

// Module is the communication module.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Daily, Requires: []string{"access", "people", "roster", "org", "privacy", "setting", "audit"}},
	fx.Provide(fx.Private, newService, newFamily, newTeacherMessages, newGuardianMessages, newSites, http.NewHandler),
	serviceHours(),
	app.ProvideRoutes(http.Handler.Routes),
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type storage struct {
	fx.In
	Pool  *pgxpool.Pool `optional:"true"`
	Audit audit.Service `optional:"true"`
}

// newService returns nil without a database, so the contract builds alone and its operations answer 501.
func newService(in storage, owners sources, clock value.Clock) *application.Service {
	if in.Pool == nil {
		return nil
	}
	return &application.Service{Store: postgres.Store{Pool: in.Pool, Audit: in.Audit}, Desk: desk{sources: owners, clock: clock}}
}

// sources are the modules that own the facts. Each is optional, so the contract builds without them.
type sources struct {
	fx.In
	Access access.Service `optional:"true"`
	People people.Service `optional:"true"`
	Terms  roster.Terms   `optional:"true"`
	Flags  *flag.Store    `optional:"true"`

	Families access.Families `optional:"true"`
	Classes  roster.Service  `optional:"true"`
	Settings setting.Service `optional:"true"`
	Org      org.Service     `optional:"true"`
}

// switchedOn returns off while the unit of ctx does not use what flag guards.
func (s sources) switchedOn(ctx context.Context, flag string, off error) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Flags == nil {
		return scope, off
	}
	on, err := s.Flags.Enabled(ctx, flag, scope.Unit, false)
	if err != nil {
		return scope, fmt.Errorf("read flag %s: %w", flag, err)
	}
	if !on {
		return scope, off
	}
	return scope, nil
}

type desk struct {
	sources
	clock value.Clock
}

func (s desk) Caller(ctx context.Context) (application.Caller, error) {
	if _, err := s.switchedOn(ctx, announcementsFlag, domain.ErrOff); err != nil {
		return application.Caller{}, err
	}
	return s.caller(ctx)
}

func (s desk) caller(ctx context.Context) (application.Caller, error) {
	by := application.Caller{At: s.clock.Now()}
	if s.Access == nil || s.People == nil || s.Terms == nil {
		return by, domain.ErrUnavailable
	}
	staff, err := s.Access.CurrentStaff(ctx)
	if errors.Is(err, access.ErrForbidden) {
		return by, nil
	}
	if err != nil {
		return by, fmt.Errorf("find caller: %w", err)
	}
	by.Staff = &staff
	return by, nil
}

func (s desk) Reach(ctx context.Context, permission string) (domain.Reach, error) {
	f, err := s.Access.Filter(ctx, permission, value.Today(s.clock))
	if errors.Is(err, access.ErrForbidden) {
		return domain.Reach{}, nil
	}
	if err != nil {
		return domain.Reach{}, fmt.Errorf("limit to classes: %w", err)
	}
	return domain.Reach{All: f.All, Classes: f.ClassGroups}, nil
}

func (s desk) ClassName(ctx context.Context, class value.ID) (string, error) {
	c, err := s.Terms.Class(ctx, class, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return "", &domain.FieldError{Field: "body.classGroupId", Message: "Pilih kelas dari daftar"}
	}
	if err != nil {
		return "", fmt.Errorf("read class: %w", err)
	}
	return c.Name, nil
}

func (s desk) StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error) {
	if len(staff) == 0 {
		return map[value.ID]string{}, nil
	}
	names, err := s.People.StaffNames(ctx, staff)
	if err != nil {
		return nil, fmt.Errorf("name staff: %w", err)
	}
	return names, nil
}

// newFamily returns nil without a database, like newService.
func newFamily(in storage, owners sources, clock value.Clock) *application.Family {
	if in.Pool == nil {
		return nil
	}
	return &application.Family{Store: postgres.Store{Pool: in.Pool}, School: familySchool{owners}, Clock: clock}
}

// familySchool implements application.FamilySchool.
type familySchool struct{ sources }

func (f familySchool) Open(ctx context.Context) error {
	scope, err := f.switchedOn(ctx, announcementsFlag, domain.ErrOff)
	if err == nil && !scope.Family() {
		return domain.ErrOff
	}
	return err
}

// newTeacherMessages returns nil without a database, like newService.
func newTeacherMessages(in storage, owners sources, clock value.Clock) *application.TeacherMessages {
	if in.Pool == nil {
		return nil
	}
	return &application.TeacherMessages{School: staffroom{desk{sources: owners, clock: clock}}, Store: postgres.Messages{Pool: in.Pool, Audit: in.Audit}}
}

// staffroom implements application.Staffroom.
type staffroom struct{ desk }

func (s staffroom) Teacher(ctx context.Context) (application.Caller, []value.ID, error) {
	if _, err := s.switchedOn(ctx, messagesFlag, domain.ErrMessagesOff); err != nil {
		return application.Caller{}, nil, err
	}
	if s.Families == nil || s.Classes == nil {
		return application.Caller{}, nil, domain.ErrUnavailable
	}
	by, err := s.caller(ctx)
	if err != nil || by.Staff == nil {
		return by, nil, err
	}
	// Access remembers who leads a class for a while; a conversation ends at once (0037 FR-005), so roster answers.
	led, err := s.Classes.ClassGroupsLedBy(ctx, *by.Staff, value.Today(s.clock))
	if err != nil {
		return by, nil, fmt.Errorf("find classes: %w", err)
	}
	return by, led, nil
}

func (s staffroom) ClassOf(ctx context.Context, child value.ID) (value.ID, error) {
	class, err := s.Classes.ClassGroupOf(ctx, child, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) {
		return value.ID{}, nil
	}
	if err != nil {
		return value.ID{}, fmt.Errorf("find class: %w", err)
	}
	return class, nil
}

func (s staffroom) Guardians(ctx context.Context, child value.ID) ([]application.Person, error) {
	linked, err := s.People.GuardiansOf(ctx, child)
	if errors.Is(err, people.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list guardians: %w", err)
	}
	pairs := make([]access.ChildGuardian, len(linked))
	for i, g := range linked {
		pairs[i] = access.ChildGuardian{Child: child, Guardian: g.ID}
	}
	reachable, err := s.Families.Reachable(ctx, pairs)
	if err != nil {
		return nil, fmt.Errorf("find guardians in the portal: %w", err)
	}
	out := make([]application.Person, 0, len(reachable))
	for i, g := range linked {
		if slices.Contains(reachable, pairs[i]) {
			out = append(out, application.Person{ID: g.ID, Name: g.FullName})
		}
	}
	return out, nil
}

func (s staffroom) Name(ctx context.Context, threads []application.Thread) ([]application.NamedThread, error) {
	pairs, children := make([]access.ChildGuardian, len(threads)), make([]value.ID, len(threads))
	for i, t := range threads {
		pairs[i], children[i] = access.ChildGuardian{Child: t.Student, Guardian: t.Guardian}, t.Student
	}
	reachable, err := s.Families.Reachable(ctx, pairs)
	if err != nil {
		return nil, fmt.Errorf("find guardians in the portal: %w", err)
	}
	students, err := s.People.StudentsByIDs(ctx, children)
	if err != nil {
		return nil, fmt.Errorf("name children: %w", err)
	}
	names := make(map[value.ID]string, len(students))
	for _, p := range students {
		names[p.ID] = p.FullName
	}
	classes := map[value.ID]classList{}
	out := make([]application.NamedThread, 0, len(threads))
	for i, t := range threads {
		class, known := classes[t.Class]
		if !known {
			if class, err = s.classList(ctx, t.Class); err != nil {
				return nil, err
			}
			classes[t.Class] = class
		}
		if !slices.Contains(reachable, pairs[i]) || !slices.Contains(class.children, t.Student) {
			continue
		}
		named := application.NamedThread{Thread: t, StudentName: names[t.Student], ClassName: class.name}
		guardian, err := s.People.Guardian(ctx, t.Guardian)
		if err != nil {
			return nil, fmt.Errorf("name guardian: %w", err)
		}
		named.GuardianName = guardian.FullName
		out = append(out, named)
	}
	return out, nil
}

// classList is a class with the children in it today.
type classList struct {
	name     string
	children []value.ID
}

func (s staffroom) classList(ctx context.Context, class value.ID) (out classList, err error) {
	if out.name, err = s.ClassName(ctx, class); err != nil {
		return out, err
	}
	if out.children, err = s.Classes.StudentsIn(ctx, class, value.Today(s.clock)); err != nil {
		return out, fmt.Errorf("list class: %w", err)
	}
	return out, nil
}

// newGuardianMessages returns nil without a database, like newService.
func newGuardianMessages(in storage, owners sources, clock value.Clock) *application.GuardianMessages {
	if in.Pool == nil {
		return nil
	}
	return &application.GuardianMessages{School: childSchool{owners, clock}, Store: postgres.Messages{Pool: in.Pool, Audit: in.Audit}, Clock: clock}
}

// childSchool implements application.ChildSchool. What it reads concerns the school, not a child, so it reads as the unit.
type childSchool struct {
	sources
	clock value.Clock
}

func (s childSchool) Teacher(ctx context.Context) (application.Person, domain.Conversation, error) {
	var teacher application.Person
	scope, err := s.switchedOn(ctx, messagesFlag, domain.ErrMessagesOff)
	if err != nil {
		return teacher, domain.Conversation{}, err
	}
	if s.Terms == nil || s.People == nil {
		return teacher, domain.Conversation{}, domain.ErrUnavailable
	}
	if scope.ChildClass == (value.ID{}) {
		return teacher, domain.Conversation{}, domain.ErrNoTeacher
	}
	inUnit := tenancy.UnitOnly(ctx)
	class, err := s.Terms.Class(inUnit, scope.ChildClass, value.Today(s.clock))
	if errors.Is(err, roster.ErrNotFound) || err == nil && class.Homeroom == nil {
		return teacher, domain.Conversation{}, domain.ErrNoTeacher
	}
	if err != nil {
		return teacher, domain.Conversation{}, fmt.Errorf("find homeroom teacher: %w", err)
	}
	names, err := s.People.StaffNames(inUnit, []value.ID{*class.Homeroom})
	if err != nil {
		return teacher, domain.Conversation{}, fmt.Errorf("name homeroom teacher: %w", err)
	}
	teacher = application.Person{ID: *class.Homeroom, Name: names[*class.Homeroom]}
	return teacher, domain.Conversation{Student: scope.Child, Guardian: scope.Guardian, Teacher: teacher.ID, Class: scope.ChildClass}, nil
}

func (s childSchool) Hours(ctx context.Context) (domain.Hours, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || s.Settings == nil || s.Org == nil {
		return domain.Hours{}, domain.ErrUnavailable
	}
	inUnit, today := tenancy.UnitOnly(ctx), value.Today(s.clock)
	var out domain.Hours
	var opens, closes setting.TimeOfDay
	for key, into := range map[string]any{serviceDays: &out.Days, serviceOpen: &opens, serviceClose: &closes, serviceClosedDates: &out.Closed} {
		if err := s.Settings.Policy(inUnit, key, today, into); err != nil {
			return out, fmt.Errorf("read service hours: %w", err)
		}
	}
	out.Open, out.Close = opens.Hour*60+opens.Minute, closes.Hour*60+closes.Minute
	unit, err := s.Org.Unit(inUnit, scope.Unit)
	if err != nil {
		return out, fmt.Errorf("read unit: %w", err)
	}
	if out.Zone, err = time.LoadLocation(unit.TimeZone); err != nil {
		return out, fmt.Errorf("read time zone: %w", err)
	}
	return out, nil
}

// Files is private storage for the photos of school sites.
type Files = postgres.Files

type siteStorage struct {
	fx.In
	Files   Files                   `optional:"true"`
	Consent privacy.ChildProcessing `optional:"true"`
	Org     org.Service             `optional:"true"`
}

// newSites returns nil without a database, like newService.
func newSites(in storage, more siteStorage, desk roster.Desk) *application.Sites {
	if in.Pool == nil {
		return nil
	}
	return &application.Sites{Store: postgres.Sites{Pool: in.Pool, Audit: in.Audit, Files: more.Files, Consent: more.Consent}, School: siteSchool{desk, more.Org}}
}

// siteSchool implements application.SiteSchool.
type siteSchool struct {
	roster.Desk
	profiles org.Service
}

func (s siteSchool) Open(ctx context.Context) (value.ID, time.Time, error) {
	scope, _ := tenancy.From(ctx)
	err := s.Desk.Open(ctx, siteFlag)
	if errors.Is(err, roster.ErrOff) {
		err = domain.ErrSiteOff
	} else if errors.Is(err, roster.ErrUnavailable) || err == nil && s.profiles == nil {
		err = domain.ErrUnavailable
	}
	return scope.Unit, s.Clock.Now(), err
}

func (s siteSchool) Card(ctx context.Context) (application.Card, error) {
	scope, _ := tenancy.From(ctx)
	l, err := s.profiles.Letterhead(ctx, scope.Unit)
	if err != nil {
		return application.Card{}, fmt.Errorf("read school profile: %w", err)
	}
	return application.Card{
		Name: l.Unit.Name, Foundation: l.FoundationName, Level: l.Unit.Level, Number: l.SchoolNumber(), Phone: l.Phone, Email: l.Email, Address: l.AddressLines,
		FoundationID: l.Unit.FoundationID, Office: l.Unit.Level == org.OfficeLevel,
	}, nil
}

func (s siteSchool) Pupils(ctx context.Context) (map[value.ID]string, error) {
	today := value.Today(s.Clock)
	spans, err := s.Spans.ReportSpans(ctx, today, today)
	if err != nil {
		return nil, fmt.Errorf("read who is in class: %w", err)
	}
	ids := make([]value.ID, len(spans))
	for i, x := range spans {
		ids[i] = x.Student
	}
	return s.Named(ctx, ids)
}

func (s siteSchool) Named(ctx context.Context, ids []value.ID) (map[value.ID]string, error) {
	pupils, err := s.PupilsByID(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("name pupils: %w", err)
	}
	out := make(map[value.ID]string, len(pupils))
	for id, p := range pupils {
		out[id] = p.Name
	}
	return out, nil
}

// As has Write, because only then the database knows the unit that consent and the names on a site are kept under.
func (siteSchool) As(ctx context.Context, unit, foundation value.ID) context.Context {
	return tenancy.With(ctx, tenancy.Scope{Unit: unit, Foundation: foundation, Write: true, Subject: "system:site-visitor"})
}
