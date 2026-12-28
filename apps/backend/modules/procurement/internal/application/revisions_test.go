package application

import (
	"context"
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/procurement/internal/domain"
)

type testSchool struct {
	School
	by Caller
}

func (s testSchool) Caller(context.Context, string, bool) (Caller, error) { return s.by, nil }

type register struct {
	Session
	current   Record
	last      Revision
	failAudit bool
}

func (r *register) Within(_ context.Context, _ bool, fn func(Session) error) error {
	next := *r
	if err := fn(&next); err != nil {
		return err
	}
	*r = next
	return nil
}
func (r *register) Load(context.Context, string, value.ID) (Record, error) { return r.current, nil }
func (r *register) Retry(_ context.Context, key string, digest []byte) (d.ProcurementSaved, bool, error) {
	if key != r.last.Key {
		return d.ProcurementSaved{}, false, nil
	}
	if string(r.last.Digest) != string(digest) {
		return d.ProcurementSaved{}, false, d.ErrKey
	}
	return r.last.ProcurementSaved, true, nil
}
func (r *register) Append(_ context.Context, x Revision) error {
	r.current = x.Record
	r.last = x
	return nil
}
func (r *register) Audit(context.Context, string, string, d.ProcurementSaved) error {
	if r.failAudit {
		return d.ErrUnavailable
	}
	return nil
}

func TestOnceAndAudit(t *testing.T) {
	r := &register{}
	school := testSchool{by: Caller{Actor: d.Actor{Account: value.NewID(), Staff: value.NewID()}}}
	s := Service{School: school, Store: r}
	var id value.ID
	for _, tc := range []struct {
		name, key, ref string
		version        int32
		replay, fail   bool
		want           error
	}{
		{"roll back without audit", "policy", "A", 0, false, true, d.ErrUnavailable},
		{"set", "policy", "A", 0, false, false, nil},
		{"replay before checking stale version", "policy", "A", 0, true, false, nil},
		{"another body", "policy", "B", 0, false, false, d.ErrKey},
		{"update", "policy2", "B", 1, false, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r.failAudit = tc.fail
			out, replay, err := s.Write(t.Context(), Command{Key: tc.key, Version: tc.version, Action: SetPurchaseRules, Body: d.PurchaseRules{Reference: tc.ref}})
			if !errors.Is(err, tc.want) || replay != tc.replay {
				t.Fatalf("got %v replay=%t", err, replay)
			}
			if err == nil {
				if id == (value.ID{}) {
					id = out.ID
				}
				if out.ID != id || out.Version != tc.version+1 {
					t.Fatal("wrong revision")
				}
			}
		})
	}
	_, _, err := s.Write(t.Context(), Command{Key: "other", Version: 1, Action: SetPurchaseRules, Body: d.PurchaseRules{Reference: "old"}})
	if v, ok := errors.AsType[*Stale](err); !ok || v.Current != 2 {
		t.Fatalf("expected current revision 2, got %v", err)
	}
}
