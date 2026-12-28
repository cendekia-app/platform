package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

type (
	// PupilPlans is a pupil with the plan in the making and the one in use.
	PupilPlans struct {
		Pupil
		Making *d.Plan
		Used   *d.Plan
	}
	PlanList struct {
		Items []PupilPlans
		Today value.Date
	}
	// StudentPlans is everything a support teacher reads about one pupil.
	StudentPlans struct {
		Student   Named
		Plans     []d.Plan // the one in the making, the one in use, then ended ones
		Progress  []d.Progress
		Guardians []Guardian
		Staff     map[value.ID]string
		Me        value.ID
		Today     value.Date
	}
)

// Pupils lists the pupils of the unit with where their plans stand (FR-002). Only pupils with a plan are logged as read.
func (s *Service) Pupils(ctx context.Context) (PlanList, error) {
	me, err := s.School.Caller(ctx, ReadPlan)
	if err != nil {
		return PlanList{}, err
	}
	var plans []d.Plan
	if err := s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) (err error) {
		plans, err = tx.Open(ctx)
		return err
	}); err != nil {
		return PlanList{}, err
	}
	pupils, err := s.School.Pupils(ctx, me.Today)
	if err != nil {
		return PlanList{}, err
	}
	making, used := map[value.ID]*d.Plan{}, map[value.ID]*d.Plan{}
	for i := range plans {
		if p := &plans[i]; p.State == d.Agreed {
			used[p.Student] = p
		} else {
			making[p.Student] = p
		}
	}
	out := PlanList{Today: me.Today, Items: make([]PupilPlans, len(pupils))}
	var seen []value.ID
	for i, p := range pupils {
		out.Items[i] = PupilPlans{Pupil: p, Making: making[p.ID], Used: used[p.ID]}
		if out.Items[i].Making != nil || out.Items[i].Used != nil {
			seen = append(seen, p.ID)
		}
	}
	return out, s.School.Seen(ctx, "listPlanPupils", seen)
}

// Plans opens every plan of a pupil with its progress and the guardians who may agree.
func (s *Service) Plans(ctx context.Context, student value.ID) (StudentPlans, error) {
	me, err := s.School.Caller(ctx, ReadPlan)
	if err != nil {
		return StudentPlans{}, err
	}
	out := StudentPlans{Today: me.Today, Me: me.Staff}
	if err := s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) (err error) {
		if out.Plans, err = tx.PlansOf(ctx, student); err != nil {
			return err
		}
		out.Progress, err = tx.ProgressOf(ctx, idsOf(out.Plans))
		return err
	}); err != nil {
		return out, err
	}
	if out.Student, err = s.School.Student(ctx, student); err != nil {
		return out, err
	}
	if out.Guardians, err = s.School.Guardians(ctx, student, me.Today); err != nil {
		return out, err
	}
	var staff []value.ID
	for _, p := range out.Progress {
		if p.Staff != nil && !slices.Contains(staff, *p.Staff) {
			staff = append(staff, *p.Staff)
		}
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getStudentPlans", []value.ID{student})
}

func idsOf(plans []d.Plan) []value.ID {
	out := make([]value.ID, len(plans))
	for i, p := range plans {
		out[i] = p.ID
	}
	return out
}

// SaveDraft writes a new draft at version 0, or changes the one at that version (FR-003).
func (s *Service) SaveDraft(ctx context.Context, student value.ID, plan *value.ID, version int32, c d.Content) error {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return err
	}
	if (plan == nil) != (version == 0) {
		return d.ErrMovedOn
	}
	if c, err = c.Clean(me.Today); err != nil {
		return err
	}
	return s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		if version == 0 {
			// A pupil of another unit gets no plan. A known one was checked when the draft began.
			if _, err := s.School.Student(ctx, student); err != nil {
				return err
			}
			if err := tx.AddDraft(ctx, d.Plan{ID: value.NewID(), Student: student, Content: c}, me.Account, me.At); err != nil {
				return err
			}
		} else if err := tx.SaveDraft(ctx, student, *plan, version, c, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "inclusive.plan.update", Target: "people.student", ID: student})
	})
}

// Share shows the draft the caller read to the guardians (FR-005).
func (s *Service) Share(ctx context.Context, id value.ID, version int32) error {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return err
	}
	return s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		p, err := tx.Plan(ctx, id)
		if err != nil {
			return err
		}
		if p.Version != version {
			return &d.VersionError{Current: p.Version}
		}
		return step(ctx, tx, p, d.Share, Mark{By: me.Account, At: me.At})
	})
}

// Answer is what a guardian said in a talk with the school.
type Answer struct {
	Version  int32
	Guardian value.ID
	Agreed   bool
	Via      string
	Note     string
}

// RecordAnswer writes down the answer of a verified guardian (FR-006).
func (s *Service) RecordAnswer(ctx context.Context, id value.ID, a Answer) error {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return err
	}
	return s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		p, err := tx.Plan(ctx, id)
		if err != nil {
			return err
		}
		if p.Version != a.Version {
			return d.ErrMovedOn
		}
		if err := s.verified(ctx, p.Student, a.Guardian, me.Today); err != nil {
			return err
		}
		if !a.Agreed {
			return step(ctx, tx, p, d.Return, Mark{By: me.Account, At: me.At, Note: a.Note})
		}
		return step(ctx, tx, p, d.Agree, Mark{By: me.Account, At: me.At, Guardian: &a.Guardian, Via: a.Via})
	})
}

func (s *Service) verified(ctx context.Context, student, guardian value.ID, on value.Date) error {
	guardians, err := s.School.Guardians(ctx, student, on)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(guardians, func(g Guardian) bool { return g.ID == guardian && g.Verified }) {
		return d.ErrUnverified
	}
	return nil
}

// End closes a plan with the reason (FR-008).
func (s *Service) End(ctx context.Context, id value.ID, reason string) error {
	me, err := s.School.Caller(ctx, WritePlan)
	if err != nil {
		return err
	}
	return s.Store.AsTeacher(ctx, me.Staff, func(tx PlanSession) error {
		p, err := tx.Plan(ctx, id)
		if err != nil {
			return err
		}
		return step(ctx, tx, p, d.End, Mark{By: me.Account, At: me.At, Note: reason})
	})
}

// step moves the plan if its state allows that. An agreement ends the plan before it.
func step(ctx context.Context, tx PlanSession, p d.Plan, s d.Step, m Mark) (err error) {
	if m.To, err = p.Next(s); err != nil {
		return err
	}
	if s == d.Agree {
		if err := tx.Replace(ctx, p.Student, m.By, m.At); err != nil {
			return err
		}
	}
	if err := tx.Move(ctx, p.ID, m); err != nil {
		return err
	}
	return tx.Record(ctx, stepped(p.ID, s))
}

func stepped(plan value.ID, s d.Step) Change {
	return Change{Action: "inclusive.plan." + string(s), Target: "inclusive.plan", ID: plan}
}
