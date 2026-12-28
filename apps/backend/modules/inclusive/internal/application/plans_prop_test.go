package application

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/inclusive/internal/domain"
)

var monday = time.Date(2027, 2, 8, 3, 0, 0, 0, time.UTC)

// AC-003: whatever the staff do, a pupil has one plan in the making and one in use at most, every plan in use was agreed
// to by a verified guardian, and an ended plan stays ended.
func TestAPlanIsUsedOnlyAfterAVerifiedGuardianAgreed(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		pupil, verified, unverified := value.NewID(), value.NewID(), value.NewID()
		store := &memoryPlans{}
		s := Service{School: fakeSchool{guardians: []Guardian{{ID: verified, Verified: true}, {ID: unverified}}}, Store: store}
		ended := map[value.ID]bool{}
		for range rapid.IntRange(1, 30).Draw(t, "steps") {
			var target d.Plan
			if len(store.plans) > 0 {
				target = rapid.SampledFrom(store.plans).Draw(t, "plan")
			}
			var err error
			switch rapid.SampledFrom([]string{"begin", "change", "share", "answer", "end"}).Draw(t, "step") {
			case "begin":
				err = s.SaveDraft(t.Context(), pupil, nil, 0, written(rapid.Bool().Draw(t, "whole")))
			case "change":
				err = s.SaveDraft(t.Context(), pupil, &target.ID, target.Version, written(true))
			case "share":
				err = s.Share(t.Context(), target.ID, target.Version)
			case "answer":
				who := rapid.SampledFrom([]value.ID{verified, unverified, value.NewID()}).Draw(t, "who")
				err = s.RecordAnswer(t.Context(), target.ID, Answer{Version: target.Version, Guardian: who, Agreed: rapid.Bool().Draw(t, "agreed"), Via: d.ViaPhone})
				if err == nil && who != verified {
					t.Fatal("somebody without authority answered")
				}
			case "end":
				err = s.End(t.Context(), target.ID, "Pindah sekolah")
			}
			if !expected(err) {
				t.Fatal(err)
			}
			making, used := 0, 0
			for _, p := range store.plans {
				if ended[p.ID] && p.State != d.Ended {
					t.Fatalf("an ended plan is %s", p.State)
				}
				switch p.State {
				case d.Agreed:
					used++
					if p.Guardian == nil || *p.Guardian != verified {
						t.Fatal("a plan is in use without a verified guardian")
					}
				case d.Ended:
					ended[p.ID] = true
				default:
					making++
				}
			}
			if making > 1 || used > 1 {
				t.Fatalf("%d plans in the making, %d in use", making, used)
			}
		}
	})
}

func expected(err error) bool {
	version, refused := errors.AsType[*d.VersionError](err)
	return err == nil || refused && version != nil || slices.ContainsFunc([]error{d.ErrNotFound, d.ErrIncomplete, d.ErrMovedOn, d.ErrUnverified}, func(e error) bool { return errors.Is(err, e) })
}

func written(whole bool) d.Content {
	today := value.DayOf(monday)
	c := d.Content{AssessedOn: today, Begins: today, Review: today.AddDays(100), Goals: []d.Goal{{Aim: "Membaca satu paragraf"}}}
	if whole {
		c.Strengths, c.Needs = "Lancar berhitung", "Waktu membaca"
		c.Accommodations = []d.Accommodation{{Kind: "time", Detail: "Tambah 15 menit"}}
	}
	return c
}

type fakeSchool struct {
	School
	guardians []Guardian
}

func (f fakeSchool) Caller(context.Context, string) (Caller, error) {
	return Caller{Account: value.NewID(), Staff: value.NewID(), At: monday, Today: value.DayOf(monday)}, nil
}

func (f fakeSchool) Student(_ context.Context, id value.ID) (Named, error) {
	return Named{ID: id}, nil
}

func (f fakeSchool) Guardians(context.Context, value.ID, value.Date) ([]Guardian, error) {
	return f.guardians, nil
}

// memoryPlans keeps plans the way the table does: one draft or shared plan per pupil.
type memoryPlans struct {
	Store
	PlanSession
	plans []d.Plan
}

func (m *memoryPlans) AsTeacher(_ context.Context, _ value.ID, fn func(PlanSession) error) error {
	before := slices.Clone(m.plans)
	err := fn(m)
	if err != nil {
		m.plans = before
	}
	return err
}

func (m *memoryPlans) Record(context.Context, Change) error { return nil }

func (m *memoryPlans) find(match func(d.Plan) bool) *d.Plan {
	if i := slices.IndexFunc(m.plans, match); i >= 0 {
		return &m.plans[i]
	}
	return nil
}

func (m *memoryPlans) Plan(_ context.Context, id value.ID) (d.Plan, error) {
	if p := m.find(func(p d.Plan) bool { return p.ID == id }); p != nil {
		return *p, nil
	}
	return d.Plan{}, d.ErrNotFound
}

func (m *memoryPlans) AddDraft(_ context.Context, p d.Plan, _ value.ID, _ time.Time) error {
	if there := m.find(func(p d.Plan) bool { return p.State == d.Draft || p.State == d.Shared }); there != nil {
		return &d.VersionError{Current: there.Version}
	}
	p.State, p.Version = d.Draft, 1
	m.plans = append(m.plans, p)
	return nil
}

func (m *memoryPlans) SaveDraft(_ context.Context, _, id value.ID, version int32, c d.Content, _ value.ID, _ time.Time) error {
	p := m.find(func(p d.Plan) bool { return p.ID == id && p.State == d.Draft && p.Version == version })
	if p == nil {
		return &d.VersionError{}
	}
	p.Content, p.Version = c, version+1
	return nil
}

func (m *memoryPlans) Move(_ context.Context, id value.ID, to Mark) error {
	p := m.find(func(p d.Plan) bool { return p.ID == id })
	p.State, p.Version, p.Guardian = to.To, p.Version+1, to.Guardian
	return nil
}

func (m *memoryPlans) Replace(context.Context, value.ID, value.ID, time.Time) error {
	if p := m.find(func(p d.Plan) bool { return p.State == d.Agreed }); p != nil {
		p.State = d.Ended
	}
	return nil
}
