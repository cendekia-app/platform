package contracts

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
)

const (
	testInvitation = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a74"
	testStaff      = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a75"
	// testToken is a well-formed invitation token: 43 base64url characters.
	testToken = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
)

// implicitAuth are the permissions auth checks itself (spec 0005 matrix
// legend): the access authorizer grants them to every caller.
var implicitAuth = map[string]bool{"auth.me.read": true, "auth.invitation.inspect": true, "auth.invitation.accept": true}

// allowAuth grants implicit permissions to anyone and the others as
// allowAccess does.
func allowAuth(ctx huma.Context, p string) bool { return implicitAuth[p] || allowAccess(ctx, p) }

// authCalls is one valid request for every auth operation of spec 0003.
var authCalls = []accessCall{
	{op: "getMyAccount", method: http.MethodGet, path: "me", permission: "auth.me.read"},
	{op: "inspectInvitation", method: http.MethodPost, path: "invitations/inspect", headers: tokenHeader(testToken), permission: "auth.invitation.inspect"},
	{op: "acceptInvitation", method: http.MethodPost, path: "invitations/accept", body: `{"token":"` + testToken + `"}`, headers: idem, permission: "auth.invitation.accept"},
	{op: "listInvitations", method: http.MethodGet, path: "invitations?status=pending&staffId=" + testStaff + "&limit=20", unit: testUnit, permission: "auth.invitation.read"},
	{
		op: "createInvitation", method: http.MethodPost, path: "invitations", unit: testUnit, permission: "auth.invitation.create",
		body: `{"staffId":"` + testStaff + `","email":"guru@example.test","roles":["treasurer","teller"]}`, headers: idem,
	},
	{op: "resendInvitation", method: http.MethodPost, path: "invitations/" + testInvitation + "/resend", unit: testUnit, headers: idem, permission: "auth.invitation.resend"},
	{op: "revokeInvitation", method: http.MethodPost, path: "invitations/" + testInvitation + "/revoke", unit: testUnit, permission: "auth.invitation.revoke"},
	{op: "listAccounts", method: http.MethodGet, path: "accounts?status=deactivated&limit=20", unit: testUnit, permission: "auth.account.read"},
	{op: "getAccount", method: http.MethodGet, path: "accounts/" + testAccount, unit: testUnit, permission: "auth.account.read"},
	{op: "deactivateAccount", method: http.MethodPost, path: "accounts/" + testAccount + "/deactivate", unit: testUnit, permission: "auth.account.deactivate"},
	{op: "reactivateAccount", method: http.MethodPost, path: "accounts/" + testAccount + "/reactivate", unit: testUnit, permission: "auth.account.reactivate"},
	{
		op: "resetAccountSignIn", method: http.MethodPost, path: "accounts/" + testAccount + "/reset-sign-in", unit: testUnit, permission: "auth.account.reset",
		body: `{"newEmail":"guru.baru@example.test"}`, headers: idem,
	},
	{op: "listBoardInvitations", method: http.MethodGet, path: "console/board-invitations?foundationId=" + testFoundation + "&status=pending", permission: "auth.board_invitation.read"},
	{
		op: "createBoardInvitation", method: http.MethodPost, path: "console/board-invitations", permission: "auth.board_invitation.create",
		body: `{"foundationId":"` + testFoundation + `","email":"pengurus@example.test"}`, headers: idem,
	},
	{op: "getGuardianAccess", method: http.MethodGet, path: "guardian-access/" + testStaff, unit: testUnit, permission: "auth.guardian_account_link.read"},
	{op: "revokeGuardianAccess", method: http.MethodPost, path: "guardian-access/" + testInvitation + "/revoke", unit: testUnit, permission: "auth.guardian_account_link.revoke"},
	{
		op: "inviteGuardian", method: http.MethodPost, path: "guardian-invitations", unit: testUnit, permission: "auth.guardian_pairing.confirm",
		body: `{"guardianId":"` + testStaff + `","email":"wali@example.test"}`, headers: idem,
	},
	{op: "revokeGuardianInvitation", method: http.MethodPost, path: "guardian-invitations/" + testInvitation + "/revoke", unit: testUnit, permission: "auth.guardian_pairing.confirm"},
	{op: "inspectGuardianInvitation", method: http.MethodPost, path: "guardian-invitations/inspect", headers: tokenHeader(testToken), permission: "auth.invitation.inspect"},
	{op: "acceptGuardianInvitation", method: http.MethodPost, path: "guardian-invitations/accept", body: `{"token":"` + testToken + `","pin":"739214"}`, permission: "auth.invitation.accept"},
	{op: "getStudentAccess", method: http.MethodGet, path: "student-access/" + testStaff, unit: testUnit, permission: "auth.student_account_link.read"},
	{op: "revokeStudentAccess", method: http.MethodPost, path: "student-access/" + testInvitation + "/revoke", unit: testUnit, permission: "auth.student_account_link.revoke"},
	{
		op: "inviteStudent", method: http.MethodPost, path: "student-invitations", unit: testUnit, permission: "auth.student_account_link.create",
		body: `{"studentId":"` + testStaff + `","email":"murid@example.test"}`, headers: idem,
	},
	{op: "revokeStudentInvitation", method: http.MethodPost, path: "student-invitations/" + testInvitation + "/revoke", unit: testUnit, permission: "auth.student_account_link.create"},
	{op: "inspectStudentInvitation", method: http.MethodPost, path: "student-invitations/inspect", headers: tokenHeader(testToken), permission: "auth.invitation.inspect"},
	{op: "acceptStudentInvitation", method: http.MethodPost, path: "student-invitations/accept", body: `{"token":"` + testToken + `","birthDate":"2016-05-12"}`, permission: "auth.invitation.accept"},
	{op: "revokeBoardInvitation", method: http.MethodPost, path: "console/board-invitations/" + testInvitation + "/revoke", permission: "auth.board_invitation.revoke"},
}

func init() {
	for i := range authCalls {
		authCalls[i].module = auth.Name
	}
}

func authDoc(t *testing.T) huma.API {
	t.Helper()
	return moduleDoc(t, auth.Module, auth.Name)
}

// publicInvitationOps answer the holder of a link before there is a session.
var publicInvitationOps = []string{"inspectInvitation", "inspectGuardianInvitation", "inspectStudentInvitation"}

// invitationOps run their use cases, so they no longer answer a fixed 501.
var invitationOps = map[string]bool{"createInvitation": true, "inspectInvitation": true, "acceptInvitation": true}

func TestAuthContractsReturn501Problem(t *testing.T) {
	t.Parallel()
	doc := authDoc(t)
	for _, c := range authCalls {
		if invitationOps[c.op] {
			continue // wired to use cases; invitation_handlers_test.go covers them, fail-closed 501 included
		}
		t.Run(c.op, func(t *testing.T) {
			t.Parallel()
			var asked []string
			h := moduleRouter(t, auth.Module, func(ctx huma.Context, p string) bool {
				asked = append(asked, p)
				return allowAuth(ctx, p)
			})
			w := c.do(t, h, subjectFor(c))
			var problem app.ProblemDetails
			if w.Code != http.StatusNotImplemented ||
				!strings.HasPrefix(w.Header().Get("Content-Type"), "application/problem+json") ||
				json.Unmarshal(w.Body.Bytes(), &problem) != nil ||
				problem.Type != "https://cendekia.app/problems/not-implemented" {
				t.Fatalf("expected 501 RFC 9457 problem, got %d %s", w.Code, w.Body.String())
			}
			validateResponse(t, doc, c.op, w)
			if len(asked) != 1 || asked[0] != c.permission {
				t.Fatalf("authorizer asked %v, want exactly [%s]", asked, c.permission)
			}
		})
	}
}

func TestAuthContractsDeclareEveryOperation(t *testing.T) {
	t.Parallel()
	ops := accessOperations(authDoc(t))
	if len(ops) != len(authCalls) {
		t.Fatalf("auth registers %d operations, want %d", len(ops), len(authCalls))
	}
	flags := map[string][2]bool{ // public, allowUnlinked
		"getMyAccount": {false, true}, "inspectInvitation": {true, false}, "acceptInvitation": {false, true},
		"inspectGuardianInvitation": {true, true}, "acceptGuardianInvitation": {false, true},
		"inspectStudentInvitation": {true, true}, "acceptStudentInvitation": {false, true},
	}
	for _, c := range authCalls {
		op := ops[c.op]
		if op == nil {
			t.Fatalf("%s is not declared", c.op)
		}
		if got, _ := op.Metadata["permission"].(string); got != c.permission {
			t.Errorf("%s declares permission %q, want %q", c.op, got, c.permission)
		}
		_, public := op.Extensions["x-public"]
		_, unlinked := op.Extensions["x-allow-unlinked"]
		if want := flags[c.op]; public != want[0] || unlinked != want[1] {
			t.Errorf("%s: public %v, allowUnlinked %v, want %v", c.op, public, unlinked, want)
		}
	}
}

// TestAuthWithoutSession shows that only the two inspections run without a
// session: the token holder has no Clerk user yet.
func TestAuthWithoutSession(t *testing.T) {
	t.Parallel()
	h := moduleRouter(t, auth.Module, allowAuth)
	for _, c := range authCalls {
		t.Run(c.op, func(t *testing.T) {
			t.Parallel()
			w := c.do(t, h, "")
			if slices.Contains(publicInvitationOps, c.op) {
				// Public: it reaches the use case, which needs a database this test lacks.
				if w.Code == http.StatusUnauthorized {
					t.Fatalf("%s must not need a session: %s", c.op, w.Body.String())
				}
				return
			}
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("got %d, want 401: %s", w.Code, w.Body.String())
			}
		})
	}
}

func TestAuthValidation(t *testing.T) {
	t.Parallel()
	h := moduleRouter(t, auth.Module, allowAuth)
	inspect := func(headers map[string]string) accessCall {
		return accessCall{module: auth.Name, method: http.MethodPost, path: "invitations/inspect", headers: headers}
	}
	invite := func(body string) accessCall {
		return accessCall{module: auth.Name, method: http.MethodPost, path: "invitations", unit: testUnit, body: body, headers: idem}
	}
	for _, tc := range []struct {
		name string
		call accessCall
		want int
	}{
		{"short token", inspect(tokenHeader("abc")), http.StatusUnprocessableEntity},
		{"token with padding", inspect(tokenHeader(testToken[:42] + "=")), http.StatusUnprocessableEntity},
		{"token in query is ignored", accessCall{module: auth.Name, method: http.MethodPost, path: "invitations/inspect?token=" + testToken}, http.StatusUnprocessableEntity},
		{"token in body is ignored", accessCall{module: auth.Name, method: http.MethodPost, path: "invitations/inspect", body: `{"token":"` + testToken + `"}`}, http.StatusUnprocessableEntity},
		{"accept without idempotency key", accessCall{module: auth.Name, method: http.MethodPost, path: "invitations/accept", body: `{"token":"` + testToken + `"}`}, http.StatusUnprocessableEntity},
		{"board role is not invitable", invite(`{"staffId":"` + testStaff + `","email":"guru@example.test","roles":["foundation_board"]}`), http.StatusUnprocessableEntity},
		{"no roles", invite(`{"staffId":"` + testStaff + `","email":"guru@example.test","roles":[]}`), http.StatusUnprocessableEntity},
		{"unknown field", invite(`{"staffId":"` + testStaff + `","email":"guru@example.test","roles":["teller"],"admin":true}`), http.StatusUnprocessableEntity},
		{"missing unit header", accessCall{module: auth.Name, method: http.MethodGet, path: "invitations"}, http.StatusBadRequest},
		{"unknown status filter", accessCall{module: auth.Name, method: http.MethodGet, path: "invitations?status=deleted", unit: testUnit}, http.StatusUnprocessableEntity},
		{"reset without idempotency key", accessCall{module: auth.Name, method: http.MethodPost, path: "accounts/" + testAccount + "/reset-sign-in", unit: testUnit, body: `{}`}, http.StatusUnprocessableEntity},
		{"board invitations need a foundation", accessCall{module: auth.Name, method: http.MethodGet, path: "console/board-invitations"}, http.StatusUnprocessableEntity},
		{"unknown account status", accessCall{module: auth.Name, method: http.MethodGet, path: "accounts?status=deleted", unit: testUnit}, http.StatusUnprocessableEntity},
		{"invalid invitation id", accessCall{module: auth.Name, method: http.MethodPost, path: "invitations/not-a-uuid/revoke", unit: testUnit}, http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if w := tc.call.do(t, h, subjectFor(tc.call)); w.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

// TestAuthNeverEchoesTheEmail checks that a refused address is not repeated in
// the error, on every operation that takes one (spec 0003). The second address
// makes Go's mail parser quote part of the input in its own error.
func TestAuthNeverEchoesTheEmail(t *testing.T) {
	t.Parallel()
	h := moduleRouter(t, auth.Module, allowAuth)
	// The second value makes the address parser quote part of the input.
	for _, email := range []string{"bukan-email-guru.example.test", "ok@example.test,private@example.test"} {
		for _, c := range []accessCall{
			{method: http.MethodPost, path: "invitations", unit: testUnit, body: `{"staffId":"` + testStaff + `","email":"` + email + `","roles":["teller"]}`},
			{method: http.MethodPost, path: "accounts/" + testAccount + "/reset-sign-in", unit: testUnit, body: `{"newEmail":"` + email + `"}`},
			{method: http.MethodPost, path: "console/board-invitations", body: `{"foundationId":"` + testFoundation + `","email":"` + email + `"}`},
		} {
			c.module, c.headers = auth.Name, idem
			w := c.do(t, h, subjectFor(c))
			body := w.Body.String()
			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("%s with %q: got %d with body %s; want 422", c.path, email, w.Code, body)
				continue
			}
			// Neither the whole value nor any address inside it may come back.
			for _, part := range append([]string{email}, strings.Split(email, ",")...) {
				if strings.Contains(body, part) {
					t.Errorf("%s: body %s echoes %q", c.path, body, part)
				}
			}
		}
	}
}

// tokenHeader carries an invitation token the way the invitation page sends it.
func tokenHeader(token string) map[string]string {
	return map[string]string{"X-Invitation-Token": token}
}

// TestInspectInvitationDeclaresItsToken shows that the one public operation is
// secured by the invitation token header rather than left without security.
// Every other operation declares none of its own, so the kernel gives it the
// Clerk session (kernel/app public_test).
func TestInspectInvitationDeclaresItsToken(t *testing.T) {
	t.Parallel()
	doc := moduleDoc(t, auth.Module, auth.Name).OpenAPI()
	scheme := doc.Components.SecuritySchemes["invitationToken"]
	if scheme == nil || scheme.Type != "apiKey" || scheme.In != "header" || scheme.Name != "X-Invitation-Token" {
		t.Fatalf("invitationToken scheme = %+v, want an apiKey in the X-Invitation-Token header", scheme)
	}
	for path, item := range doc.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Post, item.Put, item.Patch, item.Delete} {
			if op == nil {
				continue
			}
			if !slices.Contains(publicInvitationOps, op.OperationID) {
				if len(op.Security) != 0 {
					t.Errorf("%s %s declares its own security %v", path, op.OperationID, op.Security)
				}
				continue
			}
			if len(op.Security) != 1 || op.Security[0]["invitationToken"] == nil {
				t.Errorf("%s: security %v, want only invitationToken", path, op.Security)
			}
		}
	}
}
