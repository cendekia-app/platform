package event_test

import (
	"context"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestLocalBusDispatch(t *testing.T) {
	t.Parallel()
	bus := event.NewLocalBus()
	var got []string
	_ = bus.Subscribe("finance.deposit_created", "test.collect", func(_ context.Context, e event.Event) error {
		got = append(got, string(e.Payload))
		return nil
	})

	e, err := event.New("finance.deposit_created", value.NewID(), time.Now(), map[string]int{"amount": 5000})
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Dispatch(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != `{"amount":5000}` {
		t.Fatalf("unexpected deliveries: %v", got)
	}
}
