package application_test

import (
	"errors"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/authz"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// AC-017: no one approves, counts or resolves a record they requested,
// recorded or hold, even when they hold both roles; another holder of the
// checker's role may.
func TestNoOneChecksTheirOwnRecord(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	// Subjects are account IDs, as auth sets them.
	p, q, teller, other := value.NewID(), value.NewID(), value.NewID(), value.NewID()
	memberships := &fakeMemberships{access: map[string]application.Access{
		p.String():      member(false, domain.Principal, domain.Treasurer),
		q.String():      member(false, domain.Principal),
		teller.String(): member(false, domain.Teller),
		other.String():  member(false, domain.Teller),
	}}
	az := application.NewAuthorizer(memberships, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, fakeStaff{p.String(): value.NewID(), q.String(): value.NewID(), teller.String(): value.NewID(), other.String(): value.NewID()}, &fakeRoster{}, time.Minute, testClock)

	for _, tc := range []struct {
		name       string
		caller     value.ID
		permission string
		maker      value.ID
		want       error
	}{
		{"correction approved by its requester", p, "finance.correction.approve", p, application.ErrSamePerson},
		{"correction approved by another principal", q, "finance.correction.approve", p, nil},
		{"purpose approved by its proposer", p, "finance.purpose.approve", p, application.ErrSamePerson},
		{"policy approved by its proposer", p, "setting.policy.approve", p, application.ErrSamePerson},
		{"handover counted by its holder", p, "finance.handover.count", p, application.ErrSamePerson},
		{"handover counted by someone else", p, "finance.handover.count", teller, nil},
		{"withdrawal presented by its requester", teller, "finance.withdrawal.approve", teller, application.ErrSamePerson},
		{"withdrawal presented by another teller", other, "finance.withdrawal.approve", teller, nil},
		{"deduction presented by its requester", teller, "finance.deduction.approve", teller, application.ErrSamePerson},
		{"own membership changed", q, "access.membership.update", q, application.ErrSamePerson},
		{"own account deactivated", q, "auth.account.deactivate", q, application.ErrSamePerson},
		// The maker records the request itself: separation is per record and
		// only on the checker's permission (BR-004).
		{"maker creates their own request", teller, "finance.withdrawal.create", teller, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := inUnit(tc.caller.String(), unit, true)
			err := r.Can(ctx, tc.permission, application.Target{Maker: &tc.maker})
			if tc.want == nil && err != nil {
				t.Fatalf("Can = %v, want allowed", err)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("Can = %v, want %v", err, tc.want)
			}
		})
	}
}

// A role that lacks the permission is refused as forbidden before its maker
// is looked at, so a same-person answer never reveals a record to someone
// who could not act on it anyway.
func TestPermissionIsCheckedBeforeTheMaker(t *testing.T) {
	t.Parallel()
	teller := value.NewID()
	memberships := &fakeMemberships{access: map[string]application.Access{
		teller.String(): member(false, domain.Teller),
	}}
	az := application.NewAuthorizer(memberships, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, fakeStaff{}, &fakeRoster{}, time.Minute, testClock)

	err := r.Can(inUnit(teller.String(), value.NewID(), true), "finance.correction.approve", application.Target{Maker: &teller})
	if !errors.Is(err, authz.ErrForbidden) || errors.Is(err, application.ErrSamePerson) {
		t.Fatalf("Can = %v, want forbidden only", err)
	}
}

// A subject that is not an AccountID (an identity-provider user ID, before
// auth sets the account) cannot be compared with the maker, so the maker
// check refuses rather than allows. Checks without a maker still run.
func TestMakerCheckNeedsAnAccountSubject(t *testing.T) {
	t.Parallel()
	unit := value.NewID()
	const providerID = "user_2pQx7Hn4KZ"
	memberships := &fakeMemberships{access: map[string]application.Access{
		providerID: member(false, domain.Principal),
	}}
	az := application.NewAuthorizer(memberships, nil, time.Minute, testClock, false)
	r := application.NewRelations(az, fakeStaff{}, &fakeRoster{}, time.Minute, testClock)
	ctx := inUnit(providerID, unit, true)
	maker := value.NewID()

	err := r.Can(ctx, "finance.correction.approve", application.Target{Maker: &maker})
	if !errors.Is(err, application.ErrSubjectNotAccount) {
		t.Fatalf("Can with a provider subject = %v, want ErrSubjectNotAccount", err)
	}
	if err := r.Can(ctx, "finance.correction.approve", application.Target{}); err != nil {
		t.Fatalf("Can without a maker = %v, want allowed", err)
	}
}
