package application

import (
	"context"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// StepBook keeps the sessions of the steps of a wave, who sits in them and what was recorded (0059/FR-016, FR-018).
type StepBook interface {
	// Sittings lists sessions by day, without a limit on what the filter leaves out.
	Sittings(ctx context.Context, f SittingFilter) ([]d.Sitting, error)
	AddSitting(ctx context.Context, s d.Sitting, account value.ID, key, hash string) error
	SaveSitting(ctx context.Context, s d.Sitting) error
	// RemoveSitting deletes a session nobody sits in, or returns ErrSessionUsed.
	RemoveSitting(ctx context.Context, id value.ID) error
	// Placed lists who sits in the sessions, with the live result of that step.
	Placed(ctx context.Context, sittings []value.ID) ([]Placed, error)
	// Seat moves a child to a session of a step, or out of it when to is nil. A full session answers ErrSessionFull.
	Seat(ctx context.Context, application value.ID, step d.StepKind, to *value.ID) error
	AddResult(ctx context.Context, r d.Result) error
	VoidResult(ctx context.Context, id value.ID, by d.Person) error
	// SaveProgress keeps the settled steps and the score they make, under the next version.
	SaveProgress(ctx context.Context, a d.Application) error
}

// SittingFilter leaves a zero field out.
type SittingFilter struct {
	Intake, ID, Examiner value.ID
	From                 value.Date
}

// Placed is one child in one session.
type Placed struct {
	Sitting, Application value.ID
	Number               int32
	Name                 string
	Result               *d.Result
}

// Held is one session with the wave it belongs to and the children in it.
type Held struct {
	d.Sitting
	Wave     d.Intake
	Children []Placed
}

// Unplaced are the registered children who still need a session of a step.
type Unplaced struct {
	Step     d.StepKind
	Children []Placed
}

// sittingKind names sessions in the audit trail.
const sittingKind = "admission.session"

// Sessions lists the sessions of a wave with their children, and who has none yet.
func (s *Service) Sessions(ctx context.Context, intake value.ID) ([]Held, []Unplaced, error) {
	if _, err := s.School.Caller(ctx); err != nil {
		return nil, nil, err
	}
	var held []Held
	var left []Unplaced
	var seen []value.ID
	err := s.Store.Within(ctx, false, func(q Session) error {
		i, err := one(q.Intakes(ctx, intake, s.today()))
		if err != nil {
			return err
		}
		if held, err = s.held(ctx, q, SittingFilter{Intake: intake}); err != nil {
			return err
		}
		all, err := s.all(ctx, q, intake)
		if err != nil {
			return err
		}
		for _, step := range i.Steps {
			row := Unplaced{Step: step.Kind}
			for _, a := range all {
				if a.Free(step.Kind) == nil && !sits(held, step.Kind, a.ID) {
					row.Children = append(row.Children, Placed{Application: a.ID, Number: a.Number, Name: a.Child.Name})
				}
			}
			left = append(left, row)
		}
		seen = ids(all)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return held, left, s.School.Seen(ctx, "listSessions", applicationKind, seen)
}

// sits reports whether a child has a session of a step still to come or behind it. One who did not come needs another.
func sits(held []Held, step d.StepKind, application value.ID) bool {
	return slices.ContainsFunc(held, func(h Held) bool {
		return h.Step == step && slices.ContainsFunc(h.Children, func(p Placed) bool {
			return p.Application == application && (p.Result == nil || p.Result.Settles())
		})
	})
}

// recentDays is how long an examiner still finds a past session, to record what is missing.
const recentDays = 30

// MySessions lists the sessions the caller holds. It is all a teacher sees of an intake.
func (s *Service) MySessions(ctx context.Context) ([]Held, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return nil, err
	}
	var held []Held
	if err := s.Store.Within(ctx, false, func(q Session) error {
		held, err = s.held(ctx, q, SittingFilter{Examiner: by.Staff, From: s.today().AddDays(-recentDays)})
		return err
	}); err != nil {
		return nil, err
	}
	seen := []value.ID{}
	for _, h := range held {
		for _, p := range h.Children {
			seen = append(seen, p.Application)
		}
	}
	return held, s.School.Seen(ctx, "listMySessions", applicationKind, d.Once(seen))
}

func (s *Service) held(ctx context.Context, q Session, f SittingFilter) ([]Held, error) {
	rows, err := q.Sittings(ctx, f)
	if err != nil {
		return nil, err
	}
	sittings := make([]value.ID, len(rows))
	for n, x := range rows {
		sittings[n] = x.ID
	}
	placed, err := q.Placed(ctx, sittings)
	if err != nil {
		return nil, err
	}
	waves := map[value.ID]d.Intake{}
	out := make([]Held, len(rows))
	for n, x := range rows {
		i, known := waves[x.Intake]
		if !known {
			if i, err = one(q.Intakes(ctx, x.Intake, s.today())); err != nil {
				return nil, err
			}
			waves[x.Intake] = i
		}
		out[n] = Held{Sitting: x, Wave: i}
		for _, p := range placed {
			if p.Sitting == x.ID {
				out[n].Children = append(out[n].Children, p)
			}
		}
	}
	return out, nil
}

// CreateSession plans one session of a step (0059/FR-016).
func (s *Service) CreateSession(ctx context.Context, x d.Sitting, key string) (Held, bool, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return Held{}, false, err
	}
	hash, err := fingerprint(x)
	if err != nil {
		return Held{}, false, err
	}
	x.ID, x.Version = value.NewID(), 1
	replayed := false
	var out Held
	err = s.Store.Within(ctx, true, func(q Session) error {
		found, err := q.Replay(ctx, "session", by.Account, key, hash)
		if err != nil {
			return err
		}
		if found != nil {
			replayed = true
			out, err = s.oneHeld(ctx, q, *found)
			return err
		}
		i, err := q.Hold(ctx, x.Intake, s.today())
		if err != nil {
			return err
		}
		if err := s.checkSitting(ctx, &x, i); err != nil {
			return err
		}
		if err := q.AddSitting(ctx, x, by.Account, key, hash); err != nil {
			return err
		}
		if out, err = s.oneHeld(ctx, q, x.ID); err != nil {
			return err
		}
		return q.Record(ctx, sittingChange("create", x))
	})
	return out, replayed, err
}

func (s *Service) checkSitting(ctx context.Context, x *d.Sitting, i d.Intake) error {
	if err := x.Check(i); err != nil || x.Examiner == nil {
		return err
	}
	return s.School.Examines(ctx, *x.Examiner)
}

func sittingChange(what string, x d.Sitting) Change {
	return Change{Action: "admission.session." + what, Target: sittingKind, ID: x.ID, Fields: map[string]any{"step": x.Step, "day": x.Day, "room": x.Room}}
}

func (s *Service) oneHeld(ctx context.Context, q Session, id value.ID) (Held, error) {
	rows, err := s.held(ctx, q, SittingFilter{ID: id})
	if err != nil {
		return Held{}, err
	}
	if len(rows) == 0 {
		return Held{}, d.ErrNotFound
	}
	return rows[0], nil
}

// session changes one session under the lock of its wave.
func (s *Service) session(ctx context.Context, id value.ID, version int32, fn func(q Session, h Held, by d.Person) error) (Held, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return Held{}, err
	}
	var h Held
	err = s.Store.Within(ctx, true, func(q Session) error {
		if h, err = s.oneHeld(ctx, q, id); err != nil {
			return err
		}
		if _, err = q.Hold(ctx, h.Intake, s.today()); err != nil {
			return err
		}
		if h, err = s.oneHeld(ctx, q, id); err != nil {
			return err
		}
		if h.Version != version {
			return &d.VersionError{Current: h.Version}
		}
		return fn(q, h, by)
	})
	return h, err
}

// UpdateSession moves a session or changes its room. Its step and its children stay.
func (s *Service) UpdateSession(ctx context.Context, id value.ID, version int32, x d.Sitting) (Held, error) {
	var out Held
	_, err := s.session(ctx, id, version, func(q Session, h Held, _ d.Person) error {
		x.ID, x.Intake, x.Step, x.Taken = id, h.Intake, h.Step, h.Taken
		if err := s.checkSitting(ctx, &x, h.Wave); err != nil {
			return err
		}
		if err := q.SaveSitting(ctx, x); err != nil {
			return err
		}
		var err error
		if out, err = s.oneHeld(ctx, q, id); err != nil {
			return err
		}
		return q.Record(ctx, sittingChange("update", x))
	})
	return out, err
}

// DeleteSession removes a session nobody sits in.
func (s *Service) DeleteSession(ctx context.Context, id value.ID, version int32) error {
	_, err := s.session(ctx, id, version, func(q Session, h Held, _ d.Person) error {
		if err := q.RemoveSitting(ctx, id); err != nil {
			return err
		}
		return q.Record(ctx, sittingChange("delete", h.Sitting))
	})
	return err
}

// Place replaces the children of a session. One who sat in another session of the step moves (BR-007).
func (s *Service) Place(ctx context.Context, id value.ID, version int32, children []value.ID) (Held, error) {
	var out Held
	_, err := s.session(ctx, id, version, func(q Session, h Held, by d.Person) error {
		children = d.Once(children)
		if len(children) > int(h.Room) {
			return d.ErrSessionFull
		}
		for _, p := range h.Children {
			if slices.Contains(children, p.Application) {
				continue
			}
			if p.Result != nil && p.Result.Settles() {
				return d.ErrHasResult
			}
			if err := q.Seat(ctx, p.Application, h.Step, nil); err != nil {
				return err
			}
		}
		for _, child := range children {
			if slices.ContainsFunc(h.Children, func(p Placed) bool { return p.Application == child }) {
				continue
			}
			if err := place(ctx, q, h, child, by); err != nil {
				return err
			}
		}
		var err error
		if out, err = s.oneHeld(ctx, q, id); err != nil {
			return err
		}
		change := sittingChange("place", h.Sitting)
		change.Fields["children"] = len(children)
		return q.Record(ctx, change)
	})
	return out, err
}

func place(ctx context.Context, q Session, h Held, child value.ID, by d.Person) error {
	a, err := q.Application(ctx, child)
	if err != nil {
		return err
	}
	if a.Intake != h.Intake {
		return d.ErrNotFound
	}
	if err := a.Free(h.Step); err != nil {
		return err
	}
	// The child did not come the last time. The new day replaces that.
	if r := a.Result(h.Step); r != nil {
		if err := q.VoidResult(ctx, r.ID, by); err != nil {
			return err
		}
	}
	return q.Seat(ctx, child, h.Step, &h.ID)
}

// Record writes the result of a step (0059/FR-018). Whoever reads every application may do so for each of them, somebody else only for a
// child in a session they hold. replaces names the live result the caller read, so that nobody overwrites one unseen.
func (s *Service) Record(ctx context.Context, r d.Result, replaces *value.ID) (d.Result, error) {
	by, err := s.School.Caller(ctx)
	if err != nil {
		return r, err
	}
	office, err := s.School.ReadsAll(ctx)
	if err != nil {
		return r, err
	}
	a, _, err := s.editAs(ctx, by, r.Application, anyVersion, func(q Session, i d.Intake, a *d.Application, by d.Person) error {
		if !office && !slices.ContainsFunc(a.Sittings, func(x d.Sitting) bool { return x.Step == r.Step && x.Examiner != nil && *x.Examiner == by.Staff }) {
			return d.ErrNotFound
		}
		old := a.Result(r.Step)
		if old != nil && (replaces == nil || *replaces != old.ID || old.Outcome == d.StepWaived) {
			return d.ErrHasResult
		}
		return settle(ctx, q, i, a, r, by)
	})
	if err != nil {
		return r, err
	}
	if kept := a.Result(r.Step); kept != nil {
		return *kept, nil
	}
	return r, d.ErrNotFound
}

// Waive lets a child skip a step, with a reason.
func (s *Service) Waive(ctx context.Context, id value.ID, version int32, step d.StepKind, reason string) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, i d.Intake, a *d.Application, by d.Person) error {
		if err := a.Free(step); err != nil {
			return err
		}
		return settle(ctx, q, i, a, d.Result{Application: id, Step: step, Outcome: d.StepWaived, Note: reason}, by)
	})
}

// Void takes a result back, so that the step can be planned or recorded again.
func (s *Service) Void(ctx context.Context, id value.ID, version int32, step d.StepKind) (d.Application, d.Intake, error) {
	return s.edit(ctx, id, version, func(q Session, i d.Intake, a *d.Application, by d.Person) error {
		if a.Result(step) == nil {
			return d.ErrNotFound
		}
		return settle(ctx, q, i, a, d.Result{Application: id, Step: step}, by)
	})
}

// settle replaces the live result of a step and works out what that means. A result without an outcome only voids the old one.
func settle(ctx context.Context, q Session, i d.Intake, a *d.Application, r d.Result, by d.Person) error {
	if err := a.Editable(); err != nil {
		return err
	}
	action := "void"
	results := slices.Clone(a.Results)
	if old := a.Result(r.Step); old != nil {
		if err := q.VoidResult(ctx, old.ID, by); err != nil {
			return err
		}
		results = slices.DeleteFunc(results, func(x d.Result) bool { return x.ID == old.ID })
	}
	if r.Outcome != "" {
		action = "record"
		r.ID, r.By = value.NewID(), by
		if err := i.CheckResult(&r); err != nil {
			return err
		}
		if err := q.AddResult(ctx, r); err != nil {
			return err
		}
		results = append(results, r)
	}
	if err := a.Settle(i, results); err != nil {
		return err
	}
	if err := q.SaveProgress(ctx, *a); err != nil {
		return err
	}
	return q.Record(ctx, Change{Action: "admission.step_result." + action, Target: applicationKind, ID: a.ID, Fields: map[string]any{"step": r.Step, "outcome": r.Outcome}})
}

// Choose puts the child of a code in a session the school lets families pick (0059/FR-016).
func (f *Families) Choose(ctx context.Context, code string, step d.StepKind, sitting value.ID) (Own, error) {
	o, err := f.Read(ctx, code)
	if err != nil {
		return o, err
	}
	if o.Application == nil {
		return o, d.ErrSubmission
	}
	if err := f.Office.pick(asApplicant(ctx, o.Portal.Unit), o.Application.ID, step, sitting, f.Office.Clock.Now()); err != nil {
		return o, err
	}
	return f.Read(ctx, code)
}

func (s *Service) pick(ctx context.Context, id value.ID, step d.StepKind, sitting value.ID, now time.Time) error {
	_, _, err := s.editAs(ctx, d.Person{At: now}, id, anyVersion, func(q Session, i d.Intake, a *d.Application, _ d.Person) error {
		rows, err := q.Sittings(ctx, SittingFilter{Intake: i.ID, ID: sitting})
		if err != nil {
			return err
		}
		if len(rows) == 0 || rows[0].Step != step {
			return d.ErrNotFound
		}
		if err := a.Pick(rows[0], now); err != nil {
			return err
		}
		if err := q.Seat(ctx, id, step, &sitting); err != nil {
			return err
		}
		return q.Record(ctx, Change{Action: "admission.session.choose", Target: applicationKind, ID: id, Fields: map[string]any{"step": step}})
	})
	return err
}

// asApplicant lets a family act on its own application under the lock and rules of the office.
func asApplicant(ctx context.Context, unit value.ID) context.Context {
	office := tenancy.With(ctx, tenancy.Scope{Unit: unit, Write: true, Subject: applicant})
	return tenancy.WithActor(office, tenancy.Actor{Kind: tenancy.ActorSystem, Subject: applicant})
}
