package domain

import (
	"errors"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

func day(t *testing.T, s string) value.Date {
	t.Helper()
	d, err := value.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func whole(t *testing.T) Content {
	return Content{
		AssessedOn: day(t, "2027-01-04"), Strengths: "Lancar berhitung", Needs: "Waktu membaca", Begins: day(t, "2027-01-11"), Review: day(t, "2027-06-11"),
		Goals: []Goal{{Aim: "Membaca satu paragraf"}}, Accommodations: []Accommodation{{Kind: "time", Detail: "Tambah 15 menit"}},
	}
}

func TestContentClean(t *testing.T) {
	today := day(t, "2027-01-05")
	for name, c := range map[string]struct {
		change func(*Content)
		field  string
	}{
		"whole":                     {func(*Content) {}, ""},
		"draft without texts":       {func(c *Content) { c.Strengths, c.Needs, c.Goals, c.Accommodations = "", "", nil, nil }, ""},
		"assessed tomorrow":         {func(c *Content) { c.AssessedOn = today.AddDays(1) }, "body.assessedOn"},
		"review on the first day":   {func(c *Content) { c.Review = c.Begins }, "body.review"},
		"review after a year":       {func(c *Content) { c.Review = c.Begins.AddDays(367) }, "body.review"},
		"goal of spaces":            {func(c *Content) { c.Goals[0].Aim = "  " }, "body.goals[0].aim"},
		"accommodation of no words": {func(c *Content) { c.Accommodations[0].Detail = " " }, "body.accommodations[0].detail"},
	} {
		t.Run(name, func(t *testing.T) {
			content := whole(t)
			c.change(&content)
			out, err := content.Clean(today)
			var field *FieldError
			if c.field == "" {
				if err != nil {
					t.Fatal(err)
				}
				for _, g := range out.Goals {
					if g.ID == (value.ID{}) {
						t.Error("a goal has no ID")
					}
				}
				return
			}
			if !errors.As(err, &field) || field.Field != c.field {
				t.Fatalf("got %v, want a refusal of %s", err, c.field)
			}
		})
	}
}

func TestCleanSeparatesGoalsWithOneID(t *testing.T) {
	content := whole(t)
	id := value.NewID()
	content.Goals = []Goal{{ID: id, Aim: "Satu"}, {ID: id, Aim: "Dua"}}
	out, err := content.Clean(day(t, "2027-01-05"))
	if err != nil || out.Goals[0].ID != id || out.Goals[1].ID == id {
		t.Fatalf("got %v %v", out.Goals, err)
	}
}

func TestNext(t *testing.T) {
	for _, c := range []struct {
		from string
		step Step
		to   string
		err  error
	}{
		{Draft, Share, Shared, nil}, {Shared, Agree, Agreed, nil}, {Shared, Return, Draft, nil},
		{Draft, End, Ended, nil}, {Shared, End, Ended, nil}, {Agreed, End, Ended, nil},
		{Draft, Agree, "", ErrMovedOn}, {Draft, Return, "", ErrMovedOn}, {Shared, Share, "", ErrMovedOn}, {Agreed, Agree, "", ErrMovedOn},
		{Agreed, Return, "", ErrMovedOn}, {Agreed, Share, "", ErrMovedOn}, {Ended, End, "", ErrMovedOn}, {Ended, Agree, "", ErrMovedOn},
	} {
		if to, err := (Plan{State: c.from, Content: whole(t)}).Next(c.step); to != c.to || !errors.Is(err, c.err) {
			t.Errorf("%s from %s: got %q %v, want %q %v", c.step, c.from, to, err, c.to, c.err)
		}
	}
	for name, cut := range map[string]func(*Content){
		"no strengths": func(c *Content) { c.Strengths = "" }, "no needs": func(c *Content) { c.Needs = "" },
		"no goal": func(c *Content) { c.Goals = nil }, "no accommodation": func(c *Content) { c.Accommodations = nil },
	} {
		content := whole(t)
		cut(&content)
		if _, err := (Plan{State: Draft, Content: content}).Next(Share); !errors.Is(err, ErrIncomplete) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestDue(t *testing.T) {
	p := Plan{State: Agreed, Content: whole(t)}
	if p.Due(p.Review.AddDays(-1)) || !p.Due(p.Review) || (Plan{State: Shared, Content: whole(t)}).Due(p.Review) {
		t.Error("only a plan in use is due, from the day of its review")
	}
}
