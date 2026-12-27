package domain

import "testing"

func TestRolloverPermissions(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		role       Role
		permission string
		allowed    bool
	}{
		{Operator, "roster.rollover.read", true}, {Operator, "roster.rollover.update", true}, {Operator, "roster.rollover.lock", false},
		{Principal, "roster.rollover.read", true}, {Principal, "roster.rollover.lock", true}, {Principal, "roster.rollover.update", false},
		{Operator, "roster.rollover.reconcile", false}, {Operator, "roster.rollover_export.read", false},
	} {
		if (Holds(tc.role, tc.permission) != CellNone) != tc.allowed {
			t.Errorf("%s %s", tc.role, tc.permission)
		}
	}
	for _, g := range matrix {
		if g.Spec != "0028" {
			continue
		}
		for _, role := range []Role{Teller, Treasurer, HomeroomTeacher, FoundationBoard, ConsoleStaff, Guardian} {
			if Holds(role, g.Permission) != CellNone {
				t.Errorf("%s holds %s", role, g.Permission)
			}
		}
	}
}
