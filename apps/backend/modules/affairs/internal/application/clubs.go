package application

import (
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// ClubList is the clubs with whether the caller may add one.
type ClubList struct {
	Items     []ClubSize
	CanManage bool
}

func coaches(me Person, c d.Club) bool {
	return me.Staff != (value.ID{}) && (me.All || c.Coach == me.Staff)
}

// Clubs lists the clubs the caller coaches, or all of them for the office and the principal.
func (s *Service) Clubs(ctx context.Context) (ClubList, error) {
	me, err := s.School.Caller(ctx, readClubs)
	if err != nil {
		return ClubList{}, err
	}
	out := ClubList{CanManage: me.All && me.Staff != (value.ID{})}
	err = s.Store.Clubs(ctx, false, func(tx Clubs) (e error) {
		out.Items, e = tx.ClubList(ctx, me.Staff, me.All)
		return e
	})
	return out, err
}

// manager is somebody who may set up clubs, with a coach who works in the unit.
func (s *Service) manager(ctx context.Context, c d.Club) (Person, d.Club, error) {
	me, err := s.writer(ctx, writeClubs)
	if err != nil {
		return me, c, err
	}
	if !me.All {
		return me, c, d.ErrForbidden
	}
	if c, err = c.Clean(); err != nil {
		return me, c, err
	}
	return me, c, nil
}

func (s *Service) coach(ctx context.Context, me Person, staff value.ID) error {
	err := s.School.Coach(ctx, staff, me.Today)
	if errors.Is(err, d.ErrNotFound) {
		return &d.FieldError{Field: "body.coachId", Message: "Pilih pegawai yang masih bertugas"}
	}
	return err
}

// AddClub sets up a club.
func (s *Service) AddClub(ctx context.Context, key value.Submission, c d.Club) (ClubDetail, bool, error) {
	me, c, err := s.manager(ctx, c)
	if err != nil {
		return ClubDetail{}, false, err
	}
	if err := s.coach(ctx, me, c.Coach); err != nil {
		return ClubDetail{}, false, err
	}
	c.ID, c.RecordedBy, c.Archived, c.Version = value.NewID(), me.Staff, false, 1
	replay := false
	err = s.Store.Clubs(ctx, true, func(tx Clubs) error {
		id, added, err := tx.AddClub(ctx, c, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "affairs.club.create", Target: "affairs.club", ID: id, Fields: map[string]any{"archived": false}})
		}
		replay = true
		c, err = tx.Club(ctx, id, false)
		return err
	})
	if err != nil {
		return ClubDetail{}, false, err
	}
	out, err := s.Club(ctx, c.ID)
	return out, replay, err
}

// SaveClub changes or archives a club. Its members and meetings stay.
func (s *Service) SaveClub(ctx context.Context, version int32, c d.Club) (ClubDetail, error) {
	me, c, err := s.manager(ctx, c)
	if err != nil {
		return ClubDetail{}, err
	}
	err = s.Store.Clubs(ctx, true, func(tx Clubs) error {
		old, err := tx.Club(ctx, c.ID, true)
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		if c.Coach != old.Coach {
			if err := s.coach(ctx, me, c.Coach); err != nil {
				return err
			}
		}
		c.RecordedBy, c.Version = old.RecordedBy, old.Version+1
		if err := tx.SaveClub(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.club.update", Target: "affairs.club", ID: c.ID, Fields: map[string]any{"archived": c.Archived}})
	})
	if err != nil {
		return ClubDetail{}, err
	}
	return s.Club(ctx, c.ID)
}

// Member is a pupil of a club with their attendance this semester.
type Member struct {
	Pupil Pupil
	Class Class
	Tally Tally
}

// ClubDetail is a club with its members by name and its meetings of this semester, newest first.
type ClubDetail struct {
	d.Club
	Members            []Member
	Meetings           []MeetingCount
	CanEdit, CanManage bool
}

// open finds a club the caller coaches or manages.
func (s *Service) open(ctx context.Context, tx Clubs, me Person, id value.ID, lock bool) (d.Club, error) {
	c, err := tx.Club(ctx, id, lock)
	if err == nil && !me.All && c.Coach != me.Staff {
		return c, d.ErrNotFound
	}
	return c, err
}

// members names those of the pupils who are still at school.
func (s *Service) members(ctx context.Context, me Person, tallies map[value.ID]Tally) ([]Member, error) {
	ids := make([]value.ID, 0, len(tallies))
	for id := range tallies {
		ids = append(ids, id)
	}
	pupils, err := s.School.PupilsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Placements(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	out := make([]Member, 0, len(ids))
	for _, id := range ids {
		if p := pupils[id]; p.Active {
			out = append(out, Member{Pupil: p, Class: classes[id], Tally: tallies[id]})
		}
	}
	slices.SortFunc(out, func(a, b Member) int { return roster.ByName(a.Pupil, b.Pupil) })
	return out, nil
}

// Club opens a club.
func (s *Service) Club(ctx context.Context, id value.ID) (ClubDetail, error) {
	me, err := s.School.Caller(ctx, readClubs)
	if err != nil {
		return ClubDetail{}, err
	}
	term, err := s.School.TermOn(ctx, me.Today)
	if err != nil {
		return ClubDetail{}, err
	}
	var out ClubDetail
	var tallies map[value.ID]Tally
	if err := s.Store.Clubs(ctx, false, func(tx Clubs) error {
		if out.Club, err = s.open(ctx, tx, me, id, false); err != nil {
			return err
		}
		if tallies, err = tx.Members(ctx, id, term.First); err != nil {
			return err
		}
		out.Meetings, err = tx.Meetings(ctx, id, term.First)
		return err
	}); err != nil {
		return out, err
	}
	out.CanEdit, out.CanManage = coaches(me, out.Club), me.All && me.Staff != (value.ID{})
	out.Members, err = s.members(ctx, me, tallies)
	return out, err
}

// SetMembers replaces the members with these active pupils.
func (s *Service) SetMembers(ctx context.Context, id value.ID, version int32, students []value.ID) (ClubDetail, error) {
	me, err := s.writer(ctx, writeClubs)
	if err != nil {
		return ClubDetail{}, err
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return ClubDetail{}, err
	}
	for _, id := range students {
		if !pupils[id].Active {
			return ClubDetail{}, d.ErrNotFound
		}
	}
	err = s.Store.Clubs(ctx, true, func(tx Clubs) error {
		c, err := s.open(ctx, tx, me, id, true)
		if err != nil {
			return err
		}
		if c.Version != version {
			return &d.VersionError{Current: c.Version}
		}
		if err := tx.SetMembers(ctx, id, students); err != nil {
			return err
		}
		c.Version++
		if err := tx.SaveClub(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.club.members", Target: "affairs.club", ID: id, Fields: map[string]any{"members": len(students)}})
	})
	if err != nil {
		return ClubDetail{}, err
	}
	return s.Club(ctx, id)
}

// Mark is how one pupil took part.
type Mark struct {
	Pupil Pupil
	State string
}

// MeetingDetail is a meeting with everybody who was marked.
type MeetingDetail struct {
	HeldOn   value.Date
	Activity string
	Marks    []Mark
}

// Meeting opens one day of a club.
func (s *Service) Meeting(ctx context.Context, id value.ID, day value.Date) (MeetingDetail, error) {
	me, err := s.School.Caller(ctx, readClubs)
	if err != nil {
		return MeetingDetail{}, err
	}
	var m d.Meeting
	if err := s.Store.Clubs(ctx, false, func(tx Clubs) error {
		if _, err := s.open(ctx, tx, me, id, false); err != nil {
			return err
		}
		m, err = tx.Meeting(ctx, id, day)
		return err
	}); err != nil {
		return MeetingDetail{}, err
	}
	return s.meeting(ctx, m)
}

func (s *Service) meeting(ctx context.Context, m d.Meeting) (MeetingDetail, error) {
	out := MeetingDetail{HeldOn: m.HeldOn, Activity: m.Activity, Marks: make([]Mark, 0, len(m.Marks))}
	ids := make([]value.ID, 0, len(m.Marks))
	for id := range m.Marks {
		ids = append(ids, id)
	}
	pupils, err := s.School.PupilsByID(ctx, ids)
	if err != nil {
		return out, err
	}
	for _, id := range ids {
		out.Marks = append(out.Marks, Mark{Pupil: pupils[id], State: m.Marks[id]})
	}
	slices.SortFunc(out.Marks, func(a, b Mark) int { return roster.ByName(a.Pupil, b.Pupil) })
	return out, nil
}

// SaveMeeting replaces what is recorded for a day. Marking nobody takes the meeting back. A new meeting is refused on a
// day that has one, unless it is the same person's retry of what they saved.
func (s *Service) SaveMeeting(ctx context.Context, id value.ID, m d.Meeting, isNew bool) (MeetingDetail, error) {
	me, err := s.writer(ctx, writeClubs)
	if err != nil {
		return MeetingDetail{}, err
	}
	if m.HeldOn.After(me.Today) {
		return MeetingDetail{}, &d.FieldError{Field: "path.day", Message: "Tanggal belum terjadi"}
	}
	m.RecordedBy = me.Staff
	err = s.Store.Clubs(ctx, true, func(tx Clubs) error {
		if _, err := s.open(ctx, tx, me, id, true); err != nil {
			return err
		}
		before, found, err := recorded(ctx, tx, id, m.HeldOn)
		if err != nil {
			return err
		}
		if isNew && found {
			if before.RecordedBy == m.RecordedBy && before.Activity == m.Activity && maps.Equal(before.Marks, m.Marks) {
				return nil
			}
			return d.ErrMeetingTaken
		}
		if err := known(ctx, tx, id, before, m); err != nil {
			return err
		}
		if len(m.Marks) == 0 {
			err = tx.RemoveMeeting(ctx, id, m.HeldOn)
		} else {
			err = tx.SaveMeeting(ctx, id, m)
		}
		if err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.club.meeting", Target: "affairs.club", ID: id, Fields: map[string]any{"day": m.HeldOn.String(), "members": len(m.Marks)}})
	})
	if err != nil {
		return MeetingDetail{}, err
	}
	return s.meeting(ctx, m)
}

// recorded reads the meeting of a day, and whether there is one.
func recorded(ctx context.Context, tx Clubs, club value.ID, day value.Date) (d.Meeting, bool, error) {
	m, err := tx.Meeting(ctx, club, day)
	if errors.Is(err, d.ErrNotFound) {
		return m, false, nil
	}
	return m, err == nil, err
}

// known accepts members, and pupils who left the club but were marked on that day.
func known(ctx context.Context, tx Clubs, club value.ID, before, m d.Meeting) error {
	members, err := tx.Members(ctx, club, m.HeldOn)
	if err != nil {
		return err
	}
	for id := range m.Marks {
		_, member := members[id]
		_, marked := before.Marks[id]
		if !member && !marked {
			return d.ErrNotFound
		}
	}
	return nil
}
