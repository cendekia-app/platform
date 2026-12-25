package domain_test

import (
	"testing"

	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// ownerChecked are the own cells whose relation is the record's maker, checked
// by the module that owns the record (FR-024), not by access.
var ownerChecked = map[string]bool{
	"importer.export.read":       true, // own exports
	"finance.withdrawal.cancel":  true, // teller: own request
	"notify.notification.read":   true, // own items
	"notify.notification.update": true,
}

// TestEveryOwnCellHasARelation fails when a Pilot own cell gets no relation,
// so a new row in the matrix cannot quietly allow every record.
func TestEveryOwnCellHasARelation(t *testing.T) {
	t.Parallel()
	for _, r := range domain.LoginRoles() {
		for _, g := range domain.Permissions(r) {
			if g.Cell(r) != domain.CellOwn {
				continue
			}
			rel := domain.RelationOf(r, g.Permission)
			if g.Note == "class" && rel != domain.RelationClass {
				t.Errorf("%s as %s: noted as limited to the class, but relation %s", g.Permission, r, rel)
			}
			if g.Release != "" {
				continue
			}
			if got, want := rel == domain.RelationNone, ownerChecked[g.Permission]; got != want {
				t.Errorf("%s as %s: relation %s, owner checked %v", g.Permission, r, rel, want)
			}
		}
	}
}

func TestRelationOf(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		role       domain.Role
		permission string
		want       domain.Relation
	}{
		{domain.HomeroomTeacher, "people.student.read", domain.RelationClass},
		{domain.Treasurer, "people.student.read", domain.RelationNone}, // Y, not own
		{domain.Teller, "finance.deposit.read", domain.RelationCustody},
		{domain.HomeroomTeacher, "finance.deposit.read", domain.RelationClass},
		{domain.Teller, "finance.handover.correct", domain.RelationCustody},
		{domain.Operator, "finance.handover.read", domain.RelationNone}, // —
	} {
		if got := domain.RelationOf(tc.role, tc.permission); got != tc.want {
			t.Errorf("%s %s = %s, want %s", tc.role, tc.permission, got, tc.want)
		}
	}
	if domain.RelationClass.String() != "class" || domain.RelationCustody.String() != "custody" ||
		domain.RelationNone.String() != "none" {
		t.Error("relation names differ from getMyAccess")
	}
}

func TestGuardianResetRoles(t *testing.T) {
	for _, role := range domain.LoginRoles() {
		want := domain.CellNone
		if role == domain.Operator || role == domain.Principal {
			want = domain.CellAll
		}
		if got := domain.Holds(role, "people.guardian.reset_pin"); got != want {
			t.Errorf("%s got %v, want %v", role, got, want)
		}
	}
}
