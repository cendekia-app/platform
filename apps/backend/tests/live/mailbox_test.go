//go:build e2e

package live

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"sync"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

// invitedRoles sign in with an address of their own and no account yet: a school has to invite them, or they ask to
// join with one.
var invitedRoles = []string{"guardian", "second_guardian", "pay_guardian", "pay_second_guardian", "student", "second_student", "applicant", "second_applicant", "tk_guardian", "tk_second_guardian", "mi_guardian", "mi_second_guardian", "mi_student", "mi_second_student", "mdt_guardian", "mdt_second_guardian", "psn_guardian", "psn_second_guardian", "ink_guardian", "ink_second_guardian", "lkp_guardian", "lkp_second_guardian", "ktn_guardian", "ktn_second_guardian", "ride_ktn_guardian", "ride_ktn_second_guardian", "kop_guardian", "kop_second_guardian", "lkp_student", "lkp_second_student", "smk_guardian", "smk_second_guardian", "smk_student", "smk_second_student", "spk_guardian", "spk_second_guardian", "gate_guardian", "gate_second_guardian"}

const mailboxPath = "/_live/invitation"

// mailbox plays Clerk's part in an invitation: it keeps the link a person would receive and knows whose address each
// signed-in guardian or student verified, and it closes and opens sign-ins. Everything else stays with the wrapped provider.
type mailbox struct {
	auth.IdentityProvider
	mu     sync.Mutex
	emails map[string]string // by signed-in user
	links  map[string]string // the newest link by address, without its origin
}

func newMailbox(rest auth.IdentityProvider) *mailbox {
	return &mailbox{IdentityProvider: rest, emails: map[string]string{}, links: map[string]string{}}
}

func (m *mailbox) CreateInvitation(_ context.Context, email, link string, _ int) (auth.ClerkInvitation, error) {
	u, err := url.Parse(link)
	if err != nil {
		return auth.ClerkInvitation{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.links[email] = u.Path + "#" + u.EscapedFragment()
	return auth.ClerkInvitation{ID: "live", URL: "https://clerk.live-stack.invalid/ticket"}, nil
}

func (m *mailbox) PrimaryVerifiedEmail(ctx context.Context, user string) (string, error) {
	m.mu.Lock()
	email, ok := m.emails[user]
	m.mu.Unlock()
	if !ok {
		return m.IdentityProvider.PrimaryVerifiedEmail(ctx, user)
	}
	return email, nil
}

// HasSecondFactor says no for everyone: nobody here enrolled one, and the account list asks.
func (*mailbox) HasSecondFactor(context.Context, string) (bool, error) { return false, nil }

// Clerk accepts closing and opening a sign-in. The tokens it signed before stay valid here, so what refuses a closed
// account in a journey is Cendekia itself.
func (*mailbox) BanUser(context.Context, string) error        { return nil }
func (*mailbox) UnbanUser(context.Context, string) error      { return nil }
func (*mailbox) RevokeSessions(context.Context, string) error { return nil }

// open answers a browser with the newest link sent to ?email=.
func (m *mailbox) open(w http.ResponseWriter, r *http.Request) {
	m.mu.Lock()
	link, ok := m.links[r.URL.Query().Get("email")]
	m.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"link": link})
}

// invitedSignIns lets guardians and students sign in with a verified address. They have no account until a school invites them.
func (s seeder) invitedSignIns(out school) {
	for _, role := range invitedRoles {
		user := value.NewID()
		out.accounts[role] = user
		s.idp.mail.emails[user.String()] = role + "@example.test"
	}
}
