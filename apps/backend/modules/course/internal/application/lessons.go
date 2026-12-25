package application

import (
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/course/internal/domain"
)

// PlanSessions plans one session, or the same one every week, or none when the tutor is busy on any of the days
// (FR-006, FR-007).
func (s *Service) PlanSessions(ctx context.Context, cohort value.ID, first d.Session, weeks int) error {
	me, err := s.office(ctx, ManageCohort)
	if err != nil {
		return err
	}
	if err := s.School.CanTeach(ctx, first.Tutor, first.Day); err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		c, err := tx.Cohort(ctx, cohort)
		if err != nil {
			return err
		}
		if err := tx.HoldProgramme(ctx, c.Programme); err != nil {
			return err
		}
		if c, err = tx.Cohort(ctx, cohort); err != nil {
			return err
		}
		rows, err := c.Weekly(first, weeks)
		if err != nil {
			return err
		}
		if err := tx.HoldTutor(ctx, first.Tutor); err != nil {
			return err
		}
		taken, err := tx.SessionsOf(ctx, first.Tutor, rows[0].Day, rows[len(rows)-1].Day)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if slices.ContainsFunc(taken, row.Clashes) {
				return &d.BusyError{On: row.Day}
			}
		}
		if err := tx.AddSessions(ctx, rows, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.session.create", Target: "course.cohort", ID: cohort, Fields: map[string]any{"sessions": len(rows), "first": rows[0].Day.String()}})
	})
}

// CancelSession keeps a session with the reason; it counts for nobody.
func (s *Service) CancelSession(ctx context.Context, id value.ID, reason string) error {
	me, err := s.office(ctx, ManageCohort)
	if err != nil {
		return err
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return &d.FieldError{Field: "body.reason", Message: "Isi alasannya"}
	}
	return s.Store.Within(ctx, func(tx Session) error {
		x, err := tx.Lesson(ctx, id)
		if err != nil {
			return err
		}
		if x.Cancelled {
			return d.ErrCancelled
		}
		if err := tx.CancelSession(ctx, id, reason, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.session.cancel", Target: "course.session", ID: id})
	})
}

type Agenda struct {
	Items  []LessonRow
	Tutors map[value.ID]string
	Now    Caller
}

// Agenda lists what comes in the next weeks and what still lacks attendance (FR-008).
func (s *Service) Agenda(ctx context.Context) (Agenda, error) {
	me, err := s.School.Caller(ctx, ReadCohort)
	if err != nil {
		return Agenda{}, err
	}
	out := Agenda{Now: me}
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		out.Items, err = tx.Lessons(ctx, me.only(), me.Today, me.Today.AddDays(comingDays))
		return err
	}); err != nil {
		return out, err
	}
	staff := make([]value.ID, len(out.Items))
	for i, x := range out.Items {
		staff[i] = x.Tutor
		out.Items[i].Unmarked = x.Unmarked && x.Begun(me.At)
	}
	out.Tutors, err = s.School.StaffNames(ctx, staff)
	return out, err
}

type (
	// Comer is a learner of the day of a session. Status is empty until somebody records it.
	Comer struct {
		Learner      value.ID
		Name, Status string
	}
	LessonPage struct {
		Session           d.Session
		Cohort, Programme string
		Tutor             string
		Comers            []Comer
		Begun, Mine       bool // Mine: the caller may record it
	}
)

// Lesson shows a session with the learners of that day.
func (s *Service) Lesson(ctx context.Context, id value.ID) (LessonPage, error) {
	me, err := s.School.Caller(ctx, ReadCohort)
	if err != nil {
		return LessonPage{}, err
	}
	var out LessonPage
	var learners []d.Learner
	var marks d.Marks
	if err := s.Store.Within(ctx, func(tx Session) error {
		if out.Session, err = tx.Lesson(ctx, id); err != nil {
			return err
		}
		if err := me.reach(ctx, tx, out.Session.Cohort); err != nil {
			return err
		}
		c, err := tx.Cohort(ctx, out.Session.Cohort)
		if err != nil {
			return err
		}
		p, err := tx.Programme(ctx, c.Programme)
		if err != nil {
			return err
		}
		out.Cohort, out.Programme = c.Name, p.Name
		if learners, err = tx.Learners(ctx, c.ID); err != nil {
			return err
		}
		marks, err = tx.Marks(ctx, c.ID)
		return err
	}); err != nil {
		return LessonPage{}, err
	}
	out.Begun, out.Mine = out.Session.Begun(me.At), me.All || out.Session.Tutor == me.Staff
	learners = slices.DeleteFunc(learners, func(l d.Learner) bool { return !l.In(out.Session.Day) })
	students := make([]value.ID, len(learners))
	for i, l := range learners {
		students[i] = l.Student
	}
	names, err := s.School.Names(ctx, students)
	if err != nil {
		return LessonPage{}, err
	}
	for _, l := range learners {
		out.Comers = append(out.Comers, Comer{Learner: l.ID, Name: names[l.Student], Status: marks[id][l.ID]})
	}
	slices.SortStableFunc(out.Comers, func(a, b Comer) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	tutors, err := s.School.StaffNames(ctx, []value.ID{out.Session.Tutor})
	if err != nil {
		return LessonPage{}, err
	}
	out.Tutor = tutors[out.Session.Tutor]
	return out, s.School.Seen(ctx, "getCourseSession", students)
}

// RecordAttendance keeps who came, for everybody who was in the group that day (FR-009).
func (s *Service) RecordAttendance(ctx context.Context, id value.ID, version int32, marks map[value.ID]string) error {
	me, err := s.School.Caller(ctx, RecordAttendance)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, func(tx Session) error {
		x, err := tx.Lesson(ctx, id)
		if err != nil {
			return err
		}
		if !me.All && x.Tutor != me.Staff {
			return d.ErrNotFound
		}
		if !x.Begun(me.At) {
			return d.ErrNotBegun
		}
		learners, err := tx.Learners(ctx, x.Cohort)
		if err != nil {
			return err
		}
		if err := x.Attendance(learners, marks); err != nil {
			return err
		}
		if err := tx.SaveMarks(ctx, id, version, marks, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "course.attendance.update", Target: "course.session", ID: id, Fields: map[string]any{"learners": len(marks)}})
	})
}
