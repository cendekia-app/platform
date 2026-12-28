package application

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Peer is another school of the foundation, by name only.
type Peer struct {
	ID   value.ID
	Name string
}

// Foundation knows the schools around the caller's.
type Foundation interface {
	// Beside lists the other units of the scoped unit's foundation, by name.
	Beside(ctx context.Context) ([]Peer, error)
	// IsOffice reports whether the scoped unit is the office of its foundation.
	IsOffice(ctx context.Context) (bool, error)
	// Names are the units a foundation request reads.
	Names(ctx context.Context) (map[value.ID]string, error)
}

// Leaver is a pupil as a form of 0024 needs them. Guardian is empty when the pupil has none.
type Leaver struct {
	Active   bool
	Child    d.Child
	Guardian d.Guardian
}

// Pupils reads the pupils of the scoped unit.
type Pupils interface {
	// Leavers reads pupils with the named guardian, or with the primary one when it is zero. It leaves out a pupil of another unit.
	Leavers(ctx context.Context, students []value.ID, guardian value.ID) (map[value.ID]Leaver, error)
	Names(ctx context.Context, students []value.ID) (map[value.ID]string, error)
}

// OnwardSession works on what the school of origin keeps, for its office or for one guardian.
type OnwardSession interface {
	// Onwards lists the pupils sent, newest first. Without students it lists all that the caller may see.
	Onwards(ctx context.Context, students ...value.ID) ([]d.Onward, error)
	// AddOnward keeps one row for a submission and reports whether it was new.
	AddOnward(ctx context.Context, o d.Onward) (bool, error)
	CentralPage(ctx context.Context) (d.FoundationPage, error)
	SaveCentralPage(ctx context.Context, p d.FoundationPage) error
	// SharedForms are the waves whose form the scoped office shares.
	SharedForms(ctx context.Context) ([]value.ID, error)
	ShareForm(ctx context.Context, school, intake value.ID, by d.Person, shared bool) error
	Record(ctx context.Context, c Change) error
}

// OnwardStore keeps the pupils sent onward.
type OnwardStore interface {
	Onward(ctx context.Context, write bool, fn func(OnwardSession) error) error
	// Standings reads submissions of the scoped unit. One that is gone is left out.
	Standings(ctx context.Context, submissions []value.ID) (map[value.ID]d.Standing, error)
	// Inflow counts by wave what waits online and what came from the foundation.
	Inflow(ctx context.Context) (map[value.ID]d.Inflow, error)
}

// Central lets the schools of a foundation take in each other's pupils (0057). A child's details cross only in send.
type Central struct {
	Office     *Service
	Families   *Families
	Store      OnwardStore
	Foundation Foundation
	Pupils     Pupils
}

// NextWave is a wave of another school that takes pupils today.
type NextWave struct {
	School Peer
	Intake d.Intake
}

// Trip is a pupil on the way to another school.
type Trip struct {
	d.Onward
	Name     string // empty for a guardian, who sees one child
	Wave     NextWave
	Standing d.Standing
}

// Departure is the outcome for one pupil: a code for the guardian, or why the pupil was left out.
type Departure struct {
	Student value.ID
	Code    string
	Gap     d.Gap
}

// maxDepartures is a large class.
const maxDepartures = 60

// inSchool is the scope of one unit for work that no person of it does. It is only for a unit of the caller's foundation.
func inSchool(ctx context.Context, unit value.ID) context.Context {
	scope, _ := tenancy.From(ctx)
	ctx = tenancy.With(ctx, tenancy.Scope{Unit: unit, Foundation: scope.Foundation, Write: true, Subject: applicant})
	return tenancy.WithActor(ctx, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: applicant})
}

// origin is the caller's school while it takes part.
func (c *Central) origin(ctx context.Context) (value.ID, error) {
	unit, err := unitOf(ctx)
	if err != nil {
		return unit, err
	}
	return unit, c.Office.School.Central(ctx, unit)
}

// staff is the member of the office who calls.
func (c *Central) staff(ctx context.Context) (d.Person, value.ID, error) {
	unit, err := c.origin(ctx)
	if err != nil {
		return d.Person{}, unit, err
	}
	by, err := c.Office.School.Staff(ctx)
	return by, unit, err
}

// receives reports whether a school takes part and takes applications online. Without a page a family could not follow the application.
func (c *Central) receives(ctx context.Context, unit value.ID) (bool, error) {
	err := c.Office.School.Central(ctx, unit)
	if err == nil {
		err = c.Office.School.Online(ctx, unit)
	}
	if errors.Is(err, d.ErrCentralOff) || errors.Is(err, d.ErrOff) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	page, err := c.portal(ctx, unit)
	return page.Address != "", err
}

// intakes reads the waves of one other school.
func (c *Central) intakes(ctx context.Context, unit, intake value.ID) ([]d.Intake, error) {
	var out []d.Intake
	ctx = inSchool(ctx, unit)
	err := c.Office.Store.Within(ctx, false, func(q Session) error {
		var err error
		out, err = q.Intakes(ctx, intake, c.Office.today())
		return err
	})
	return out, err
}

// next lists the waves the pupils of a school can go to (0057/FR-003), the one that closes first on top.
func (c *Central) next(ctx context.Context, origin value.ID) ([]NextWave, error) {
	peers, err := c.Foundation.Beside(inSchool(ctx, origin))
	if err != nil {
		return nil, err
	}
	out := []NextWave{}
	for _, p := range peers {
		on, err := c.receives(ctx, p.ID)
		if err != nil {
			return nil, err
		}
		if !on {
			continue
		}
		waves, err := c.intakes(ctx, p.ID, value.ID{})
		if err != nil {
			return nil, err
		}
		for _, i := range waves {
			if i.Accepts(c.Office.today()) == nil {
				out = append(out, NextWave{p, i})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b NextWave) int { return cmp.Compare(a.Intake.EndsOn.String(), b.Intake.EndsOn.String()) })
	return out, nil
}

// Waves lists where the office may send its pupils.
func (c *Central) Waves(ctx context.Context) ([]NextWave, error) {
	_, unit, err := c.staff(ctx)
	if err != nil {
		return nil, err
	}
	return c.next(ctx, unit)
}

// trips adds to each pupil sent where they went and how it stands there.
func (c *Central) trips(ctx context.Context, origin value.ID, sent []d.Onward) ([]Trip, error) {
	out := make([]Trip, 0, len(sent))
	if len(sent) == 0 {
		return out, nil
	}
	peers, err := c.Foundation.Beside(inSchool(ctx, origin))
	if err != nil {
		return nil, err
	}
	waves, stands := map[value.ID]NextWave{}, map[value.ID]d.Standing{}
	for _, p := range peers {
		var there []value.ID
		for _, o := range sent {
			if o.School == p.ID {
				there = append(there, o.Submission)
			}
		}
		if len(there) == 0 {
			continue
		}
		rows, err := c.intakes(ctx, p.ID, value.ID{})
		if err != nil {
			return nil, err
		}
		for _, i := range rows {
			waves[i.ID] = NextWave{p, i}
		}
		found, err := c.Store.Standings(inSchool(ctx, p.ID), there)
		if err != nil {
			return nil, err
		}
		for id, s := range found {
			stands[id] = s
		}
	}
	for _, o := range sent {
		stand, known := stands[o.Submission]
		if !known || stand.Erased {
			continue
		}
		out = append(out, Trip{Onward: o, Wave: waves[o.Intake], Standing: stand})
	}
	return out, nil
}

// Sent lists the pupils of the school who were sent onward (0057/FR-006).
func (c *Central) Sent(ctx context.Context) ([]Trip, error) {
	_, unit, err := c.staff(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := c.onwards(ctx)
	if err != nil {
		return nil, err
	}
	out, err := c.trips(ctx, unit, rows)
	if err != nil || len(out) == 0 {
		return out, err
	}
	seen, ids := make([]value.ID, len(out)), make([]value.ID, len(out))
	for n, t := range out {
		seen[n], ids[n] = t.ID, t.Student
	}
	names, err := c.Pupils.Names(ctx, ids)
	if err != nil {
		return nil, err
	}
	for n := range out {
		out[n].Name = names[out[n].Student]
	}
	return out, c.Office.School.Seen(ctx, "listOnwardApplications", onwardKind, seen)
}

const onwardKind = "admission.onward"

func (c *Central) onwards(ctx context.Context, students ...value.ID) ([]d.Onward, error) {
	var out []d.Onward
	err := c.Store.Onward(ctx, false, func(q OnwardSession) error {
		var err error
		out, err = q.Onwards(ctx, students...)
		return err
	})
	return out, err
}

// sender is who sends pupils: a guardian for their own child, or an account of the office.
type sender struct {
	origin       d.Origin
	guardian, by *value.ID
	key          string
}

// Send lets the office send pupils to a wave (0057/FR-004). Each pupil stands on their own.
func (c *Central) Send(ctx context.Context, school, intake value.ID, students []value.ID, consent bool, key string) ([]Departure, error) {
	by, unit, err := c.staff(ctx)
	if err != nil {
		return nil, err
	}
	if len(students) == 0 || len(students) > maxDepartures {
		return nil, &d.FieldError{Field: "body.studentIds", Message: "Pilih 1 sampai 60 murid"}
	}
	name, err := c.Office.School.UnitName(ctx)
	if err != nil {
		return nil, err
	}
	students = slices.Clone(students)
	slices.SortFunc(students, func(a, b value.ID) int { return bytes.Compare(a[:], b[:]) })
	return c.send(ctx, sender{d.Origin{Unit: unit, Name: name}, nil, &by.Account, key}, school, intake, slices.Compact(students), consent)
}

// Check says who of the pupils could go to a wave now, and sends nobody (0057/UX-001). A pupil on the way there cannot go again.
func (c *Central) Check(ctx context.Context, school, intake value.ID, students []value.ID) ([]Departure, error) {
	_, unit, err := c.staff(ctx)
	if err != nil {
		return nil, err
	}
	from := sender{origin: d.Origin{Unit: unit}}
	class, err := c.class(ctx, from, school, intake, students)
	if err != nil {
		return nil, err
	}
	out := make([]Departure, 0, len(students))
	for _, student := range students {
		_, _, gap := class.ready(from, student, c.Office.Clock.Now(), c.Office.today())
		out = append(out, Departure{Student: student, Gap: gap})
	}
	return out, nil
}

func (c *Central) send(ctx context.Context, from sender, school, intake value.ID, students []value.ID, consent bool) ([]Departure, error) {
	if !consent {
		return nil, &d.FieldError{Field: "body.consent", Message: "Wali harus setuju dulu"}
	}
	class, err := c.class(ctx, from, school, intake, students)
	if err != nil {
		return nil, err
	}
	if len(students) > class.room && !class.fits(from, students, c.Office.Clock.Now(), c.Office.today()) {
		return nil, d.ErrOnlineClosed
	}
	out := make([]Departure, 0, len(students))
	for _, student := range students {
		one, err := c.depart(ctx, from, class, student)
		if err != nil {
			return nil, err
		}
		out = append(out, one)
	}
	return out, nil
}

// class is everything that decides which of its pupils may go to one wave.
type class struct {
	wave    NextWave
	room    int // submissions that still fit
	leavers map[value.ID]Leaver
	earlier []Trip // to the same wave
}

func (c *Central) class(ctx context.Context, from sender, school, intake value.ID, students []value.ID) (class, error) {
	var out class
	var err error
	if out.wave, out.room, err = c.wave(ctx, from.origin.Unit, school, intake); err != nil {
		return out, err
	}
	guardian := value.ID{}
	// The details of the pupil are read in the pupil's own school, for a submission and never for an answer.
	home := ctx
	if from.guardian != nil {
		guardian, home = *from.guardian, inSchool(ctx, from.origin.Unit)
	}
	if out.leavers, err = c.Pupils.Leavers(home, students, guardian); err != nil {
		return out, err
	}
	rows, err := c.onwards(ctx, students...)
	if err != nil {
		return out, err
	}
	out.earlier, err = c.trips(ctx, from.origin.Unit, slices.DeleteFunc(rows, func(o d.Onward) bool { return o.Intake != intake }))
	return out, err
}

// fits counts only new forms. A gap or a code renewed for the same attempt needs no place.
func (k class) fits(from sender, students []value.ID, now time.Time, today value.Date) bool {
	room := k.room
	for _, student := range students {
		_, attempt, gap := k.ready(from, student, now, today)
		if gap == d.NoGap && !slices.ContainsFunc(k.earlier, func(t Trip) bool {
			return t.Student == student && t.Attempt == attempt
		}) {
			room--
			if room < 0 {
				return false
			}
		}
	}
	return true
}

// ready fills the submission of one pupil and counts the attempt, or says why the pupil cannot go.
func (k class) ready(from sender, student value.ID, now time.Time, today value.Date) (d.Submission, int32, d.Gap) {
	s := d.Submission{ID: value.NewID(), State: d.SubmissionWaiting, Intake: k.wave.Intake.ID, ConsentAt: now, SentAt: now, Version: 1, From: &from.origin}
	attempt := int32(1)
	for _, t := range k.earlier {
		if t.Student != student || t.Attempt < attempt {
			continue
		}
		attempt = t.Attempt
		if t.Standing.Again() {
			attempt++
		} else if from.key == "" || t.Key != from.key {
			return s, attempt, d.GapSent
		}
	}
	who := k.leavers[student]
	who.Child.From = from.origin.Name
	return s, attempt, gapOf(who, &s, today)
}

// wave finds an open wave of a school beside the origin and how many submissions still fit.
func (c *Central) wave(ctx context.Context, origin, school, intake value.ID) (NextWave, int, error) {
	var none NextWave
	peers, err := c.Foundation.Beside(inSchool(ctx, origin))
	if err != nil {
		return none, 0, err
	}
	at := slices.IndexFunc(peers, func(p Peer) bool { return p.ID == school })
	if at < 0 {
		return none, 0, d.ErrNotFound
	}
	on, err := c.receives(ctx, school)
	if err != nil {
		return none, 0, err
	}
	if !on {
		return none, 0, d.ErrOnlineClosed
	}
	i, err := one(c.intakes(ctx, school, intake))
	if err != nil {
		return none, 0, err
	}
	if i.Accepts(c.Office.today()) != nil {
		return none, 0, d.ErrOnlineClosed
	}
	waiting, err := c.Families.Store.Waiting(ctx, school, intake)
	return NextWave{peers[at], i}, i.OnlineRoom() - waiting, err
}

// depart sends one pupil. The request is the same for the same pupil, wave and attempt, so a repeat never makes a second form.
func (c *Central) depart(ctx context.Context, from sender, k class, student value.ID) (Departure, error) {
	out, wave, now := Departure{Student: student}, k.wave, c.Office.Clock.Now()
	s, attempt, gap := k.ready(from, student, now, c.Office.today())
	if gap != d.NoGap {
		out.Gap = gap
		return out, nil
	}
	school := wave.School.ID
	hash, err := fingerprint([]any{"onward", from.origin.Unit, student, wave.Intake.ID, attempt})
	if err != nil {
		return out, err
	}
	code, digest := d.NewCode()
	id, err := c.Families.Store.Send(ctx, school, s, digest, sha256.Sum256([]byte(hash)), wave.Intake.OnlineRoom())
	if err != nil {
		return out, err
	}
	out.Code = code
	row := d.Onward{ID: value.NewID(), Student: student, School: school, Intake: wave.Intake.ID, Submission: id, Attempt: attempt, Guardian: from.guardian, By: from.by, Key: from.key, SentAt: now}
	return out, c.Store.Onward(ctx, true, func(q OnwardSession) error {
		if added, err := q.AddOnward(ctx, row); err != nil || !added {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.onward.create", Target: onwardKind, ID: row.ID, Fields: map[string]any{"school": school, "wave": wave.Intake.ID, "attempt": attempt}})
	})
}

// gapOf fills the submission or says what is missing.
func gapOf(who Leaver, s *d.Submission, today value.Date) d.Gap {
	switch {
	case !who.Active:
		return d.GapInactive
	case who.Guardian.Name == "":
		return d.GapGuardian
	case who.Guardian.Phone == "":
		return d.GapPhone
	}
	if s.Correct(who.Child, who.Guardian, today) != nil {
		return d.GapDetails
	}
	return d.NoGap
}

// ChildOnward is what a guardian sees on the page of their child.
type ChildOnward struct {
	Waves []NextWave
	Trips []Trip
	Code  string // after sending: the key to add photos of documents (0039/FR-005)
}

// guardian is the child of a family request in a school that takes part. A student who signed in as themself is refused.
func (c *Central) guardian(ctx context.Context) (tenancy.Scope, error) {
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Family() || scope.Self {
		return scope, d.ErrNotFound
	}
	_, err := c.origin(ctx)
	return scope, err
}

// Child shows a guardian the waves for their child and where the child was sent (0057/FR-005, FR-006).
func (c *Central) Child(ctx context.Context) (ChildOnward, error) {
	var out ChildOnward
	scope, err := c.guardian(ctx)
	if err != nil {
		return out, err
	}
	rows, err := c.onwards(ctx, scope.Child)
	if err != nil {
		return out, err
	}
	if out.Trips, err = c.trips(ctx, scope.Unit, rows); err != nil {
		return out, err
	}
	out.Waves, err = c.next(ctx, scope.Unit)
	return out, err
}

// SendChild sends the child of a guardian to a wave.
func (c *Central) SendChild(ctx context.Context, school, intake value.ID, consent bool, key string) (ChildOnward, error) {
	scope, err := c.guardian(ctx)
	if err != nil {
		return ChildOnward{}, err
	}
	name, err := c.Office.School.UnitName(inSchool(ctx, scope.Unit))
	if err != nil {
		return ChildOnward{}, err
	}
	sent, err := c.send(ctx, sender{d.Origin{Unit: scope.Unit, Name: name}, &scope.Guardian, nil, key}, school, intake, []value.ID{scope.Child}, consent)
	if err != nil {
		return ChildOnward{}, err
	}
	if sent[0].Gap != d.NoGap {
		return ChildOnward{}, &d.GapError{Gap: sent[0].Gap}
	}
	out, err := c.Child(ctx)
	out.Code = sent[0].Code
	return out, err
}

// AnswerChild takes the offered seat for the child or withdraws, like the holder of a code does (0039/FR-009).
func (c *Central) AnswerChild(ctx context.Context, id value.ID, accept bool) (ChildOnward, error) {
	scope, err := c.guardian(ctx)
	if err != nil {
		return ChildOnward{}, err
	}
	rows, err := c.onwards(ctx, scope.Child)
	if err != nil {
		return ChildOnward{}, err
	}
	at := slices.IndexFunc(rows, func(o d.Onward) bool { return o.ID == id })
	if at < 0 {
		return ChildOnward{}, d.ErrNotFound
	}
	there := inSchool(ctx, rows[at].School)
	stands, err := c.Store.Standings(there, []value.ID{rows[at].Submission})
	if err != nil {
		return ChildOnward{}, err
	}
	stand, ok := stands[rows[at].Submission]
	switch {
	case !ok || stand.Erased:
		return ChildOnward{}, d.ErrNotFound
	case stand.Application != nil:
		_, err = c.Office.answerOffer(there, Own{Submission: d.Submission{ID: rows[at].Submission, Version: stand.Version}, Application: stand.Application}, accept)
	case accept:
		err = d.ErrSubmission
	default:
		err = c.Office.withdrawSubmission(there, rows[at].Submission)
	}
	if err != nil {
		return ChildOnward{}, err
	}
	return c.Child(ctx)
}

// withdrawSubmission ends a form for its family, under the lock of its wave.
func (s *Service) withdrawSubmission(ctx context.Context, id value.ID) error {
	return s.Store.Within(ctx, true, func(q Session) error {
		x, err := q.Submission(ctx, id)
		if err != nil {
			return err
		}
		if _, err := q.Hold(ctx, x.Intake, s.today()); err != nil {
			return err
		}
		if x, err = q.HoldSubmission(ctx, id); err != nil {
			return err
		}
		if err := x.Withdraw(); err != nil {
			return err
		}
		return saveSubmission(ctx, q, x)
	})
}

// SchoolIntakes are the waves of one school for the board.
type SchoolIntakes struct {
	School Peer
	Waves  []d.Intake
	Inflow map[value.ID]d.Inflow
}

// overviewDays is how long a wave stays in the overview after its last day.
const overviewDays = 300

// Overview reads every school of a foundation request that takes part (0057/FR-008).
func (c *Central) Overview(ctx context.Context) ([]SchoolIntakes, error) {
	names, err := c.Foundation.Names(ctx)
	if err != nil {
		return nil, err
	}
	out := []SchoolIntakes{}
	since := c.Office.today().AddDays(-overviewDays)
	err = tenancy.EachUnit(ctx, func(ctx context.Context, unit value.ID) error {
		if on, err := c.takesPart(ctx, unit); err != nil || !on {
			return err
		}
		one := SchoolIntakes{School: Peer{unit, names[unit]}}
		if err := c.Office.Store.Within(ctx, false, func(q Session) error {
			rows, err := q.Intakes(ctx, value.ID{}, c.Office.today())
			one.Waves = slices.DeleteFunc(rows, func(i d.Intake) bool { return i.Status == d.IntakeDraft || i.EndsOn.Before(since) })
			return err
		}); err != nil {
			return err
		}
		var err error
		one.Inflow, err = c.Store.Inflow(ctx)
		out = append(out, one)
		return err
	})
	return out, err
}

// Page reads the page of the foundation in its office. It is empty until somebody saved it.
func (c *Central) Page(ctx context.Context) (d.FoundationPage, error) {
	var out d.FoundationPage
	if err := c.office(ctx); err != nil {
		return out, err
	}
	err := c.Store.Onward(ctx, false, func(q OnwardSession) error {
		var err error
		out, err = q.CentralPage(ctx)
		return err
	})
	return out, err
}

func (c *Central) office(ctx context.Context) error {
	if _, err := c.origin(ctx); err != nil {
		return err
	}
	is, err := c.Foundation.IsOffice(ctx)
	if err == nil && !is {
		err = d.ErrNotOffice
	}
	return err
}

// SavePage gives the page its address and name and opens or closes it (0057/FR-002).
func (c *Central) SavePage(ctx context.Context, p d.FoundationPage) (d.FoundationPage, error) {
	if err := c.office(ctx); err != nil {
		return p, err
	}
	if !addressPattern.MatchString(p.Address) {
		return p, &d.FieldError{Field: "body.address", Message: "Pakai 3 sampai 40 huruf kecil, angka, atau tanda hubung"}
	}
	var err error
	if p.Name, err = d.PageName(p.Name); err != nil {
		return p, err
	}
	if p.Office, err = unitOf(ctx); err != nil {
		return p, err
	}
	return p, c.Store.Onward(ctx, true, func(q OnwardSession) error {
		if err := q.SaveCentralPage(ctx, p); err != nil {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.central_page.update", Target: "admission.central_page", ID: p.Office, Fields: map[string]any{"address": p.Address, "published": p.Published}})
	})
}

// PublicSchool is a school on the page of its foundation.
type PublicSchool struct {
	Portal d.Portal
	Waves  []d.Intake
}

// Show opens the page of a foundation for anybody. Each school is read like its own public page is (0057/NFR-003).
func (c *Central) Show(ctx context.Context, address string) (d.FoundationPage, []PublicSchool, error) {
	page, err := c.Families.Store.FoundationPage(ctx, address)
	if err != nil {
		return page, nil, err
	}
	if err := c.Office.School.Central(ctx, page.Office); err != nil {
		if errors.Is(err, d.ErrCentralOff) {
			err = d.ErrNoPage
		}
		return page, nil, err
	}
	peers, err := c.Foundation.Beside(inSchool(ctx, page.Office))
	if err != nil {
		return page, nil, err
	}
	out := []PublicSchool{}
	for _, p := range peers {
		on, err := c.receives(ctx, p.ID)
		if err != nil {
			return page, nil, err
		}
		if !on {
			continue
		}
		portal, err := c.portal(ctx, p.ID)
		if err != nil {
			return page, nil, err
		}
		if !portal.Published {
			continue
		}
		portal, waves, err := c.Families.Page(ctx, portal.Address)
		if errors.Is(err, d.ErrNoPage) { // closed a moment ago
			continue
		}
		if err != nil {
			return page, nil, err
		}
		out = append(out, PublicSchool{portal, waves})
	}
	return page, out, nil
}

func (c *Central) portal(ctx context.Context, unit value.ID) (d.Portal, error) {
	var out d.Portal
	ctx = inSchool(ctx, unit)
	err := c.Office.Store.Within(ctx, false, func(q Session) error {
		var err error
		out, err = q.Portal(ctx)
		return err
	})
	return out, err
}
