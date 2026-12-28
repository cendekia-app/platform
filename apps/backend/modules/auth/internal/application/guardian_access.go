package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth/internal/domain"
)

// GuardianRecords is what auth asks about the guardian in a unit scope.
type GuardianRecords interface {
	// GuardianPIN reports whether the guardian exists in the unit (ErrMissing otherwise) and has a PIN.
	GuardianPIN(ctx context.Context, guardian value.ID) (set bool, err error)
	// CheckPIN verifies the desk PIN and counts a wrong one.
	CheckPIN(ctx context.Context, guardian value.ID, pin string) error
	// VisibleChildren names the children the guardian could see.
	VisibleChildren(ctx context.Context, guardian value.ID) ([]VisibleChild, error)
}

// VisibleChild is a child a guardian may see once linked.
type VisibleChild struct {
	ID   value.ID
	Name string
}

// GuardianAccess lets a school link a guardian to a sign-in (spec 0036).
type GuardianAccess struct {
	PersonAccess
	Records GuardianRecords
}

// GuardianStatus is everything an operator needs to give or end one guardian's access.
type GuardianStatus struct {
	PINSet     bool
	Children   []VisibleChild
	Link       *domain.PersonLink
	Invitation *domain.PersonInvitation
}

// Status reads one guardian's access in the scoped unit.
func (g GuardianAccess) Status(ctx context.Context, guardian value.ID) (GuardianStatus, error) {
	var out GuardianStatus
	var err error
	if out.PINSet, err = g.Records.GuardianPIN(ctx, guardian); err != nil {
		return out, err
	}
	if out.Children, err = g.Records.VisibleChildren(ctx, guardian); err != nil {
		return out, err
	}
	out.Link, out.Invitation, err = g.latest(ctx, guardian)
	return out, err
}

// GuardianAdmission admits a guardian with a desk PIN who may see at least one child.
type GuardianAdmission struct{ Records GuardianRecords }

// Ready implements Admission.
func (g GuardianAdmission) Ready(ctx context.Context, guardian value.ID) error {
	set, err := g.Records.GuardianPIN(ctx, guardian)
	if err != nil {
		return err
	}
	if !set {
		return domain.ErrGuardianPINMissing
	}
	children, err := g.Records.VisibleChildren(ctx, guardian)
	if err != nil {
		return err
	}
	if len(children) == 0 {
		return domain.ErrNoVisibleChild
	}
	return nil
}

// Prove implements Admission with the desk PIN.
func (g GuardianAdmission) Prove(ctx context.Context, inv domain.PersonInvitation, pin string) error {
	return g.Records.CheckPIN(ctx, inv.PersonID, pin)
}
