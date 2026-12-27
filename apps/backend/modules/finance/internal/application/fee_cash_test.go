package application

import (
	"errors"
	"testing"

	"pgregory.net/rapid"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func waiting(expected value.Rupiah) FeeHandover {
	return FeeHandover{HolderStaffID: value.NewID(), Status: "open", ExpectedAmount: &expected, Version: 1}
}

func TestFeeHandoverCount(t *testing.T) {
	counter, principal := value.NewID(), value.NewID()
	const note = "Kurang satu lembar uang"
	h := waiting(100_000)
	if err := h.Count(h.HolderStaffID, 1, 100_000); !errors.Is(err, FeeMaker) {
		t.Fatalf("holder counted their own cash: %v", err)
	}
	if err := h.Count(counter, 2, 100_000); !errors.Is(err, FeeVersion) {
		t.Fatalf("stale version: %v", err)
	}
	if err := h.Count(counter, 1, 90_000); err != nil || h.Status != "disputed" || h.Version != 2 {
		t.Fatalf("short count: %v %+v", err, h)
	}
	if err := h.Resolve(counter, 2, FeeHandoverResolve{"accept_counted", note}); !errors.Is(err, FeeMaker) {
		t.Fatalf("counter accepted their own shortage: %v", err)
	}
	if err := h.Resolve(principal, 2, FeeHandoverResolve{"accept_counted", "singkat"}); !errors.Is(err, FeeInvalid) {
		t.Fatalf("no reason: %v", err)
	}
	if err := h.Resolve(principal, 2, FeeHandoverResolve{"accept_counted", note}); err != nil || h.Status != "settled_short" {
		t.Fatalf("accept: %v %+v", err, h)
	}
	if err := h.Count(counter, 3, 100_000); !errors.Is(err, FeeConflict) {
		t.Fatalf("counted twice: %v", err)
	}
	over := waiting(100_000)
	if err := over.Count(counter, 1, 110_000); err != nil || over.Status != "disputed" {
		t.Fatal(err)
	}
	if err := over.Resolve(principal, 2, FeeHandoverResolve{"accept_counted", note}); !errors.Is(err, FeeConflict) {
		t.Fatalf("accepted money nobody recorded: %v", err)
	}
	if err := over.Resolve(principal, 2, FeeHandoverResolve{"return_to_holder", note}); err != nil || over.Status != "returned" {
		t.Fatal(err)
	}
}

func TestFeeHandoverBlind(t *testing.T) {
	h := waiting(100_000)
	if h.Blind(value.NewID(), true).ExpectedAmount != nil || h.Blind(h.HolderStaffID, false).ExpectedAmount == nil {
		t.Fatal("an uncounted handover shows its amount only to the holder")
	}
	if err := h.Count(value.NewID(), 1, 1); err != nil {
		t.Fatal(err)
	}
	if h.Blind(value.NewID(), false).ExpectedAmount != nil || h.Blind(value.NewID(), true).ExpectedAmount == nil {
		t.Fatal("a recount stays blind; the decision does not")
	}
}

// Whatever people do, cash reaches the safe only from a matching count or a shortage somebody else accepted.
func TestFeeHandoverProperty(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		h := waiting(value.Rupiah(rapid.Int64Range(1, 50).Draw(t, "expected")))
		staff := []value.ID{h.HolderStaffID, value.NewID(), value.NewID()}
		for range rapid.IntRange(1, 6).Draw(t, "steps") {
			who := rapid.SampledFrom(staff).Draw(t, "who")
			before := h
			var err error
			if rapid.Bool().Draw(t, "count") {
				err = h.Count(who, h.Version, value.Rupiah(rapid.Int64Range(0, 60).Draw(t, "counted")))
			} else {
				err = h.Resolve(who, h.Version, FeeHandoverResolve{rapid.SampledFrom([]string{"accept_counted", "return_to_holder"}).Draw(t, "outcome"), "Alasan yang cukup"})
			}
			if err != nil && h != before {
				t.Fatal("a refusal changed the handover")
			}
			if err == nil && who == h.HolderStaffID {
				t.Fatal("the holder decided about their own cash")
			}
		}
		switch h.Status {
		case "settled":
			if *h.CountedAmount != *h.ExpectedAmount {
				t.Fatal("settled a difference")
			}
		case "settled_short":
			if *h.CountedAmount >= *h.ExpectedAmount || *h.CountedAmount < 1 {
				t.Fatal("accepted more than the desk recorded")
			}
		}
	})
}
