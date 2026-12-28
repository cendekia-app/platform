package application

import (
	"context"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// Service is what the staff of a school do with keys and webhooks.
type Service struct {
	Desk    Desk
	Store   Store
	Secrets Secrets
}

// KeyView is a key as the page shows it.
type KeyView struct {
	d.Key
	State           d.KeyState
	Asker, Approver string
	Mine            bool // the reader asked for it
}

// NewKey is a key with its secret, which nobody can read again.
type NewKey struct {
	KeyView
	Secret string
}

const keyTarget = "integration.key"

func (s *Service) Keys(ctx context.Context) ([]KeyView, error) {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return nil, err
	}
	var keys []d.Key
	if err := s.Store.Within(ctx, false, func(x Session) error {
		keys, err = x.Keys(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	return s.views(ctx, by, keys)
}

func (s *Service) views(ctx context.Context, by Person, keys []d.Key) ([]KeyView, error) {
	var staff []value.ID
	for _, k := range keys {
		for _, step := range []*d.Step{&k.Asked, k.Approved} {
			if step != nil && step.Staff != nil {
				staff = append(staff, *step.Staff)
			}
		}
	}
	names, err := s.Desk.Names(ctx, staff)
	if err != nil {
		return nil, err
	}
	name := func(step *d.Step) string {
		if step == nil || step.Staff == nil {
			return ""
		}
		return names[*step.Staff]
	}
	out := make([]KeyView, len(keys))
	for i, k := range keys {
		out[i] = KeyView{Key: k, State: k.StateOn(by.Today), Asker: name(&k.Asked), Approver: name(k.Approved), Mine: k.Asked.Account == by.Account}
	}
	return out, nil
}

// AddKey asks for a key. A repeated request gets a new secret for the same key, as long as nobody could have used the first.
func (s *Service) AddKey(ctx context.Context, submission string, form d.Key) (NewKey, bool, error) {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return NewKey{}, false, err
	}
	form.ID, form.Asked = value.NewID(), by.Step
	key, secret, err := d.NewKey(form, by.Today)
	if err != nil {
		return NewKey{}, false, err
	}
	replay := false
	if err := s.Store.Within(ctx, true, func(x Session) error {
		if err := roomForKey(ctx, x, key, by.Today); err != nil {
			return err
		}
		before, err := x.AddKey(ctx, key, submission)
		if err != nil {
			return err
		}
		if before != nil {
			if !before.SameRequest(key) || !before.Unused() {
				return d.ErrKeyReused
			}
			replay, before.Digest, before.Tail = true, key.Digest, key.Tail
			key = *before
			return x.SaveKey(ctx, key)
		}
		return x.Record(ctx, Change{Action: "integration.key.create", Target: keyTarget, ID: key.ID, Fields: map[string]any{
			"receiver": key.Receiver, "purpose": key.Purpose, "data": key.Data, "test": key.Test, "expiresOn": key.ExpiresOn.String(),
		}})
	}); err != nil {
		return NewKey{}, false, err
	}
	views, err := s.views(ctx, by, []d.Key{key})
	if err != nil {
		return NewKey{}, false, err
	}
	return NewKey{views[0], secret}, replay, nil
}

// roomForKey counts the keys that work or wait. A repeat of the last one that fit is let through to AddKey.
func roomForKey(ctx context.Context, x Session, key d.Key, today value.Date) error {
	keys, err := x.Keys(ctx)
	if err != nil {
		return err
	}
	live, repeat := 0, false
	for _, k := range keys {
		if state := k.StateOn(today); state == d.Active || state == d.Waiting {
			live++
		}
		repeat = repeat || k.SameRequest(key) && k.Unused()
	}
	if live >= d.MaxKeys && !repeat {
		return d.ErrFull
	}
	return nil
}

func (s *Service) ApproveKey(ctx context.Context, id value.ID) (KeyView, error) {
	return s.decide(ctx, id, "integration.key.approve", func(k d.Key, by Person) (d.Key, error) { return k.Approve(by.Step, by.Today) })
}

func (s *Service) EndKey(ctx context.Context, id value.ID) (KeyView, error) {
	return s.decide(ctx, id, "integration.key.revoke", func(k d.Key, by Person) (d.Key, error) { return k.End(by.Step) })
}

func (s *Service) decide(ctx context.Context, id value.ID, action string, step func(d.Key, Person) (d.Key, error)) (KeyView, error) {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return KeyView{}, err
	}
	var key d.Key
	if err := s.Store.Within(ctx, true, func(x Session) error {
		if key, err = x.Key(ctx, id); err != nil {
			return err
		}
		if key, err = step(key, by); err != nil {
			return err
		}
		if err := x.SaveKey(ctx, key); err != nil {
			return err
		}
		return x.Record(ctx, Change{Action: action, Target: keyTarget, ID: id, Fields: map[string]any{"status": key.StateOn(by.Today)}})
	}); err != nil {
		return KeyView{}, err
	}
	views, err := s.views(ctx, by, []d.Key{key})
	if err != nil {
		return KeyView{}, err
	}
	return views[0], nil
}

// Calls lists the last requests of a key, newest first.
func (s *Service) Calls(ctx context.Context, id value.ID) ([]d.Call, error) {
	if _, err := s.Desk.Caller(ctx); err != nil {
		return nil, err
	}
	var calls []d.Call
	err := s.Store.Within(ctx, false, func(x Session) error {
		keys, err := x.Keys(ctx)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(keys, func(k d.Key) bool { return k.ID == id }) {
			return d.ErrNotFound
		}
		calls, err = x.Calls(ctx, id)
		return err
	})
	return calls, err
}
