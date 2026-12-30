// Package application records conduct, achievements and clubs, and keeps counselling notes among counsellors.
package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// ReadPupils opens the names of classes and pupils to both parts of the module.
const ReadPupils = "affairs.pupil.read"

// ReadCounselling is held by teachers; the position decides.
const ReadCounselling = "affairs.counselling.read"

// Permissions the service checks for reach.
const (
	readPolicy        = "affairs.policy.read"
	readIncidents     = "affairs.incident.read"
	createIncidents   = "affairs.incident.create"
	concludeIncidents = "affairs.incident.conclude"
	readAchievements  = "affairs.achievement.read"
	writeAchievements = "affairs.achievement.update"
	readClubs         = "affairs.club.read"
	writeClubs        = "affairs.club.update"
)

// Person is the signed-in caller. All means the permission covers the whole unit.
type Person struct {
	roster.Caller
	Counsellor bool
	Classes    []value.ID // led as homeroom teacher today
	Today      value.Date
}

func (p Person) leads(class value.ID) bool { return slices.Contains(p.Classes, class) }

type Pupil = roster.Pupil

type Class struct {
	ID   value.ID
	Name string
}

// Term is the semester of a day. It is zero between school years.
type Term struct {
	SchoolYear value.ID
	First      value.Date
}

// School is what affairs asks of the modules that own people and classes.
type School interface {
	// Caller is the signed-in person, or roster.ErrOff when the unit does not use student affairs.
	Caller(ctx context.Context, permission string) (Person, error)
	// Counsellor is the signed-in counsellor, ErrCounsellorsOnly for anybody else.
	Counsellor(ctx context.Context) (Person, error)
	TermOn(ctx context.Context, on value.Date) (Term, error)
	// Classes lists the classes of a school year in the unit's order.
	Classes(ctx context.Context, year value.ID, on value.Date) ([]Class, error)
	// Placements tells the class of every placed pupil on a day.
	Placements(ctx context.Context, on value.Date) (map[value.ID]Class, error)
	PupilsByID(ctx context.Context, ids []value.ID) (map[value.ID]Pupil, error)
	// Identities leaves out pupils the unit does not know.
	Identities(ctx context.Context, ids []value.ID) (map[value.ID]Identity, error)
	// Pupils lists a class by name.
	Pupils(ctx context.Context, class value.ID, on value.Date) ([]Pupil, error)
	// Coach returns ErrNotFound for somebody who does not work in the unit today.
	Coach(ctx context.Context, staff value.ID, on value.Date) error
	// StaffNames leaves out who has no record in the unit.
	StaffNames(ctx context.Context, staff []value.ID) (map[value.ID]string, error)
	// Seen records that the caller read sensitive records.
	Seen(ctx context.Context, operation, target string, ids []value.ID) error
}

// Change is one audited write. It never carries a name, text or number of points.
type Change struct {
	Action, Target string
	ID             value.ID
	Fields         map[string]any
}

type Trail interface {
	Record(ctx context.Context, c Change) error
}

// IncidentFilter selects reports. Without All the reader sees their own and those of the classes they lead; a counsellor sees
// all but the unfounded ones.
type IncidentFilter struct {
	Reader  Person
	Student value.ID
	State   string // open, concluded or empty for both
	Before  value.ID
	Limit   int
}

type Conduct interface {
	Trail
	Policy(ctx context.Context, lock bool) (d.Policy, error)
	SavePolicy(ctx context.Context, p d.Policy) error
	Incidents(ctx context.Context, f IncidentFilter) ([]d.Incident, error)
	// Incident locks a report for a write, whoever wrote it.
	Incident(ctx context.Context, id value.ID) (d.Incident, error)
	// AddIncident returns the ID the key was used for first, and whether this request added it.
	AddIncident(ctx context.Context, i d.Incident, key value.Submission) (value.ID, bool, error)
	SaveIncident(ctx context.Context, i d.Incident) error
	AchievementsOf(ctx context.Context, student value.ID) ([]d.Achievement, error)
}

type Achievements interface {
	Trail
	AchievementsPage(ctx context.Context, before value.ID, limit int) ([]d.Achievement, error)
	Achievement(ctx context.Context, id value.ID, lock bool) (d.Achievement, error)
	AddAchievement(ctx context.Context, a d.Achievement, key value.Submission) (value.ID, bool, error)
	SaveAchievement(ctx context.Context, a d.Achievement) error
	RemoveAchievement(ctx context.Context, id value.ID) error
}

// ClubSize is a club with how many members it has.
type ClubSize struct {
	d.Club
	Members int32
}

// Tally counts how a member took part.
type Tally struct{ Present, Excused, Absent int32 }

// MeetingCount is a meeting with how many came.
type MeetingCount struct {
	HeldOn         value.Date
	Activity       string
	Present, Total int32
}

type Clubs interface {
	Trail
	ClubList(ctx context.Context, coach value.ID, all bool) ([]ClubSize, error)
	Club(ctx context.Context, id value.ID, lock bool) (d.Club, error)
	AddClub(ctx context.Context, c d.Club, key value.Submission) (value.ID, bool, error)
	SaveClub(ctx context.Context, c d.Club) error
	// Members gives each member with their attendance since a day.
	Members(ctx context.Context, club value.ID, since value.Date) (map[value.ID]Tally, error)
	SetMembers(ctx context.Context, club value.ID, students []value.ID) error
	Meetings(ctx context.Context, club value.ID, since value.Date) ([]MeetingCount, error)
	Meeting(ctx context.Context, club value.ID, day value.Date) (d.Meeting, error)
	SaveMeeting(ctx context.Context, club value.ID, m d.Meeting) error
	RemoveMeeting(ctx context.Context, club value.ID, day value.Date) error
}

// Counselled is a pupil with their latest note.
type Counselled struct {
	Latest d.Note
	Notes  int32
}

type Counselling interface {
	Trail
	Counselled(ctx context.Context) ([]Counselled, error)
	Notes(ctx context.Context, student value.ID) ([]d.Note, error)
	Note(ctx context.Context, id value.ID, lock bool) (d.Note, error)
	AddNote(ctx context.Context, n d.Note, key value.Submission) (value.ID, bool, error)
	SaveNote(ctx context.Context, n d.Note) error
}

// Store opens one transaction per use case. Only Confidential reaches counselling notes and only Aid the aid register,
// so nothing else can read them.
type Store interface {
	Conduct(ctx context.Context, write bool, fn func(Conduct) error) error
	Achievements(ctx context.Context, write bool, fn func(Achievements) error) error
	Clubs(ctx context.Context, write bool, fn func(Clubs) error) error
	Confidential(ctx context.Context, write bool, fn func(Counselling) error) error
	Aid(ctx context.Context, write bool, fn func(AidRegister) error) error
}

type Service struct {
	School School
	Store  Store
}

// writer is a caller with a staff record: every entry names who wrote it.
func (s *Service) writer(ctx context.Context, permission string) (Person, error) {
	me, err := s.School.Caller(ctx, permission)
	if err == nil && me.Staff == (value.ID{}) {
		err = d.ErrNoStaff
	}
	return me, err
}

// Directory is the classes of today and, for one of them, its pupils.
type Directory struct {
	Classes []Class
	Pupils  []Pupil
	reader  Person // of conduct
}

// OpensRecords tells whether the caller may open the records of a class's pupils.
func (d Directory) OpensRecords(class value.ID) bool { return d.reader.opens(class) }

// opens is for a principal, a counsellor and the homeroom teacher.
func (p Person) opens(class value.ID) bool { return p.All || p.Counsellor || p.leads(class) }

// Pupils lists the classes, and the pupils of one class by name.
func (s *Service) Pupils(ctx context.Context, class value.ID) (Directory, error) {
	me, err := s.School.Caller(ctx, ReadPupils)
	if err != nil {
		return Directory{}, err
	}
	term, err := s.School.TermOn(ctx, me.Today)
	if err != nil || term.SchoolYear == (value.ID{}) {
		return Directory{}, err
	}
	out := Directory{}
	// A unit that uses only counselling has no records.
	if out.reader, err = s.School.Caller(ctx, readIncidents); err != nil && !errors.Is(err, roster.ErrOff) {
		return Directory{}, err
	}
	if out.Classes, err = s.School.Classes(ctx, term.SchoolYear, me.Today); err != nil || class == (value.ID{}) {
		return out, err
	}
	pupils, err := s.School.Pupils(ctx, class, me.Today)
	if err != nil {
		return out, err
	}
	out.Pupils = slices.DeleteFunc(pupils, func(p Pupil) bool { return !p.Active })
	return out, nil
}
