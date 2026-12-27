package application

import (
	"context"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

// Policy reads the school's rules.
func (s *Service) Policy(ctx context.Context) (d.Policy, error) {
	if _, err := s.School.Caller(ctx, readPolicy); err != nil {
		return d.Policy{}, err
	}
	var out d.Policy
	err := s.Store.Conduct(ctx, false, func(tx Conduct) (e error) {
		out, e = tx.Policy(ctx, false)
		return e
	})
	return out, err
}

// SavePolicy replaces the rules. Reports keep the rule they were written with.
func (s *Service) SavePolicy(ctx context.Context, version int32, p d.Policy) (d.Policy, error) {
	me, err := s.writer(ctx, readPolicy)
	if err != nil {
		return p, err
	}
	if p, err = p.Clean(); err != nil {
		return p, err
	}
	err = s.Store.Conduct(ctx, true, func(tx Conduct) error {
		old, err := tx.Policy(ctx, true)
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		p.Version = old.Version + 1
		if err := tx.SavePolicy(ctx, p); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "affairs.policy.update", Target: "affairs.policy", ID: me.Staff, Fields: map[string]any{"rules": len(p.Rules), "steps": len(p.Steps)}})
	})
	return p, err
}

// Report is an incident with what the caller may do about it.
type Report struct {
	d.Incident
	Pupil       Pupil
	CanEdit     bool // the author, while nobody has concluded it
	CanConclude bool
	CanRefer    bool // to the local working group
}

type ReportPage struct {
	Items []Report
	More  bool
}

// concluder tells which reports the caller may conclude.
func (s *Service) concluder(ctx context.Context) (Person, error) {
	return s.School.Caller(ctx, concludeIncidents)
}

func mayConclude(p Person, i d.Incident) bool {
	return p.Staff != (value.ID{}) && (p.All || i.Open() && p.leads(i.Class))
}

func (s *Service) reports(ctx context.Context, rows []d.Incident) ([]Report, error) {
	me, err := s.concluder(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]value.ID, len(rows))
	for i, r := range rows {
		ids[i] = r.Student
	}
	pupils, err := s.School.PupilsByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Report, len(rows))
	for i, r := range rows {
		out[i] = Report{Incident: r, Pupil: pupils[r.Student], CanEdit: r.Open() && r.RecordedBy == me.Staff, CanConclude: mayConclude(me, r), CanRefer: me.All && mayConclude(me, r)}
	}
	return out, s.School.Seen(ctx, "listConductReports", "people.student", ids)
}

// Incidents lists the reports the caller may read, newest first.
func (s *Service) Incidents(ctx context.Context, f IncidentFilter) (ReportPage, error) {
	me, err := s.School.Caller(ctx, readIncidents)
	if err != nil {
		return ReportPage{}, err
	}
	limit := f.Limit
	f.Reader, f.Limit = me, limit+1
	var rows []d.Incident
	if err := s.Store.Conduct(ctx, false, func(tx Conduct) (e error) {
		rows, e = tx.Incidents(ctx, f)
		return e
	}); err != nil {
		return ReportPage{}, err
	}
	out := ReportPage{More: len(rows) > limit}
	out.Items, err = s.reports(ctx, rows[:min(limit, len(rows))])
	return out, err
}

// IncidentForm is what a teacher types.
type IncidentForm struct {
	Student, Rule value.ID
	HappenedOn    value.Date
	Note          string
}

// placed fills in the class and school year of the day, and refuses a day the pupil was in no class.
func (s *Service) placed(ctx context.Context, me Person, f IncidentForm) (d.Incident, error) {
	i := d.Incident{Student: f.Student, HappenedOn: f.HappenedOn, Note: strings.TrimSpace(f.Note)}
	if i.Note == "" {
		return i, &d.FieldError{Field: "body.note", Message: "Isi yang terjadi"}
	}
	if f.HappenedOn.After(me.Today) {
		return i, &d.FieldError{Field: "body.happenedOn", Message: "Tanggal belum terjadi"}
	}
	term, err := s.School.TermOn(ctx, f.HappenedOn)
	if err != nil {
		return i, err
	}
	if term.SchoolYear == (value.ID{}) {
		return i, &d.FieldError{Field: "body.happenedOn", Message: "Tanggal di luar semester"}
	}
	classes, err := s.School.Placements(ctx, f.HappenedOn)
	if err != nil {
		return i, err
	}
	class, ok := classes[f.Student]
	if !ok {
		return i, &d.FieldError{Field: "body.studentId", Message: "Murid tidak punya rombel pada tanggal itu"}
	}
	i.Class, i.ClassName, i.SchoolYear = class.ID, class.Name, term.SchoolYear
	return i, nil
}

func (s *Service) one(ctx context.Context, i d.Incident) (Report, error) {
	out, err := s.reports(ctx, []d.Incident{i})
	if err != nil {
		return Report{}, err
	}
	return out[0], nil
}

// AddIncident reports a breach by any pupil of the unit.
func (s *Service) AddIncident(ctx context.Context, key string, f IncidentForm) (Report, bool, error) {
	me, err := s.writer(ctx, createIncidents)
	if err != nil {
		return Report{}, false, err
	}
	next, err := s.placed(ctx, me, f)
	if err != nil {
		return Report{}, false, err
	}
	next.ID, next.RecordedBy, next.CreatedAt, next.Version = value.NewID(), me.Staff, me.At, 1
	replay := false
	err = s.Store.Conduct(ctx, true, func(tx Conduct) error {
		if next.Rule, err = rule(ctx, tx, f.Rule); err != nil {
			return err
		}
		id, added, err := tx.AddIncident(ctx, next, key)
		if err != nil {
			return err
		}
		if added {
			return tx.Record(ctx, Change{Action: "affairs.incident.create", Target: "affairs.incident", ID: id, Fields: map[string]any{"happenedOn": next.HappenedOn.String()}})
		}
		replay = true
		first, err := tx.Incident(ctx, id)
		if err == nil && first.Version == 1 && (first.Student != next.Student || first.HappenedOn != next.HappenedOn) {
			err = d.ErrKeyReused
		}
		next = first
		return err
	})
	if err != nil {
		return Report{}, false, err
	}
	out, err := s.one(ctx, next)
	return out, replay, err
}

func rule(ctx context.Context, tx Conduct, id value.ID) (d.Rule, error) {
	policy, err := tx.Policy(ctx, false)
	if err != nil {
		return d.Rule{}, err
	}
	found, ok := policy.Rule(id)
	if !ok {
		return d.Rule{}, d.ErrRule
	}
	return found, nil
}

// change runs one write on a report at the version the caller read.
func (s *Service) change(ctx context.Context, id value.ID, version int32, action string, fn func(tx Conduct, i *d.Incident) (map[string]any, error)) (Report, error) {
	var out d.Incident
	err := s.Store.Conduct(ctx, true, func(tx Conduct) error {
		row, err := tx.Incident(ctx, id)
		if err != nil {
			return err
		}
		fields, err := fn(tx, &row)
		if err != nil {
			return err
		}
		if row.Version != version {
			return &d.VersionError{Current: row.Version}
		}
		row.Version++
		if err := tx.SaveIncident(ctx, row); err != nil {
			return err
		}
		out = row
		return tx.Record(ctx, Change{Action: action, Target: "affairs.incident", ID: id, Fields: fields})
	})
	if err != nil {
		return Report{}, err
	}
	return s.one(ctx, out)
}

// SaveIncident corrects the caller's own report while nobody has concluded it.
func (s *Service) SaveIncident(ctx context.Context, id value.ID, version int32, f IncidentForm) (Report, error) {
	me, err := s.writer(ctx, createIncidents)
	if err != nil {
		return Report{}, err
	}
	next, err := s.placed(ctx, me, f)
	if err != nil {
		return Report{}, err
	}
	return s.change(ctx, id, version, "affairs.incident.update", func(tx Conduct, i *d.Incident) (map[string]any, error) {
		if i.RecordedBy != me.Staff {
			return nil, d.ErrNotFound
		}
		if !i.Open() {
			return nil, d.ErrConcluded
		}
		// A rule that has left the school's list stays on the report that named it.
		if f.Rule != i.Rule.ID {
			if i.Rule, err = rule(ctx, tx, f.Rule); err != nil {
				return nil, err
			}
		}
		i.Student, i.Class, i.ClassName, i.SchoolYear, i.HappenedOn, i.Note = next.Student, next.Class, next.ClassName, next.SchoolYear, next.HappenedOn, next.Note
		return map[string]any{"happenedOn": i.HappenedOn.String()}, nil
	})
}

// Conclude settles a report of a class the caller leads, or any report for a principal.
func (s *Service) Conclude(ctx context.Context, id value.ID, version int32, outcome, guidance string) (Report, error) {
	me, err := s.writer(ctx, concludeIncidents)
	if err != nil {
		return Report{}, err
	}
	return s.change(ctx, id, version, "affairs.incident.conclude", func(_ Conduct, i *d.Incident) (map[string]any, error) {
		if !me.All && !me.leads(i.Class) {
			return nil, d.ErrNotFound
		}
		*i, err = i.Conclude(outcome, guidance, me.Staff, me.At, me.All)
		return map[string]any{"outcome": outcome}, err
	})
}

// Record is one pupil's conduct and achievements.
type Record struct {
	Pupil        Pupil
	Class        Class
	Points       int32
	Step         *d.Step
	Reports      []Report
	Achievements []d.Achievement
}

const mostRecords = 200

// PupilRecord opens a pupil's record for a principal, a counsellor or the pupil's homeroom teacher.
func (s *Service) PupilRecord(ctx context.Context, student value.ID) (Record, error) {
	me, err := s.School.Caller(ctx, readIncidents)
	if err != nil {
		return Record{}, err
	}
	placed, err := s.School.Placements(ctx, me.Today)
	if err != nil {
		return Record{}, err
	}
	out := Record{Class: placed[student]}
	if !me.opens(out.Class.ID) {
		return out, d.ErrNotFound
	}
	pupils, err := s.School.PupilsByID(ctx, []value.ID{student})
	if err != nil {
		return out, err
	}
	var ok bool
	if out.Pupil, ok = pupils[student]; !ok {
		return out, d.ErrNotFound
	}
	term, err := s.School.TermOn(ctx, me.Today)
	if err != nil {
		return out, err
	}
	// The whole record, without what turned out to be unfounded: that is how a counsellor reads.
	reader := Person{Counsellor: true}
	var rows []d.Incident
	if err := s.Store.Conduct(ctx, false, func(tx Conduct) error {
		if rows, err = tx.Incidents(ctx, IncidentFilter{Reader: reader, Student: student, Limit: mostRecords}); err != nil {
			return err
		}
		policy, err := tx.Policy(ctx, false)
		if err != nil {
			return err
		}
		out.Points = d.Points(rows, term.SchoolYear)
		if step, ok := policy.StepAt(out.Points); ok {
			out.Step = &step
		}
		out.Achievements, err = tx.AchievementsOf(ctx, student)
		return err
	}); err != nil {
		return out, err
	}
	out.Reports, err = s.reports(ctx, rows)
	return out, err
}
