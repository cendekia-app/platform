package domain

import "testing"

func TestFeePermissions(t *testing.T) {
	for _, g := range matrix {
		if g.Spec != "0019" {
			continue
		}
		for _, role := range []Role{Operator, HomeroomTeacher, FoundationBoard, ConsoleStaff, Guardian} {
			if Holds(role, g.Permission) != CellNone {
				t.Fatalf("%s holds %s", role, g.Permission)
			}
		}
	}
	for _, tc := range []struct {
		role       Role
		permission string
		allowed    bool
	}{
		{Teller, "finance.fee_payment.record", true}, {Teller, "finance.fee_plan.create", false},
		{Treasurer, "finance.fee_opening_arrear.propose", true}, {Treasurer, "finance.fee_relief.decide", false},
		{Principal, "finance.fee_plan.publish", true}, {Principal, "finance.fee_bill_run.issue", false},
	} {
		if (Holds(tc.role, tc.permission) != CellNone) != tc.allowed {
			t.Errorf("%s %s", tc.role, tc.permission)
		}
	}
}
