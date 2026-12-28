package application

import (
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

type CohortList struct {
	Items []CohortRow
	Today value.Date
}

// Cohorts lists every group for the office and the principal, and their own for a tutor.
func (s *Service) Cohorts(ctx context.Context) (CohortList, error) {
	me, err := s.School.Caller(ctx, ReadCohort)
	if err != nil {
		return CohortList{}, err
	}
	out := CohortList{Today: me.Today}
	err = s.Store.Within(ctx, func(tx Session) (err error) {
		out.Items, err = tx.Cohorts(ctx, me.only(), me.Today)
		return err
	})
	return out, err
}

// only is the tutor whose groups the caller may see, or nil for everybody's.
func (c Caller) only() *value.ID {
	if c.All {
		return nil
	}
	return &c.Staff
}

// reach answers ErrNotFound for a group the caller has no session in (BR-006).
func (c Caller) reach(ctx context.Context, tx Session, cohort value.ID) error {
	if c.All {
		return nil
	}
	teaches, err := tx.Teaches(ctx, c.Staff, cohort)
	if err == nil && !teaches {
		err = d.ErrNotFound
	}
	return err
}

// SaveCohort opens a group, or changes the one with c.ID at version c.Version (FR-003).
func (s *Service) SaveCohort(ctx context.Context, c d.Cohort) (value.ID, error) {
	if _, err := s.office(ctx, ManageCohort); err != nil {
		return c.ID, err
	}
	action := "course.cohort.update"
	err := s.Store.Within(ctx, func(tx Session) error {
		var learners []d.Learner
		var sessions []d.Session
		if c.Version == 0 {
			c.ID, action = value.NewID(), "course.cohort.create"
			p, err := tx.Programme(ctx, c.Programme)
			if err != nil {
				return err
			}
			if p.Archived {
				return &d.FieldError{Field: "body.programmeId", Message: "Program ini sudah diarsipkan"}
			}
		} else {
			old, err := tx.Cohort(ctx, c.ID)
			if err != nil {
				return err
			}
			c.Programme = old.Programme
			if err := tx.HoldProgramme(ctx, c.Programme); err != nil {
				return err
			}
			if learners, err = tx.Learners(ctx, c.ID); err != nil {
				return err
			}
			if sessions, err = tx.Sessions(ctx, c.ID); err != nil {
				return err
			}
		}
		var err error
		if c, err = c.Clean(learners, sessions); err != nil {
			return err
		}
		c.Version++
		if err := tx.SaveCohort(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: action, Target: "course.cohort", ID: c.ID, Fields: map[string]any{"programme": c.Programme.String(), "starts": c.Starts.String()}})
	})
	return c.ID, err
}

type (
	// LearnerRow is a learner with how far they are.
	LearnerRow struct {
		d.Learner
		Name             string
		Progress         d.Progress
		Scores           map[value.ID]int32
		Attended, Passed bool
		Certificates     []d.Certificate // newest first
	}
	SessionRow struct {
		d.Session
		Tutor    string
		Unmarked bool // began and lacks somebody's attendance
	}
	CohortPage struct {
		Cohort    d.Cohort
		Programme d.Programme
		Learners  []LearnerRow
		Sessions  []SessionRow
		Today     value.Date
	}
)

// group is what the store knows about one group.
type group struct {
	cohort       d.Cohort
	programme    d.Programme
	learners     []d.Learner
	sessions     []d.Session
	marks        d.Marks
	scores       map[value.ID]map[value.ID]int32
	certificates []d.Certificate
}

func readGroup(ctx context.Context, tx Session, id value.ID) (g group, err error) {
	if g.cohort, err = tx.Cohort(ctx, id); err != nil {
		return g, err
	}
	if g.programme, err = tx.Programme(ctx, g.cohort.Programme); err != nil {
		return g, err
	}
	if g.learners, err = tx.Learners(ctx, id); err != nil {
		return g, err
	}
	if g.sessions, err = tx.Sessions(ctx, id); err != nil {
		return g, err
	}
	if g.marks, err = tx.Marks(ctx, id); err != nil {
		return g, err
	}
	if g.scores, err = tx.Scores(ctx, id); err != nil {
		return g, err
	}
	g.certificates, err = tx.Certificates(ctx, id)
	return g, err
}

// Cohort shows a group with its learners, sessions and certificates (FR-011).
func (s *Service) Cohort(ctx context.Context, id value.ID) (CohortPage, error) {
	me, err := s.School.Caller(ctx, ReadCohort)
	if err != nil {
		return CohortPage{}, err
	}
	var g group
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if err := me.reach(ctx, tx, id); err != nil {
			return err
		}
		g, err = readGroup(ctx, tx, id)
		return err
	}); err != nil {
		return CohortPage{}, err
	}
	return s.page(ctx, me, g)
}

func (s *Service) page(ctx context.Context, me Caller, g group) (CohortPage, error) {
	out := CohortPage{Cohort: g.cohort, Programme: g.programme, Learners: make([]LearnerRow, len(g.learners)), Sessions: make([]SessionRow, len(g.sessions)), Today: me.Today}
	students, staff := make([]value.ID, len(g.learners)), make([]value.ID, len(g.sessions))
	for i, l := range g.learners {
		students[i] = l.Student
	}
	for i, x := range g.sessions {
		staff[i] = x.Tutor
	}
	names, err := s.School.Names(ctx, students)
	if err != nil {
		return out, err
	}
	tutors, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return out, err
	}
	for i, l := range g.learners {
		row := LearnerRow{Learner: l, Name: names[l.Student], Progress: g.programme.Follow(l, g.sessions, g.marks), Scores: g.scores[l.ID]}
		row.Attended, row.Passed = g.programme.Attended(row.Progress), g.programme.Passed(row.Scores)
		for _, c := range g.certificates {
			if c.Learner == l.ID {
				row.Certificates = append(row.Certificates, c)
			}
		}
		out.Learners[i] = row
	}
	slices.SortStableFunc(out.Learners, func(a, b LearnerRow) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	for i, x := range g.sessions {
		out.Sessions[i] = SessionRow{Session: x, Tutor: tutors[x.Tutor], Unmarked: !x.Cancelled && x.Begun(me.At) && x.Unmarked(g.learners, g.marks)}
	}
	return out, s.School.Seen(ctx, "getCohort", students)
}

// AddLearner takes somebody into a group on any day while it is open and has a place (FR-004, BR-004, NFR-001).
func (s *Service) AddLearner(ctx context.Context, cohort, student value.ID, joined value.Date) (value.ID, error) {
	l := d.Learner{ID: value.NewID(), Cohort: cohort, Student: student, Joined: joined}
	me, err := s.office(ctx, ManageCohort)
	if err != nil {
		return l.ID, err
	}
	if err := s.School.Student(ctx, student); err != nil {
		return l.ID, err
	}
	return l.ID, s.Store.Within(ctx, func(tx Session) error {
		c, err := tx.Cohort(ctx, cohort)
		if err != nil {
			return err
		}
		if err := tx.HoldProgramme(ctx, c.Programme); err != nil {
			return err
		}
		// Read again: another write may have changed the group while this one waited.
		if c, err = tx.Cohort(ctx, cohort); err != nil {
			return err
		}
		learners, err := tx.Learners(ctx, cohort)
		if err != nil {
			return err
		}
		if err := c.Admit(learners, student, joined); err != nil {
			return err
		}
		elsewhere, err := tx.Elsewhere(ctx, c.Programme, student, joined)
		if err != nil {
			return err
		}
		if elsewhere {
			return d.ErrLearning
		}
		if err := tx.AddLearner(ctx, l, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.learner.create", Target: "course.learner", ID: l.ID, Fields: map[string]any{"cohort": cohort.String(), "joined": joined.String()}})
	})
}

// EndLearner keeps the day somebody leaves and why (FR-005).
func (s *Service) EndLearner(ctx context.Context, id value.ID, left value.Date, reason string) error {
	me, err := s.office(ctx, ManageCohort)
	if err != nil {
		return err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return &d.FieldError{Field: "body.reason", Message: "Isi alasannya"}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		l, err := tx.Learner(ctx, id)
		switch {
		case err != nil:
			return err
		case l.Left != nil:
			return d.ErrLeft
		case left.Before(l.Joined):
			return &d.FieldError{Field: "body.left", Message: "Peserta belum masuk pada tanggal itu"}
		case left.After(me.Today):
			return &d.FieldError{Field: "body.left", Message: "Tanggal keluar paling lambat hari ini"}
		}
		l.Left, l.Reason = &left, reason
		if err := tx.EndLearner(ctx, l, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.learner.end", Target: "course.learner", ID: id, Fields: map[string]any{"left": left.String()}})
	})
}
