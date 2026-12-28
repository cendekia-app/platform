package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func on(t *testing.T, text string) value.Date {
	t.Helper()
	day, err := value.ParseDate(text)
	if err != nil {
		t.Fatal(err)
	}
	return day
}

func TestItemsPerKindOfSchool(t *testing.T) {
	for level, want := range map[string]struct {
		count int
		last  string
	}{
		"tk": {14, environment}, "sd": {14, environment}, "ma": {14, environment}, "smk": {16, outcomes}, "slb": {14, outcomes}, "pkbm": {15, outcomes},
	} {
		items := Items(FamilyOf(level))
		if len(items) != want.count || items[len(items)-1].Component != want.last {
			t.Errorf("%s has %d items and ends with %s", level, len(items), items[len(items)-1].Component)
		}
		for i, item := range items {
			if item.Number != int32(i+1) || item.Text == "" {
				t.Errorf("%s: item %d is %+v", level, i+1, item)
			}
		}
	}
	// One kind of school never changes the items of another.
	if Items(School)[9].Text != schoolItems[9] || Items(School)[10].Text != schoolItems[10] {
		t.Error("the items of a school changed")
	}
}

func TestLimitsOfTheRegulation(t *testing.T) {
	limits := func(level string, p Programme, state bool) (out [3]int64) {
		for i, l := range KindOf(level).Limits(p, state) {
			out[i] = l.Percent
		}
		return out
	}
	for _, c := range []struct {
		level string
		p     Programme
		state bool
		want  [3]int64
	}{
		{"sd", Regular, true, [3]int64{10, 20, 20}},
		{"sd", Regular, false, [3]int64{10, 20, 40}},
		{"tk", Regular, true, [3]int64{5, 20, 40}},
		{"pkbm", Regular, true, [3]int64{10, 20, 40}},
		{"mi", Regular, false, [3]int64{}},
		{"sd", Performance, false, [3]int64{}},
	} {
		if got := limits(c.level, c.p, c.state); got != c.want {
			t.Errorf("%s %s state=%t: %v, want %v", c.level, c.p, c.state, got, c.want)
		}
	}
	// BR-002: 10% of 105 is 10.5, so 10 is too little; 20% of 104 is 20.8, so 21 is too much.
	books, upkeep := Limit{"books", true, 10}, Limit{Upkeep, false, 20}
	if !books.Broken(105, 10) || books.Broken(105, 11) || upkeep.Broken(104, 20) || !upkeep.Broken(104, 21) {
		t.Error("a limit was rounded in favour of the plan")
	}
}

func TestLateReportsCost(t *testing.T) {
	g := Grant{GrantText: GrantText{Year: 2027, Programme: Regular}}
	for _, c := range []struct {
		today string
		at    int
		cut   int64
		lost  bool
	}{
		{"2027-07-31", 0, 0, false}, {"2027-08-01", 0, 2, false}, {"2027-09-30", 0, 3, false}, {"2027-10-25", 0, 4, false}, {"2027-10-26", 0, 0, true},
		{"2028-01-31", 1, 0, false}, {"2028-02-29", 1, 2, false}, {"2028-03-01", 1, 3, false}, {"2028-06-25", 1, 4, false}, {"2028-06-26", 1, 0, true},
	} {
		if r := g.Reports(KindOf("sd"), Sums{}, on(t, c.today))[c.at]; r.Cut != c.cut || r.Lost != c.lost {
			t.Errorf("%s: %+v", c.today, r)
		}
	}
	sent := on(t, "2027-08-10")
	g.Half = &sent
	if r := g.Reports(KindOf("sd"), Sums{}, on(t, "2027-12-01"))[0]; r.Cut != 2 {
		t.Errorf("a sent report keeps its cut, got %+v", r)
	}
	// Another programme has only the report of the whole year, with the dates of that report.
	g.Programme = Performance
	if r := g.Reports(KindOf("sd"), Sums{}, on(t, "2027-12-01")); len(r) != 1 || r[0].Stage != FullYear || r[0].Cut != 0 || r[0].Lost {
		t.Errorf("performance: %+v", r)
	}
	if g.Reports(KindOf("mi"), Sums{}, on(t, "2027-12-01")) != nil {
		t.Error("a madrasah got dates of the education ministry")
	}
}

func TestSecondPaymentNeedsHalfOfTheFirstSpent(t *testing.T) {
	item := value.NewID()
	g := Grant{GrantText: GrantText{Year: 2027, Programme: Regular}}
	book := Book{{RecordText: RecordText{Amount: 1001, Stage: 1}}, {RecordText: RecordText{Amount: 300, Item: &item}}}
	for carried, want := range map[value.Rupiah]value.Rupiah{0: 201, 100: 301, 900: 501} {
		g.Carried = carried
		if r := g.Reports(KindOf("sd"), book.Sums(), on(t, "2027-07-01"))[0]; r.ToSpend != want {
			t.Errorf("with %d left of last year still to spend %d, want %d", carried, r.ToSpend, want)
		}
	}
}

func TestFinishAsksForEveryItem(t *testing.T) {
	items := Items(School)
	e := NoEvaluation(2026)
	for _, i := range items[1:] {
		e.Judgements = append(e.Judgements, Judgement{Number: i.Number, Level: 2, Version: 2})
	}
	today := on(t, "2026-12-25")
	if err := e.Finish(items, today); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("finished without item 1: %v", err)
	}
	j, err := e.Judge(items, Judgement{Number: 1, Level: 3, Version: 1})
	if err != nil || j.Version != 2 {
		t.Fatal(j, err)
	}
	e.Judgements = append(e.Judgements, j)
	if err := e.Finish(items, today); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Judge(items, Judgement{Number: 1, Level: 4, Version: 2}); !errors.Is(err, ErrFinished) {
		t.Fatalf("a finished evaluation changed: %v", err)
	}
}
