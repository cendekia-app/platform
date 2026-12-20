package event_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func TestPoisonMarksPermanentErrors(t *testing.T) {
	t.Parallel()
	cause := &json.SyntaxError{}
	err := fmt.Errorf("decode payload: %w", event.Poison(cause))
	if !event.IsPoison(err) {
		t.Fatal("a wrapped Poison error is not poison")
	}
	if !errors.Is(err, cause) {
		t.Fatal("Poison hides its cause")
	}
	if event.IsPoison(errors.New("connection reset")) || event.IsPoison(nil) {
		t.Fatal("a plain error or nil is poison")
	}
	if event.Poison(nil) != nil {
		t.Fatal("Poison(nil) is not nil")
	}
}

// ErrorClass names the kind of error, never its text: the text can hold payload values.
func TestErrorClassHoldsNoValues(t *testing.T) {
	t.Parallel()
	err := fmt.Errorf("handle: %w", event.Poison(&json.SyntaxError{}))
	if got := event.ErrorClass(err); got != "*json.SyntaxError" {
		t.Fatalf("class = %q", got)
	}
	secret := errors.New("student 1234567890 not found")
	if got := event.ErrorClass(secret); got != "*errors.errorString" {
		t.Fatalf("class = %q", got)
	}
}

// Every handler of an event runs, each failure is reported with its handler, and a skipped handler does not run.
func TestDispatchReportsEachHandler(t *testing.T) {
	t.Parallel()
	bus := event.NewLocalBus()
	var ran []string
	mustSubscribe(t, bus, "bad", func(context.Context, event.Event) error {
		ran = append(ran, "bad")
		return event.Poison(errors.New("malformed"))
	})
	mustSubscribe(t, bus, "good", func(context.Context, event.Event) error {
		ran = append(ran, "good")
		return nil
	})
	e, err := event.New("x.y_z", value.NewID(), time.Now(), map[string]int{"n": 1})
	if err != nil {
		t.Fatal(err)
	}
	err = bus.Dispatch(context.Background(), e)
	var d *event.DispatchError
	if !errors.As(err, &d) || len(d.Failures) != 1 || !event.IsPoison(d.Failures[0].Err) {
		t.Fatalf("dispatch error = %v", err)
	}
	if len(ran) != 2 {
		t.Fatalf("handlers run = %v, want both", ran)
	}
	ran = nil
	if err := bus.Dispatch(event.WithSkipped(context.Background(), []string{d.Failures[0].Handler}), e); err != nil {
		t.Fatalf("dispatch with the failing handler skipped: %v", err)
	}
	if len(ran) != 1 || ran[0] != "good" {
		t.Fatalf("handlers run = %v, want only good", ran)
	}
}

func mustSubscribe(t *testing.T, bus *event.LocalBus, handler string, h event.Handler) {
	t.Helper()
	if err := bus.Subscribe("x.y_z", handler, h); err != nil {
		t.Fatal(err)
	}
}

func TestSubscribeRefusesADuplicateName(t *testing.T) {
	t.Parallel()
	bus := event.NewLocalBus()
	h := func(context.Context, event.Event) error { return nil }
	if err := bus.Subscribe("x.y_z", "mod.once", h); err != nil {
		t.Fatal(err)
	}
	if err := bus.Subscribe("x.y_z", "mod.once", h); err == nil {
		t.Fatal("the same handler name was accepted twice for one event")
	}
	if err := bus.Subscribe("x.other", "mod.once", h); err != nil {
		t.Fatalf("the same name for another event: %v", err)
	}
	if err := bus.Subscribe("x.y_z", "", h); err == nil {
		t.Fatal("an unnamed handler was accepted")
	}
}
