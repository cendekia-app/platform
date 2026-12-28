package modules

import (
	"context"
	"errors"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/flag"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

const (
	familyPortal = "access.family_portal"
	// mobileView is the consent purpose for a guardian's own view of a child on their device (0025, 0036 FR-005).
	mobileView = "mobile_view"

	studentAccounts = "access.student_accounts"
	// studentAccount is the consent purpose for a student's own sign-in while they are under 18 (0038 FR-005).
	studentAccount = "student_account"
)

// familySource joins the modules that together decide what a guardian may see. A module missing from the application
// leaves access without a source, so no family request passes.
type familySource struct {
	fx.In
	Binder  access.FamilyBinder `optional:"true"`
	Links   auth.FamilyLinks    `optional:"true"`
	People  people.Service      `optional:"true"`
	Births  people.Births       `optional:"true"`
	Consent privacy.Service     `optional:"true"`
	Classes roster.Service      `optional:"true"`
	Names   roster.ClassNames   `optional:"true"`
	Org     org.Service         `optional:"true"`
	Flags   *flag.Store         `optional:"true"`
	Clock   value.Clock         `optional:"true"`
}

func bindFamilies(s familySource) {
	if s.Binder == nil || s.Links == nil || s.People == nil || s.Births == nil || s.Consent == nil || s.Classes == nil || s.Names == nil || s.Org == nil || s.Flags == nil || s.Clock == nil {
		return
	}
	s.Binder.BindFamilies(families{s})
}

// families implements access.FamilySource; the embedded inputs also have a field named Links.
type families struct{ in familySource }

func (f families) Links(ctx context.Context, account value.ID) ([]access.FamilyLink, error) {
	return f.in.Links.FamilyLinks(ctx, account)
}

func (f families) Linked(ctx context.Context, guardians []value.ID) ([]value.ID, error) {
	return f.in.Links.GuardiansLinked(ctx, guardians)
}

func (f families) PortalOn(ctx context.Context, unit value.ID) (bool, error) {
	// A school can withdraw portal access between two requests on the same instance.
	flags, err := f.in.Flags.EffectiveForUnit(ctx, unit, []flag.Definition{{Key: familyPortal}})
	return flags[familyPortal], err
}

// MaySee is one question: consent holds only while it names the authority version in force on an active link.
func (f families) MaySee(ctx context.Context, child, guardian value.ID) (bool, error) {
	return f.in.Consent.HasConsent(ctx, child, guardian, mobileView)
}

func (f families) ClassOf(ctx context.Context, child value.ID) (value.ID, error) {
	class, err := f.in.Classes.ClassGroupOf(ctx, child, value.Today(f.in.Clock))
	if errors.Is(err, roster.ErrNotFound) {
		return value.ID{}, nil
	}
	return class, err
}

func (f families) Children(ctx context.Context, guardian value.ID) ([]access.FamilyChild, error) {
	scope, ok := tenancy.From(ctx)
	if !ok {
		return nil, tenancy.ErrForbidden
	}
	today := value.Today(f.in.Clock)
	guarded, err := f.in.People.ChildrenOf(ctx, guardian, today)
	if err != nil || len(guarded) == 0 {
		return nil, err
	}
	var out []access.FamilyChild
	for _, g := range guarded {
		ok, err := f.MaySee(ctx, g.Student, guardian)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		child, err := f.card(ctx, scope.Unit, g.Student, g.FullName)
		if err != nil {
			return nil, err
		}
		out = append(out, child)
	}
	return out, nil
}

// Card implements access.FamilySource.
func (f families) Card(ctx context.Context, student value.ID) (access.FamilyChild, error) {
	info, err := f.in.People.Student(ctx, student)
	if err != nil {
		return access.FamilyChild{}, err
	}
	return f.card(ctx, info.UnitID, student, info.FullName)
}

func (f families) card(ctx context.Context, unit, student value.ID, name string) (access.FamilyChild, error) {
	school, err := f.in.Org.Unit(ctx, unit)
	if err != nil {
		return access.FamilyChild{}, err
	}
	child := access.FamilyChild{ID: student, Name: name, UnitID: unit, UnitName: school.Name}
	class, err := f.ClassOf(ctx, student)
	if err != nil || class == (value.ID{}) {
		return child, err
	}
	child.ClassName, err = f.in.Names.ClassName(ctx, class)
	return child, err
}

func (f families) StudentsOn(ctx context.Context, unit value.ID) (bool, error) {
	return f.in.Flags.Enabled(ctx, studentAccounts, unit, false)
}

func (f families) Student(ctx context.Context, student value.ID) (access.StudentFacts, error) {
	info, err := f.in.People.Student(ctx, student)
	if errors.Is(err, people.ErrNotFound) {
		return access.StudentFacts{}, access.ErrNoStudent
	}
	if err != nil {
		return access.StudentFacts{}, err
	}
	facts := access.StudentFacts{Active: info.Status == "active", Today: value.Today(f.in.Clock)}
	if facts.Born, err = f.in.Births.BornOn(ctx, student); err != nil {
		return facts, err
	}
	facts.Consented, err = f.consented(ctx, student)
	return facts, err
}

// consented reports whether one guardian agreed to the student's account. HasConsent also asks for their authority.
func (f families) consented(ctx context.Context, student value.ID) (bool, error) {
	guardians, err := f.in.People.GuardiansOf(ctx, student)
	if err != nil {
		return false, err
	}
	for _, g := range guardians {
		if ok, err := f.in.Consent.HasConsent(ctx, student, g.ID, studentAccount); ok || err != nil {
			return ok, err
		}
	}
	return false, nil
}
