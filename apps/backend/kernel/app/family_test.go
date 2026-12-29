package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type familyResolver func(string, value.ID) (tenancy.Scope, error)

func (f familyResolver) ResolveChild(_ context.Context, subject string, child value.ID) (tenancy.Scope, error) {
	return f(subject, child)
}

// Every refusal is one 404, and only a complete family scope for the asked child and caller passes.
func TestChildScopeAdmitsOnlyAResolvedChild(t *testing.T) {
	id := value.NewID()
	whole := tenancy.Scope{Subject: "wali", Unit: value.NewID(), Foundation: value.NewID(), Child: id, Guardian: value.NewID()}
	change := func(f func(*tenancy.Scope)) familyResolver {
		return func(string, value.ID) (tenancy.Scope, error) { s := whole; f(&s); return s, nil }
	}
	for _, tc := range []struct {
		name, subject, header string
		resolver              tenancy.FamilyResolver
		want                  int
	}{
		{"allowed", "wali", id.String(), change(func(*tenancy.Scope) {}), 204},
		{"refused", "wali", id.String(), familyResolver(func(string, value.ID) (tenancy.Scope, error) { return tenancy.Scope{}, tenancy.ErrForbidden }), 404},
		{"another child", "wali", id.String(), change(func(s *tenancy.Scope) { s.Child = value.NewID() }), 404},
		{"another caller", "wali", id.String(), change(func(s *tenancy.Scope) { s.Subject = "orang lain" }), 404},
		{"no guardian", "wali", id.String(), change(func(s *tenancy.Scope) { s.Guardian = value.ID{} }), 404},
		{"the child themself", "wali", id.String(), change(func(s *tenancy.Scope) { s.Guardian, s.Self = value.ID{}, true }), 204},
		{"child and guardian at once", "wali", id.String(), change(func(s *tenancy.Scope) { s.Self = true }), 404},
		{"no unit", "wali", id.String(), change(func(s *tenancy.Scope) { s.Unit = value.ID{} }), 404},
		{"many units", "wali", id.String(), change(func(s *tenancy.Scope) { s.Units = []value.ID{value.NewID()} }), 404},
		{"no session", "", id.String(), change(func(*tenancy.Scope) {}), 401},
		{"no child", "wali", "", change(func(*tenancy.Scope) {}), 400},
		{"source down", "wali", id.String(), familyResolver(func(string, value.ID) (tenancy.Scope, error) { return tenancy.Scope{}, errors.New("down") }), 503},
		{"no resolver", "wali", id.String(), nil, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, api := humatest.New(t)
			api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
				next(huma.WithContext(c, tenancy.WithSubject(c.Context(), tc.subject)))
			}, child(tc.resolver, slog.New(slog.DiscardHandler))(api))
			huma.Register(api, huma.Operation{OperationID: "x", Method: http.MethodGet, Path: "/x"}, func(ctx context.Context, _ *struct{}) (*struct{}, error) {
				if s, _ := tenancy.From(ctx); !s.Family() || s.Child != id {
					t.Errorf("handler ran with scope %+v", s)
				}
				return nil, nil
			})
			if got := api.Get("/x", tenancy.ChildHeader+": "+tc.header).Code; got != tc.want {
				t.Errorf("status %d, want %d", got, tc.want)
			}
		})
	}
}

// A person who opens another page cancels the requests of the last one. Only a check that failed is an error.
func TestLeavingAPageLogsNoError(t *testing.T) {
	for name, tc := range map[string]struct {
		err    error
		leaves bool
		logged bool
	}{
		"left":                    {fmt.Errorf("read membership: %w", context.Canceled), true, false},
		"left after it failed":    {errors.New("down"), true, true},
		"cancelled by the server": {context.Canceled, false, true},
		"failed":                  {errors.New("down"), false, true},
	} {
		t.Run(name, func(t *testing.T) {
			var log bytes.Buffer
			_, api := humatest.New(t)
			source := familyResolver(func(string, value.ID) (tenancy.Scope, error) { return tenancy.Scope{}, tc.err })
			api.UseMiddleware(func(c huma.Context, next func(huma.Context)) {
				ctx, leave := context.WithCancel(tenancy.WithSubject(c.Context(), "wali"))
				defer leave()
				if tc.leaves {
					leave()
				}
				next(huma.WithContext(c, ctx))
			}, child(source, slog.New(slog.NewTextHandler(&log, nil)))(api))
			huma.Register(api, huma.Operation{OperationID: "x", Method: http.MethodGet, Path: "/x"}, func(context.Context, *struct{}) (*struct{}, error) { return nil, nil })
			if got := api.Get("/x", tenancy.ChildHeader+": "+value.NewID().String()).Code; got != 503 {
				t.Errorf("status %d, want 503", got)
			}
			if logged := log.Len() > 0; logged != tc.logged {
				t.Errorf("logged %v, want %v: %s", logged, tc.logged, log.String())
			}
		})
	}
}

func TestUnitOnlyDropsTheChild(t *testing.T) {
	s := tenancy.Scope{Subject: "wali", Unit: value.NewID(), Foundation: value.NewID(), Child: value.NewID(), Guardian: value.NewID(), Write: true}
	got, ok := tenancy.From(tenancy.UnitOnly(tenancy.With(t.Context(), s)))
	if !ok || got.Family() || got.Write || got.Unit != s.Unit || got.Guardian != (value.ID{}) {
		t.Errorf("scope %+v", got)
	}
}

func TestPupilFromNamesOnlyTheStudent(t *testing.T) {
	child := tenancy.Scope{Subject: "murid", Unit: value.NewID(), Foundation: value.NewID(), Child: value.NewID(), ChildClass: value.NewID(), Self: true}
	guardian := child
	guardian.Self, guardian.Guardian = false, value.NewID()
	staff := tenancy.Scope{Subject: "guru", Unit: child.Unit, Self: true}
	if p, ok := tenancy.PupilFrom(tenancy.With(t.Context(), child)); !ok || p.ID != child.Child || p.Class != child.ChildClass {
		t.Errorf("student: %+v %v", p, ok)
	}
	for name, ctx := range map[string]context.Context{"guardian": tenancy.With(t.Context(), guardian), "staff": tenancy.With(t.Context(), staff), "nobody": t.Context()} {
		if p, ok := tenancy.PupilFrom(ctx); ok {
			t.Errorf("%s: %+v", name, p)
		}
	}
}
