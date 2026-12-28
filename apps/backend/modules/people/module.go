// Package people owns the people a school works with: students with their status history, guardians linked across
// units, and staff with their positions. Roadmap: EP-06.
package people

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/http"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "people"

const (
	nisAutoNumber = "people.nis_auto_number"
	nisSeries     = "people.nis"
	cardsFlag     = "people.cards"   // identity cards (0026)
	biodataFlag   = "people.biodata" // the long biodata of students (0059)
)

//go:embed migrations/*.sql
var migrations embed.FS

// Module serves students. Guardian, transfer and staff operations follow in their stories.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Foundation, Requires: []string{"access", "org", "audit", "setting", "entitlement"}},
	fx.Provide(fx.Annotate(http.ExportSources, fx.ResultTags(`group:"export.sources,flatten"`))),
	fx.Provide(func(s *postgres.StaffStore) org.OfficialVerifier { return s }),
	// A unit may let the system number its students (spec 0007, FR-026). Off until the unit turns it on.
	setting.ProvidePolicies(setting.KeyDef{Key: nisAutoNumber, Module: Name, Type: "boolean", Default: false}),
	setting.ProvideSeries(setting.SeriesDef{
		Code: nisSeries, Title: "NIS", DefaultFormat: "{YYYY}-{SEQ:4}", DefaultReset: "yearly",
	}),
	fx.Provide(fx.Private, postgres.NewVault, newStore, newStaffStore, newStudents, newCards, newHTTP),
	fx.Provide(func(s *postgres.StudentStore) EvidenceRegistry { return s }),
	fx.Provide(fx.Annotate(newService, fx.As(new(Service)), fx.As(new(Rollover)), fx.As(new(Admissions)), fx.As(new(Cards)), fx.As(new(GateCards)), fx.As(new(Enrolment)), fx.As(new(Births)), fx.As(new(Identities)), fx.As(new(Workforce)), fx.As(new(Genders)), fx.As(new(Headcount)), fx.As(new(Leavers)))),
	fx.Invoke(subscribe),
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
	fx.Provide(fx.Annotate(postgres.Datasets, fx.ResultTags(`group:"export.datasets,flatten"`))),
	app.ProvideMigrations(Name, migrations),
)

type subscriptions struct {
	fx.In
	Bus   event.Bus `optional:"true"`
	Staff *postgres.StaffStore
}

func subscribe(in subscriptions) error {
	if in.Bus != nil {
		if err := in.Bus.Subscribe("notify.email_bounced", "people.mark_email_bounced", in.Staff.EmailBounced); err != nil {
			return fmt.Errorf("subscribe people email bounced: %w", err)
		}
	}
	return nil
}

type inputs struct {
	Units org.Service           `optional:"true"`
	Peers org.TransferDirectory `optional:"true"`
	fx.In
	Pool     *pgxpool.Pool
	Clock    value.Clock
	Vault    *postgres.Vault
	Access   access.Service      `optional:"true"`
	Audit    audit.Service       `optional:"true"`
	Settings setting.Service     `optional:"true"`
	Quota    entitlement.Service `optional:"true"`
	Flags    *flag.Store         `optional:"true"`
}

func newStore(in inputs) *postgres.StudentStore {
	s := postgres.NewStudentStore(in.Pool, in, in, in)
	s.Vault = in.Vault
	s.Destination = func(ctx context.Context, id value.ID) (string, string, error) {
		if in.Units == nil || in.Peers == nil {
			return "", "", application.ErrUnavailable
		}
		units, err := in.Peers.TransferUnits(ctx)
		if err != nil {
			return "", "", err
		}
		i := slices.IndexFunc(units, func(u org.TransferUnit) bool { return u.ID == id })
		if i < 0 {
			return "", "", application.ErrDestination
		}
		scope, _ := tenancy.From(ctx)
		u, err := in.Units.Unit(ctx, scope.Unit)
		return u.Name, units[i].Name, err
	}
	s.Quota = in.Quota
	return s
}

func newStaffStore(s *postgres.StudentStore) *postgres.StaffStore { return postgres.NewStaffStore(s) }

func newStudents(in inputs, s *postgres.StudentStore) *application.Students {
	return application.NewStudents(s, in.Vault, nil, in, in.Clock)
}

// enabled reads a flag of the scoped unit. Without flags everything stays off.
func (in inputs) enabled(key string) func(context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) {
		scope, ok := tenancy.From(ctx)
		if !ok || in.Flags == nil {
			return false, nil
		}
		on, err := in.Flags.Enabled(ctx, key, scope.Unit, false)
		if err != nil {
			return false, fmt.Errorf("read flag %s: %w", key, err)
		}
		return on, nil
	}
}

func (in inputs) customForm(ctx context.Context, entity string, archived bool) ([]form.Field, error) {
	if in.Settings == nil {
		return nil, application.ErrUnavailable
	}
	return in.Settings.CustomForm(ctx, entity, archived)
}

func newCards(in inputs, s *postgres.StudentStore) *application.Cards {
	return &application.Cards{Store: s, Clock: in.Clock, On: in.enabled(cardsFlag)}
}

func newHTTP(in inputs, s *postgres.StudentStore, staff *postgres.StaffStore, students *application.Students, cards *application.Cards) *http.Students {
	return &http.Students{
		Transfers: s, Guardians: s, Use: students, Directory: s, Access: in.Access, Audit: in.Audit, Core: in.Quota,
		Staff: application.NewStaff(staff, in.Vault, in, in.Clock), Clock: in.Clock, Peers: in.Peers, Cards: cards,
		Biodata: &application.Biodata{Store: s, Clock: in.Clock, On: in.enabled(biodataFlag)},
		Custom:  &application.Custom{Store: s, Clock: in.Clock, Form: in.customForm},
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
	if err := in.Settings.Policy(ctx, nisAutoNumber, today, &on); err != nil || !on {
		return "", false, err
	}
	n, err := in.Settings.NextNumber(ctx, tx, nisSeries, today)
	return n, true, err
}

func (in inputs) Record(ctx context.Context, tx pgx.Tx, a application.AuditEntry) error {
	if in.Audit == nil {
		return application.ErrAudit
	}
	e := audit.Entry{Action: a.Permission, TargetType: "people.student", TargetID: a.TargetID}
	if strings.HasPrefix(a.Permission, "people.guardian") {
		e.TargetType = "people.guardian"
	}
	if strings.HasPrefix(a.Permission, "people.card") || a.Permission == "attendance.device.manage" {
		e.TargetType = "people.card"
	}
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
	attempts pinLimits
	store    *postgres.StudentStore
	staff    *postgres.StaffStore
	clock    value.Clock
	students *application.Students
	cards    *application.Cards
}

// StudentCard finds whose card a code is. A staff card, an unknown code and a unit without cards all answer ErrNotFound.
func (s *service) StudentCard(ctx context.Context, code string) (CardOwner, error) {
	c, err := s.cards.Scan(ctx, code)
	if errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrCardsOff) || err == nil && c.Kind != domain.CardStudent {
		return CardOwner{}, ErrNotFound
	}
	if err != nil {
		return CardOwner{}, err
	}
	return CardOwner{Card: c.ID, Student: c.Holder, Version: c.Version, Blocked: c.Reason() != ""}, nil
}

func newService(store *postgres.StudentStore, staff *postgres.StaffStore, clock value.Clock, students *application.Students, cards *application.Cards) *service {
	return &service{cards: cards, store: store, staff: staff, clock: clock, students: students}
}

func (s *service) StudentsForRollover(ctx context.Context, tx pgx.Tx, ids []StudentID) ([]RolloverStudent, error) {
	return s.store.StudentsForRollover(ctx, tx, ids)
}

func (s *service) GraduateStudents(ctx context.Context, tx pgx.Tx, in []Graduation) (entries []value.ID, err error) {
	err = s.store.WriteIn(ctx, tx, func(w application.StudentWriter) error {
		entries, err = s.students.GraduateIn(ctx, w, in)
		return err
	})
	return entries, err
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

// BornOn implements Births.
func (s *service) BornOn(ctx context.Context, id StudentID) (value.Date, error) {
	rows, err := s.store.Directory(ctx, []StudentID{id})
	if err != nil {
		return value.Date{}, err
	}
	if len(rows) == 0 {
		return value.Date{}, ErrNotFound
	}
	return db.ReadDate(rows[0].BirthDate), nil
}

// Identities implements the contract of the same name.
func (s *service) Identities(ctx context.Context, ids []StudentID) ([]Identity, error) {
	if len(ids) > 500 {
		return nil, errors.New("people: at most 500 students")
	}
	rows, err := s.store.Directory(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Identity, len(rows))
	for i, r := range rows {
		out[i] = Identity{ID: r.ID, Name: r.FullName, NIS: r.Nis.String, NISN: r.Nisn.String, BirthPlace: r.BirthPlace.String, BornOn: db.ReadDate(r.BirthDate)}
	}
	return out, nil
}

// Genders implements the contract of the same name.
func (s *service) Genders(ctx context.Context, ids []StudentID) (map[StudentID]string, error) {
	if len(ids) > 500 {
		return nil, errors.New("people: at most 500 students")
	}
	rows, err := s.store.Directory(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[StudentID]string, len(rows))
	for _, r := range rows {
		out[r.ID] = r.Gender
	}
	return out, nil
}

// Leavers implements the contract of the same name.
func (s *service) Leavers(ctx context.Context, ids []StudentID, guardian GuardianID) (map[StudentID]Leaver, error) {
	if len(ids) > 500 {
		return nil, errors.New("people: at most 500 students")
	}
	return s.store.Leavers(ctx, ids, guardian)
}

func (s *service) Guardian(ctx context.Context, id GuardianID) (GuardianInfo, error) {
	g, err := s.store.FindGuardian(ctx, id, s.clock.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return GuardianInfo{}, ErrNotFound
	}
	if err != nil {
		return GuardianInfo{}, err
	}
	return GuardianInfo{ID: g.ID, PersonID: g.ID, FullName: g.Name, PINStatus: g.PINStatus}, nil
}

func (s *service) GuardianAuthoritiesIn(ctx context.Context, tx pgx.Tx, pairs []ChildGuardian, on value.Date) (map[ChildGuardian]value.ID, error) {
	return s.store.GuardianAuthoritiesIn(ctx, tx, pairs, on)
}
func (s *service) GuardianAuthorities(ctx context.Context, pairs []ChildGuardian, on value.Date) (map[ChildGuardian]value.ID, error) {
	return s.store.GuardianAuthorities(ctx, pairs, on)
}

func (s *service) ChildrenOf(ctx context.Context, guardian GuardianID, on value.Date) ([]GuardedChild, error) {
	return s.store.ChildrenOf(ctx, guardian, on)
}

func (s *service) GuardianAuthority(ctx context.Context, child StudentID, id GuardianID, on value.Date) (value.ID, value.Date, *value.Date, error) {
	ref, start, end, err := s.store.GuardianAuthority(ctx, child, id, on)
	if errors.Is(err, domain.ErrNotFound) {
		err = ErrNotFound
	}
	return ref, start, end, err
}

func (s *service) GuardiansOf(ctx context.Context, child StudentID) ([]GuardianInfo, error) {
	links, err := s.store.StudentLinks(ctx, child, false, s.clock.Now())
	if errors.Is(err, domain.ErrNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	out := make([]GuardianInfo, 0, len(links))
	for _, link := range links {
		g, err := s.Guardian(ctx, link.Guardian)
		if err != nil {
			return nil, err
		}
		g.Relationship = link.Relationship
		g.IsPrimary = link.Primary
		out = append(out, g)
	}
	return out, nil
}

func (s *service) VerifyGuardianPIN(ctx context.Context, id GuardianID, pin string) error {
	return s.VerifyGuardianPINFor(ctx, id, pin, "unspecified")
}

func (s *service) VerifyGuardianPINFor(ctx context.Context, id GuardianID, pin string, purpose Purpose) error {
	now := s.clock.Now()
	if !s.attempts.allow(id, now) {
		return ErrPINRateLimited
	}
	result, err := s.store.VerifyPIN(ctx, id, pin, string(purpose), now)
	switch {
	case errors.Is(err, application.ErrNoPIN):
		return ErrPINNotSet
	case errors.Is(err, domain.ErrNotFound):
		return ErrNotFound
	case err != nil:
		return err
	case result.Locked != nil:
		return &ErrPINLocked{Until: *result.Locked}
	case !result.Correct:
		return &ErrPINIncorrect{AttemptsLeft: result.Left}
	default:
		return nil
	}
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
	return StaffInfo{ID: st.ID, FullName: st.FullName, Email: st.Email, NIP: st.NIP, NUPTK: st.NUPTK, Positions: st.Positions(on)}, nil
}

func (s *service) StaffNames(ctx context.Context, ids []StaffID) (map[StaffID]string, error) {
	return s.staff.Names(ctx, ids)
}

// staffPage is how many staff StaffOn reads at once.
const staffPage = 200

// StaffOn implements Workforce.
func (s *service) StaffOn(ctx context.Context, on value.Date) ([]StaffInfo, error) {
	out, after := []StaffInfo{}, ""
	for {
		page, next, err := s.staff.List(ctx, application.StaffQuery{On: on, After: after, Limit: staffPage})
		if err != nil {
			return nil, fmt.Errorf("list who works here: %w", err)
		}
		for _, st := range page {
			if positions := st.Positions(on); len(positions) > 0 {
				out = append(out, StaffInfo{ID: st.ID, FullName: st.FullName, Positions: positions})
			}
		}
		if next == "" {
			return out, nil
		}
		after = next
	}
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

func (s *service) ActiveStudentsInFoundation(ctx context.Context, foundation value.ID) (int32, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || foundation == (value.ID{}) || scope.Foundation != foundation {
		return 0, tenancy.ErrForbidden
	}
	return s.store.ActiveTotal(ctx, foundation)
}

func (s *service) Headcount(ctx context.Context, on value.Date) (Heads, error) {
	return s.store.Headcount(ctx, on)
}

func (s *service) StudentDays(ctx context.Context, ranges []DayRange) ([]int64, error) {
	return s.store.StudentDays(ctx, ranges)
}

func (s *service) ImportStaff(ctx context.Context, tx pgx.Tx, rows []StaffRow) ([]RowOutcome, error) {
	return s.store.ImportStaff(ctx, tx, rows, s.clock.Now())
}

func (s *service) ImportStudents(ctx context.Context, tx pgx.Tx, rows []StudentRow) ([]RowOutcome, error) {
	return s.store.ImportStudents(ctx, tx, rows, s.clock.Now())
}

func (s *service) ImportGuardians(ctx context.Context, tx pgx.Tx, rows []GuardianRow) ([]RowOutcome, error) {
	return s.store.ImportGuardians(ctx, tx, rows, s.clock.Now())
}

func (s *service) Admit(ctx context.Context, tx pgx.Tx, a Applicant) (StudentID, *AdmissionRefusal, error) {
	return s.store.Admit(ctx, tx, s.students, a, s.clock.Now())
}

func (s *service) SealText(ctx context.Context, purpose string, record value.ID, plain string) ([]byte, int16, error) {
	return s.store.Vault.SealText(ctx, purpose, record, plain)
}

func (s *service) OpenText(ctx context.Context, purpose string, record value.ID, ciphertext []byte, version int16) (string, error) {
	return s.store.Vault.OpenText(ctx, purpose, record, ciphertext, version)
}

func (s *service) CompletenessCounts(ctx context.Context) (Completeness, error) {
	counts, err := s.store.FieldCounts(ctx)
	return Completeness(counts), err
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

// Bound work before leasing a database connection. The database enforces
// the five-failure lock across instances independently of this local budget.
type pinLimits struct {
	mu         sync.Mutex
	byGuardian map[GuardianID]pinWindow
}

type pinWindow struct {
	until    time.Time
	attempts int
}

func (l *pinLimits) allow(id GuardianID, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.byGuardian == nil {
		l.byGuardian = make(map[GuardianID]pinWindow)
	}
	w, exists := l.byGuardian[id]
	const capacity = 4096
	if !exists && len(l.byGuardian) >= capacity {
		for key, entry := range l.byGuardian {
			if !now.Before(entry.until) {
				delete(l.byGuardian, key)
			}
		}
		if len(l.byGuardian) >= capacity {
			return false
		}
	}
	if !now.Before(w.until) {
		w = pinWindow{until: now.Add(time.Minute)}
	}
	if w.attempts >= 10 {
		return false
	}
	w.attempts++
	l.byGuardian[id] = w
	return true
}

func (s *service) ImportTeacher(ctx context.Context, tx pgx.Tx, key string) (value.ID, error) {
	return s.store.ImportTeacher(ctx, tx, key, value.Today(s.clock))
}

func (s *service) LinkChip(ctx context.Context, id value.ID, chip, key string) (bool, error) {
	on, err := s.cards.On(ctx)
	if err != nil {
		return false, err
	}
	if !on {
		return false, ErrNotFound
	}
	replay, err := s.store.LinkChip(ctx, id, chip, key, s.clock.Now())
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return false, ErrNotFound
	case errors.Is(err, domain.ErrChipTaken):
		return false, ErrChipTaken
	case errors.Is(err, domain.ErrChipReused):
		return false, ErrChipReused
	}
	return replay, err
}

func (s *service) GateCard(ctx context.Context, code string) (CardOwner, error) {
	if len(code) != 10 {
		return s.StudentCard(ctx, code)
	}
	on, err := s.cards.On(ctx)
	if err != nil {
		return CardOwner{}, err
	}
	if !on {
		return CardOwner{}, ErrNotFound
	}
	card, err := s.store.CardByChip(ctx, code, value.Today(s.clock))
	if errors.Is(err, domain.ErrNotFound) {
		return CardOwner{}, ErrNotFound
	}
	if err != nil {
		return CardOwner{}, err
	}
	return CardOwner{Card: card.ID, Student: card.Holder, Version: card.Version, Blocked: card.Reason() != ""}, nil
}
