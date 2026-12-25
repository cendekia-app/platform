package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

const (
	perPass = 50
	// claimFor is longer than a request may take, so a worker that dies gives the delivery back.
	claimFor = time.Minute
	// offPause is how long the messages of a school that switched integrations off wait before they are looked at again.
	offPause = time.Hour
	// senderSubject names the worker in a scope.
	senderSubject = "system:webhooks"
)

// Sender brings waiting messages to their addresses. Several workers may run it at once.
type Sender struct {
	Outbox  Outbox
	Carrier Carrier
	Secrets Secrets
	Switch  Switch
	Clock   value.Clock
}

// Pass sends at most one message to each address that has one waiting, all at the same time, and returns how many it handled.
func (s *Sender) Pass(ctx context.Context) (int, error) {
	due, err := s.Outbox.Due(ctx, s.Clock.Now(), perPass)
	if err != nil {
		return 0, err
	}
	failures := make([]error, len(due))
	var wg sync.WaitGroup
	for i, one := range due {
		wg.Go(func() { failures[i] = s.send(ctx, one) })
	}
	wg.Wait()
	return len(due), errors.Join(failures...)
}

func (s *Sender) send(ctx context.Context, due Due) error {
	ctx = tenancy.With(ctx, tenancy.Scope{Subject: senderSubject, Unit: due.Unit, Write: true})
	on, err := s.Switch.On(ctx, due.Unit)
	if err != nil {
		return fmt.Errorf("read integration flag: %w", err)
	}
	now := s.Clock.Now()
	until := now.Add(claimFor)
	if !on {
		until = now.Add(offPause)
	}
	parcel, err := s.Outbox.Claim(ctx, due, now, until)
	if errors.Is(err, d.ErrNotFound) || err == nil && !on {
		return nil
	}
	if err != nil {
		return err
	}
	message, err := s.seal(ctx, parcel, now)
	if err != nil {
		return err
	}
	status := s.Carrier.Post(ctx, parcel.Address, message)
	if ctx.Err() != nil { // shutting down says nothing about the address; the claim runs out
		return ctx.Err()
	}
	return s.Outbox.Settle(ctx, due.Unit, parcel.Delivery.Tried(status, s.Clock.Now()))
}

func (s *Sender) seal(ctx context.Context, p Parcel, now time.Time) (Message, error) {
	secret, err := s.Secrets.Open(ctx, p.Delivery.Webhook, p.Secret)
	if err != nil {
		return Message{}, err
	}
	body, err := p.Delivery.Body()
	if err != nil {
		return Message{}, fmt.Errorf("write message: %w", err)
	}
	m := Message{ID: p.Delivery.MessageID(), At: now, Body: body}
	m.Signature, err = d.Sign(secret, m.ID, now, body)
	return m, err
}
