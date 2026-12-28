package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/meals/internal/domain"
)

type testKitchen struct {
	School
	Store
	Session
	officer, group, pupil value.ID
	auditFails            bool
	reads                 int
}

func (k *testKitchen) Caller(context.Context, string) (Caller, error) {
	return Caller{Staff: k.officer}, nil
}
func (k *testKitchen) Enrolled(context.Context, value.ID, value.Date) ([]Pupil, error) {
	return []Pupil{{ID: k.pupil}}, nil
}
func (k *testKitchen) Seen(_ context.Context, _, target string, _ []value.ID) error {
	if k.auditFails && target == "people.student_biodata" {
		return errors.New("unavailable")
	}
	return nil
}
func (k *testKitchen) Within(_ context.Context, _ bool, fn func(Session) error) error { return fn(k) }
func (k *testKitchen) Current(context.Context, value.ID) (d.MealService, error) {
	return d.MealService{Duty: k.officer, Groups: []d.MealGroup{{Group: k.group}}}, nil
}
func (k *testKitchen) Allergies(context.Context, []value.ID) (map[value.ID]string, error) {
	k.reads++
	return map[value.ID]string{k.pupil: ""}, nil
}

func TestMealAuditRequired(t *testing.T) {
	k := &testKitchen{officer: value.NewID(), group: value.NewID(), pupil: value.NewID()}
	s := Service{Store: k, School: k}
	for _, tc := range []struct {
		wrongClass, noAudit bool
		want, reads         int
	}{{true, false, 0, 0}, {false, true, 0, 1}, {false, false, 1, 2}} {
		group := k.group
		if tc.wrongClass {
			group = value.NewID()
		}
		k.auditFails = tc.noAudit
		out, err := s.Check(t.Context(), value.NewID(), group)
		if (err == nil) != (tc.want > 0) || len(out.Pupils) != tc.want || k.reads != tc.reads {
			t.Fatal("allergy disclosure")
		}
	}
}
