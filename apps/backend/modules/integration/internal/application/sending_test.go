package application_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// outbox keeps deliveries in memory, by the rules of the table.
type outbox struct {
	mu       sync.Mutex
	unit     value.ID
	address  map[value.ID]string
	messages []*d.Delivery
	broken   error
}

func (o *outbox) add(address string) *d.Delivery {
	o.mu.Lock()
	defer o.mu.Unlock()
	hook := value.ID{}
	for id, known := range o.address {
		if known == address {
			hook = id
		}
	}
	if hook == (value.ID{}) {
		hook = value.NewID()
		o.address[hook] = address
	}
	x := d.AboutStudent(d.StudentCreated, time.Now(), value.NewID(), nil)
	x.ID, x.Webhook = value.NewID(), hook
	o.messages = append(o.messages, &x)
	return &x
}

func (o *outbox) Due(_ context.Context, now time.Time, busy []value.ID, limit int) ([]a.Due, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.broken != nil {
		return nil, o.broken
	}
	var out []a.Due
	seen := slices.Clone(busy)
	for _, x := range o.messages {
		if x.Outcome == d.Pending && !x.NextAt.After(now) && !slices.Contains(seen, x.Webhook) && len(out) < limit {
			seen = append(seen, x.Webhook)
			out = append(out, a.Due{Unit: o.unit, Webhook: x.Webhook, ID: x.ID})
		}
	}
	return out, nil
}

func (o *outbox) Claim(_ context.Context, due a.Due, _, until time.Time) (a.Parcel, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, x := range o.messages {
		if x.ID == due.ID {
			x.NextAt = until
			return a.Parcel{Delivery: *x, Address: o.address[x.Webhook]}, nil
		}
	}
	return a.Parcel{}, d.ErrNotFound
}

func (o *outbox) Settle(_ context.Context, _ value.ID, x d.Delivery) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	for _, old := range o.messages {
		if old.ID == x.ID {
			*old = x
		}
	}
	return nil
}

func (*outbox) Prune(context.Context) error { return nil }

func (o *outbox) count(address string, outcome d.Outcome) int {
	o.mu.Lock()
	defer o.mu.Unlock()
	n := 0
	for _, x := range o.messages {
		if o.address[x.Webhook] == address && x.Outcome == outcome {
			n++
		}
	}
	return n
}

// post answers for each address, after its own time.
type post func(ctx context.Context, address string, m a.Message) int32

func (p post) Post(ctx context.Context, address string, m a.Message) int32 { return p(ctx, address, m) }

type openSecret struct{}

func (openSecret) Seal(context.Context, value.ID, string) (a.Sealed, error) { return a.Sealed{}, nil }
func (openSecret) Open(context.Context, value.ID, a.Sealed) (string, error) {
	return "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw", nil
}

// school says yes or no for every unit.
type school struct {
	off  atomic.Bool
	fail error
}

func (s *school) On(context.Context, value.ID) (bool, error)         { return !s.off.Load(), s.fail }
func (*school) Reading(ctx context.Context, _ d.Key) context.Context { return ctx }

// clock is the time of a synctest bubble.
type clock struct{}

func (clock) Now() time.Time { return time.Now() }

func run(t *testing.T, box *outbox, on *school, p post) *[]error {
	t.Helper()
	var mu sync.Mutex
	failures := &[]error{}
	s := a.Sender{Outbox: box, Carrier: p, Secrets: openSecret{}, Switch: on, Clock: clock{}}
	go s.Run(t.Context(), 3*time.Second, func(err error) {
		mu.Lock()
		defer mu.Unlock()
		*failures = append(*failures, err)
	})
	return failures
}

func newOutbox() *outbox { return &outbox{unit: value.NewID(), address: map[value.ID]string{}} }

// AC-008 (BR-004): an address that never answers takes ten seconds a message. The other one gets all of its messages meanwhile.
func TestASlowAddressHoldsUpOnlyItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		box := newOutbox()
		for range 40 {
			box.add("dead")
			box.add("alive")
		}
		run(t, box, &school{}, func(ctx context.Context, address string, _ a.Message) int32 {
			if address == "alive" {
				time.Sleep(100 * time.Millisecond)
				return 200
			}
			select {
			case <-ctx.Done():
			case <-time.After(10 * time.Second):
			}
			return 0
		})
		time.Sleep(5 * time.Second)
		synctest.Wait()
		if got := box.count("alive", d.Delivered); got != 40 {
			t.Errorf("%d of 40 messages arrived in five seconds", got)
		}
	})
}

// AC-008 (FR-009): a message that keeps failing is tried eight times over 45 hours.
func TestAFailingMessageIsTriedBySchedule(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		box := newOutbox()
		x := box.add("dead")
		start := time.Now()
		var tries []time.Duration
		ids := map[string]bool{}
		run(t, box, &school{}, func(_ context.Context, _ string, m a.Message) int32 {
			tries, ids[m.ID] = append(tries, time.Since(start).Round(time.Minute)), true
			return 503
		})
		time.Sleep(72 * time.Hour)
		synctest.Wait()
		m, h := time.Minute, time.Hour
		want := []time.Duration{0, m, 6 * m, 36 * m, 2*h + 36*m, 8*h + 36*m, 20*h + 36*m, 44*h + 36*m}
		if !slices.Equal(tries, want) || x.Outcome != d.Undone || len(ids) != 1 {
			t.Errorf("tries at %v, outcome %s, %d message IDs", tries, x.Outcome, len(ids))
		}
	})
}

// BR-005: a school that switched integrations off sends nothing, and goes on when it is on again.
func TestAnOffSchoolSendsNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		box, on := newOutbox(), &school{}
		var sent atomic.Int32
		on.off.Store(true)
		box.add("alive")
		run(t, box, on, func(_ context.Context, _ string, m a.Message) int32 {
			sent.Add(1)
			var body struct{ Type, ID string }
			if json.Unmarshal(m.Body, &body) != nil || body.ID != m.ID || body.Type != "student.created" || m.Signature == "" {
				t.Errorf("message %+v", m)
			}
			return 200
		})
		time.Sleep(30 * time.Minute)
		synctest.Wait()
		if n := sent.Load(); n != 0 {
			t.Fatalf("%d messages left an off school", n)
		}
		on.off.Store(false)
		time.Sleep(time.Hour)
		synctest.Wait()
		if n := sent.Load(); n != 1 {
			t.Errorf("%d messages after switching on", n)
		}
	})
}

// A fault on our side is reported at most once a pause, and does not count as a try.
func TestOurOwnFaultIsNotATry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		box, on := newOutbox(), &school{fail: errors.New("no database")}
		x := box.add("alive")
		failures := run(t, box, on, func(context.Context, string, a.Message) int32 { return 200 })
		time.Sleep(time.Minute)
		synctest.Wait()
		if n := len(*failures); n == 0 || n > 21 || x.Attempts != 0 {
			t.Errorf("%d reports in a minute, %d tries", n, x.Attempts)
		}
	})
}
