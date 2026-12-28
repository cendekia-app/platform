package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var today = value.DayOf(time.Date(2027, 2, 12, 5, 0, 0, 0, time.UTC))

func step() Step {
	return Step{Account: value.NewID(), At: time.Date(2027, 2, 12, 3, 0, 0, 0, time.UTC)}
}

func asked(t *testing.T, change func(*Key)) (Key, string) {
	t.Helper()
	k := Key{ID: value.NewID(), Receiver: " Perpustakaan Digital ", Purpose: "Kartu anggota", Data: []Data{Students, Classes, Students}, ExpiresOn: today.AddDays(maxDays), Asked: step()}
	if change != nil {
		change(&k)
	}
	k, secret, err := NewKey(k, today)
	if err != nil {
		t.Fatal(err)
	}
	return k, secret
}

func TestNewKeyShowsItsSecretOnlyInTheAnswer(t *testing.T) {
	t.Parallel()
	k, secret := asked(t, nil)
	digest, ok := DigestOf(secret)
	if !ok || digest != k.Digest || !strings.HasPrefix(secret, "cdk_live_") || !strings.HasSuffix(secret, k.Tail) || len(k.Tail) != 4 {
		t.Fatalf("secret %q does not belong to %+v", secret, k)
	}
	if k.Receiver != "Perpustakaan Digital" || !slices.Equal(k.Data, []Data{Classes, Students}) {
		t.Errorf("kept %q %v", k.Receiver, k.Data)
	}
	if _, other := asked(t, nil); other == secret {
		t.Error("two keys are the same")
	}
	if _, test := asked(t, func(k *Key) { k.Test = true }); !strings.HasPrefix(test, "cdk_test_") {
		t.Errorf("test key %q", test)
	}
	for _, token := range []string{"", secret[:len(secret)-1], secret + "x", "cdk_dead_" + secret[9:]} {
		if _, ok := DigestOf(token); ok {
			t.Errorf("%q could be a key", token)
		}
	}
}

func TestNewKeyNamesTheFieldToChange(t *testing.T) {
	t.Parallel()
	for field, change := range map[string]func(*Key){
		"body.receiver": func(k *Key) { k.Receiver = " " },
		"body.purpose":  func(k *Key) { k.Purpose = "" },
		"body.data":     func(k *Key) { k.Data = nil },
	} {
		k := Key{Receiver: "a", Purpose: "b", Data: []Data{Classes}, ExpiresOn: today.AddDays(1)}
		change(&k)
		_, _, err := NewKey(k, today)
		if wrong, ok := errors.AsType[*FieldError](err); !ok || wrong.Field != field {
			t.Errorf("%s: %v", field, err)
		}
	}
	for days, good := range map[int]bool{0: false, 1: true, maxDays: true, maxDays + 1: false} {
		_, _, err := NewKey(Key{Receiver: "a", Purpose: "b", Data: []Data{Classes}, ExpiresOn: today.AddDays(days)}, today)
		if (err == nil) != good {
			t.Errorf("%d days: %v", days, err)
		}
	}
}

// AC-001: a live key waits for somebody else, a test key for nobody.
func TestApproveNeedsAnotherPerson(t *testing.T) {
	t.Parallel()
	k, _ := asked(t, nil)
	if k.StateOn(today) != Waiting {
		t.Fatalf("state = %s", k.StateOn(today))
	}
	if _, err := k.Approve(k.Asked, today); !errors.Is(err, ErrSamePerson) {
		t.Errorf("own approval: %v", err)
	}
	approved, err := k.Approve(step(), today)
	if err != nil || approved.StateOn(today) != Active || k.Approved != nil {
		t.Fatalf("approved %+v, %v", approved, err)
	}
	if _, err := approved.Approve(step(), today); !errors.Is(err, ErrDecided) {
		t.Errorf("second approval: %v", err)
	}
	if approved.StateOn(k.ExpiresOn) != Active || approved.StateOn(k.ExpiresOn.AddDays(1)) != Expired {
		t.Error("the last day is part of the period")
	}
	if _, err := k.Approve(step(), k.ExpiresOn.AddDays(1)); !errors.Is(err, ErrDecided) {
		t.Errorf("approval after the end: %v", err)
	}
	if test, _ := asked(t, func(k *Key) { k.Test = true }); test.StateOn(today) != Active {
		t.Error("a test key waits")
	}
}

func TestEndIsForGood(t *testing.T) {
	t.Parallel()
	waiting, _ := asked(t, nil)
	active, _ := waiting.Approve(step(), today)
	for name, k := range map[string]Key{"waiting": waiting, "active": active} {
		ended, err := k.End(step())
		if err != nil || ended.StateOn(today) != Ended {
			t.Errorf("%s: %s, %v", name, ended.StateOn(today), err)
		}
		if _, err := ended.End(step()); !errors.Is(err, ErrDecided) {
			t.Errorf("%s ended twice: %v", name, err)
		}
		if _, err := ended.Approve(step(), today); !errors.Is(err, ErrDecided) {
			t.Errorf("%s approved after its end: %v", name, err)
		}
	}
}

func TestPeriodIsAtMostAYear(t *testing.T) {
	t.Parallel()
	for days, good := range map[int]bool{-1: false, 0: true, maxDays: true, maxDays + 1: false} {
		if err := (Period{today, today.AddDays(days)}).Check(); (err == nil) != good {
			t.Errorf("%d days: %v", days, err)
		}
	}
}
