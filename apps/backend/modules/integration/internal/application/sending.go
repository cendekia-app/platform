package application

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

const (
	// shortcut: maxBusy addresses that never answer hold up the others for up to ten seconds, raise it when schools have that many.
	maxBusy = 50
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

// Run sends until ctx ends. An address gets one message at a time and every address goes at its own pace, so a slow one holds up
// only itself (BR-004). It looks for messages each pause, and again as soon as an address is free. failed hears of every error
// on our side.
func (s *Sender) Run(ctx context.Context, pause time.Duration, failed func(error)) {
	tick := time.NewTicker(pause)
	defer tick.Stop()
	busy := map[value.ID]bool{}
	free := make(chan value.ID, maxBusy)
	for ctx.Err() == nil {
		for _, one := range s.due(ctx, busy, failed) {
			busy[one.Webhook] = true
			go func() {
				if err := s.send(ctx, one); err != nil && ctx.Err() == nil {
					failed(err)
					rest(ctx, pause) // the same delivery is still due
				}
				free <- one.Webhook
			}()
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		case id := <-free:
			delete(busy, id)
		}
	}
	for range busy {
		<-free
	}
}

func (s *Sender) due(ctx context.Context, busy map[value.ID]bool, failed func(error)) []Due {
	if len(busy) >= maxBusy {
		return nil
	}
	due, err := s.Outbox.Due(ctx, s.Clock.Now(), slices.AppendSeq([]value.ID{}, maps.Keys(busy)), maxBusy-len(busy))
	if err != nil && ctx.Err() == nil {
		failed(err)
	}
	return due
}

func rest(ctx context.Context, pause time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(pause):
	}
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
		return Message{}, err
	}
	m := Message{ID: p.Delivery.MessageID(), At: now, Body: body}
	m.Signature, err = d.Sign(secret, m.ID, now, body)
	return m, err
}
