package domain

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(s string) value.Date {
	d, err := value.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return d
}

func ready(number int32, born string, score int32) Application {
	return Application{ID: value.NewID(), Number: number, Status: Registered, Version: 1, Child: Child{BirthDate: day(born)}, Score: &score}
}

func numbers(rows []Row, all []Application, result Status) []int32 {
	out := []int32{}
	for _, r := range rows {
		if r.Result == result {
			out = append(out, all[slices.IndexFunc(all, func(a Application) bool { return a.ID == r.Application })].Number)
		}
	}
	return out
}

// AC-004: each order ranks as the spec describes.
func TestRankOrders(t *testing.T) {
	all := []Application{ready(1, "2020-05-01", 80_00), ready(2, "2019-01-01", 70_00), ready(3, "2020-01-01", 95_00), {ID: value.NewID(), Number: 4, Status: Withdrawn}}
	for order, want := range map[Order][]int32{ByNumber: {1, 2}, ByAge: {2, 3}, ByScore: {3, 1}} {
		rows, err := Rank(Intake{Seats: 2, Order: order}, all, nil)
		if err != nil || !slices.Equal(numbers(rows, all, Offered), want) || len(rows) != 3 {
			t.Errorf("%s offers %v (%v), want %v", order, numbers(rows, all, Offered), err, want)
		}
	}
}

func TestRankNeedsAnOrderForEqualRanksAtTheLastSeat(t *testing.T) {
	all := []Application{ready(1, "2020-05-01", 90_00), ready(2, "2020-05-01", 80_00), ready(3, "2020-05-01", 80_00), ready(4, "2020-05-01", 80_00), ready(5, "2020-05-01", 10_00)}
	wave := Intake{Seats: 2, Order: ByScore}
	var tie *TieError
	if _, err := Rank(wave, all, nil); !errors.As(err, &tie) || !slices.Equal(tie.Numbers, []int32{2, 3, 4}) {
		t.Fatalf("an equal rank across the last seat: %v", err)
	}
	for name, placed := range map[string][]value.ID{
		"one missing": {all[3].ID, all[1].ID},
		"a stranger":  {all[3].ID, all[1].ID, all[0].ID},
		"one twice":   {all[3].ID, all[1].ID, all[2].ID, all[3].ID},
	} {
		if _, err := Rank(wave, all, placed); !errors.As(err, &tie) {
			t.Errorf("%s: %v", name, err)
		}
	}
	rows, err := Rank(wave, all, []value.ID{all[3].ID, all[1].ID, all[2].ID})
	if err != nil || !slices.Equal(numbers(rows, all, Offered), []int32{1, 4}) || !slices.Equal(numbers(rows, all, Reserve), []int32{2, 3, 5}) {
		t.Errorf("placed by hand: %v %v", rows, err)
	}
	wave.Seats = 4 // the equal ranks all fit, so there is nothing to place
	var field *FieldError
	if _, err := Rank(wave, all, []value.ID{all[1].ID}); !errors.As(err, &field) {
		t.Errorf("placing nobody needs: %v", err)
	}
}

func TestSelectionGoesStale(t *testing.T) {
	all := []Application{ready(1, "2020-05-01", 80_00), ready(2, "2019-01-01", 70_00)}
	wave := Intake{Seats: 1, Order: ByNumber}
	rows, err := Rank(wave, all, nil)
	if err != nil {
		t.Fatal(err)
	}
	s := Selection{Rows: rows}
	late := append(slices.Clone(all), ready(3, "2020-01-01", 1))
	if err := s.Fresh(wave, late); err != nil {
		t.Errorf("a later family does not disturb an order by registration: %v", err)
	}
	wave.Order = ByAge
	if err := s.Fresh(wave, late); !errors.Is(err, ErrStale) {
		t.Errorf("a later family disturbs an order by age: %v", err)
	}
	wave.Order = ByNumber
	changed := slices.Clone(all)
	changed[1].Version++
	if err := s.Fresh(wave, changed); !errors.Is(err, ErrStale) {
		t.Errorf("a changed application: %v", err)
	}
	wave.Counts.Accepted = 1
	if err := s.Fresh(wave, all); !errors.Is(err, ErrStale) {
		t.Errorf("a seat that is gone: %v", err)
	}
}

func TestExpiredOffer(t *testing.T) {
	until := day("2027-02-10")
	a := Application{Status: Offered, OfferUntil: &until}
	if a.StatusOn(until) != Offered || a.StatusOn(until.AddDays(1)) != Expired || a.Live(until.AddDays(1)) {
		t.Error("an offer holds through its last day and no longer")
	}
	if _, err := a.Accept(Person{At: until.AddDays(1).MidnightUTC()}); !errors.Is(err, ErrOfferExpired) {
		t.Errorf("accepting an expired offer: %v", err)
	}
	if e, err := a.Accept(Person{At: until.MidnightUTC()}); err != nil || e.To != Accepted || a.Status != Accepted {
		t.Errorf("accepting on the last day: %v %v", e, err)
	}
}

// 0039/BR-002: whoever applied online first ranks first, whatever number the office gave.
func TestRankByTheTimeOfApplying(t *testing.T) {
	first, second := time.Unix(100, 0), time.Unix(200, 0)
	counter, online := ready(1, "2020-05-01", 0), ready(2, "2020-05-01", 0)
	counter.Made.At, online.Made.At, online.Applied = second, second.Add(time.Hour), &first
	all := []Application{counter, online}
	rows, err := Rank(Intake{Seats: 1, Order: ByNumber}, all, nil)
	if err != nil || !slices.Equal(numbers(rows, all, Offered), []int32{2}) {
		t.Errorf("offers %v (%v), want number 2", numbers(rows, all, Offered), err)
	}
}
