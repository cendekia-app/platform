package application

import (
	"context"
	"encoding/json"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

const webhookTarget = "integration.webhook"

// NewWebhook is a webhook with its signing secret.
type NewWebhook struct {
	d.Webhook
	Secret string
}

func (s *Service) Webhooks(ctx context.Context) ([]d.Webhook, error) {
	if _, err := s.Desk.Caller(ctx); err != nil {
		return nil, err
	}
	var out []d.Webhook
	err := s.Store.Within(ctx, false, func(x Session) error {
		var err error
		out, err = x.Webhooks(ctx)
		return err
	})
	return out, err
}

// AddWebhook returns the same webhook and secret for a repeated request.
func (s *Service) AddWebhook(ctx context.Context, submission string, form d.Webhook) (NewWebhook, bool, error) {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return NewWebhook{}, false, err
	}
	form.ID, form.CreatedAt = value.NewID(), by.At
	hook, secret, err := d.NewWebhook(form)
	if err != nil {
		return NewWebhook{}, false, err
	}
	sealed, err := s.Secrets.Seal(ctx, hook.ID, secret)
	if err != nil {
		return NewWebhook{}, false, err
	}
	replay := false
	err = s.Store.Within(ctx, true, func(x Session) error {
		all, err := x.Webhooks(ctx)
		if err != nil {
			return err
		}
		before, err := x.AddWebhook(ctx, hook, sealed, submission)
		if err != nil {
			return err
		}
		if before != nil {
			if before.Address != hook.Address || !slices.Equal(before.Events, hook.Events) {
				return d.ErrKeyReused
			}
			replay = true
			if hook, sealed, err = x.Webhook(ctx, before.ID); err != nil {
				return err
			}
			secret, err = s.Secrets.Open(ctx, hook.ID, sealed)
			return err
		}
		if len(all) >= d.MaxWebhooks {
			return d.ErrFull
		}
		return x.Record(ctx, Change{Action: "integration.webhook.create", Target: webhookTarget, ID: hook.ID, Fields: map[string]any{"address": hook.Address, "events": hook.Events}})
	})
	return NewWebhook{hook, secret}, replay, err
}

// SwitchWebhook starts or stops an address. Messages that waited meanwhile go when it starts again.
func (s *Service) SwitchWebhook(ctx context.Context, id value.ID, on bool) (d.Webhook, error) {
	var hook d.Webhook
	err := s.withWebhook(ctx, id, func(x Session, h d.Webhook, _ Person) error {
		hook = h
		if h.On == on {
			return nil
		}
		hook.On, hook.Failed = on, false
		if err := x.SaveWebhook(ctx, hook); err != nil {
			return err
		}
		return x.Record(ctx, Change{Action: "integration.webhook.update", Target: webhookTarget, ID: id, Fields: map[string]any{"on": on}})
	})
	return hook, err
}

// TestWebhook sends one message without data. It is tried once.
func (s *Service) TestWebhook(ctx context.Context, id value.ID) (d.Delivery, error) {
	var test d.Delivery
	err := s.withWebhook(ctx, id, func(x Session, h d.Webhook, by Person) error {
		if !h.On {
			return d.ErrStopped
		}
		test = d.Delivery{ID: value.NewID(), Webhook: id, Type: d.WebhookTest, CreatedAt: by.At, Data: json.RawMessage(`{}`), Outcome: d.Pending, NextAt: by.At}
		return x.AddDelivery(ctx, test)
	})
	return test, err
}

func (s *Service) withWebhook(ctx context.Context, id value.ID, fn func(Session, d.Webhook, Person) error) error {
	by, err := s.Desk.Caller(ctx)
	if err != nil {
		return err
	}
	return s.Store.Within(ctx, true, func(x Session) error {
		hook, _, err := x.Webhook(ctx, id)
		if err != nil {
			return err
		}
		return fn(x, hook, by)
	})
}

// Deliveries lists the last messages to an address, newest first.
func (s *Service) Deliveries(ctx context.Context, id value.ID) ([]d.Delivery, error) {
	if _, err := s.Desk.Caller(ctx); err != nil {
		return nil, err
	}
	var out []d.Delivery
	err := s.Store.Within(ctx, false, func(x Session) error {
		if _, _, err := x.Webhook(ctx, id); err != nil {
			return err
		}
		var err error
		out, err = x.Deliveries(ctx, id)
		return err
	})
	return out, err
}
