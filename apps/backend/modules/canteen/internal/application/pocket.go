package application

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

// Service is the canteen for the people who work at the school.
type Service struct {
	Store  Store
	School School
}

type (
	// Purse is a pupil with their pocket money.
	Purse struct {
		Pupil
		d.Purse
	}
	// Pot is cash in somebody's hands. Amount is nil for a colleague's pot that the caller may not see.
	Pot struct {
		Staff  value.ID
		Name   string
		Amount *value.Rupiah
	}
	// Pocket is what a keeper works with.
	Pocket struct {
		Me     value.ID
		Banks  bool // may record what goes through the bank account
		Limit  *value.Rupiah
		Pupils []Purse
		Pots   []Pot
		Moves  []Kept // between pots
		Staff  map[value.ID]string
		Bank   *value.Rupiah
		Owed   *value.Rupiah
	}
	// PupilPocket is one pupil's money with its movements.
	PupilPocket struct {
		Purse
		Movements []Kept
		Staff     map[value.ID]string
		Stalls    map[value.ID]string
	}
	// Settings are the rules with the names of the keepers.
	Settings struct {
		Rules
		Names map[value.ID]string
	}
)

// writer is Caller for somebody who puts their name under money.
func (s *Service) writer(ctx context.Context, permission string) (Caller, error) {
	me, err := s.School.Caller(ctx, permission)
	if err == nil && me.Staff == (value.ID{}) {
		err = d.ErrNoStaff
	}
	return me, err
}

// keeps refuses somebody who does not keep pocket money (FR-001). The treasurer always does, and the principal reads.
func (c Caller) keeps(r Rules) error {
	if c.All || c.Staff != (value.ID{}) && slices.Contains(r.Keepers, c.Staff) {
		return nil
	}
	return d.ErrKeepersOnly
}

func (s *Service) Settings(ctx context.Context) (Settings, error) {
	if _, err := s.School.Caller(ctx, ReadRules); err != nil {
		return Settings{}, err
	}
	var out Settings
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		out.Rules, err = tx.Rules(ctx)
		return err
	}); err != nil {
		return out, err
	}
	var err error
	out.Names, err = s.School.StaffNames(ctx, out.Keepers)
	return out, err
}

// SaveSettings keeps the limit of the school and who keeps pocket money, at version r.Version+1.
func (s *Service) SaveSettings(ctx context.Context, r Rules) error {
	me, err := s.School.Caller(ctx, SetRules)
	if err != nil {
		return err
	}
	for _, id := range r.Keepers {
		if err := s.School.Works(ctx, id, me.Today); err != nil {
			return err
		}
	}
	r.Version++
	return s.Store.Moving(ctx, func(tx Session) error {
		before, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		pots, err := tx.Pots(ctx)
		if err != nil {
			return err
		}
		for _, id := range before.Keepers {
			if !slices.Contains(r.Keepers, id) && pots.Cash[id] > 0 {
				return d.ErrHoldsMoney
			}
		}
		if err := tx.SaveRules(ctx, r, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "canteen.rules.update", Target: "org.unit", ID: me.Unit, Fields: map[string]any{"daily_limit": r.Limit, "keepers": len(r.Keepers)}})
	})
}

// Pocket lists every pupil with a class, and everybody who still has money (FR-015, FR-017).
func (s *Service) Pocket(ctx context.Context) (Pocket, error) {
	me, err := s.School.Caller(ctx, ReadPocket)
	if err != nil {
		return Pocket{}, err
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return Pocket{}, err
	}
	moving, err := s.School.Caller(ctx, MovePocket)
	if err != nil {
		return Pocket{}, err
	}
	out := Pocket{Me: me.Staff, Banks: moving.All}
	var rules Rules
	var purses map[value.ID]d.Purse
	var pots Pots
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if rules, err = tx.Rules(ctx); err != nil {
			return err
		}
		if err := me.keeps(rules); err != nil {
			return err
		}
		if purses, err = tx.Purses(ctx, me.Today); err != nil {
			return err
		}
		if pots, err = tx.Pots(ctx); err != nil {
			return err
		}
		w := Wanted{Between: true, Since: me.At.AddDate(0, 0, -daysShown)}
		if !me.All {
			w.Of = &me.Staff
		}
		out.Moves, err = tx.Movements(ctx, w)
		return err
	}); err != nil {
		return out, err
	}
	out.Limit = rules.Limit
	maps.DeleteFunc(purses, func(id value.ID, p d.Purse) bool { return classes[id] == "" && p.Balance == 0 })
	for id := range classes {
		if _, ok := purses[id]; !ok {
			purses[id] = d.Purse{School: rules.Limit}
		}
	}
	if out.Pupils, err = s.pupils(ctx, purses, classes); err != nil {
		return out, err
	}
	if err := s.pots(ctx, me, rules, pots, &out); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "listPocketMoney", "people.student", ids(out.Pupils))
}

func ids(rows []Purse) []value.ID {
	out := make([]value.ID, len(rows))
	for i, r := range rows {
		out[i] = r.ID
	}
	return out
}

// pupils names whose purses these are. Somebody who left and has nothing is left out.
func (s *Service) pupils(ctx context.Context, purses map[value.ID]d.Purse, classes map[value.ID]string) ([]Purse, error) {
	known, err := s.School.PupilsByID(ctx, slices.Collect(maps.Keys(purses)))
	if err != nil {
		return nil, err
	}
	out := make([]Purse, 0, len(purses))
	for id, p := range purses {
		if x, ok := known[id]; ok && (x.Active || p.Balance > 0) {
			x.Class = classes[id]
			out = append(out, Purse{x, p})
		}
	}
	slices.SortFunc(out, func(a, b Purse) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.ID.String(), b.ID.String()))
	})
	return out, nil
}

// pots lists whose hands hold cash. A keeper sees the names, to take money over, and only their own amount.
func (s *Service) pots(ctx context.Context, me Caller, rules Rules, pots Pots, out *Pocket) error {
	staff := slices.Clone(rules.Keepers)
	for id, amount := range pots.Cash {
		if amount > 0 && !slices.Contains(staff, id) {
			staff = append(staff, id)
		}
	}
	all := slices.Clone(staff)
	for _, m := range out.Moves {
		all = append(all, m.Staff)
		if m.From != nil {
			all = append(all, *m.From)
		}
	}
	names, err := s.School.StaffNames(ctx, all)
	if err != nil {
		return err
	}
	out.Staff = names
	for _, id := range staff {
		p := Pot{Staff: id, Name: names[id]}
		if me.All || id == me.Staff {
			p.Amount = new(pots.Cash[id])
		}
		out.Pots = append(out.Pots, p)
	}
	slices.SortFunc(out.Pots, func(a, b Pot) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.Staff.String(), b.Staff.String()))
	})
	if me.All {
		var owed value.Rupiah
		for _, x := range pots.Owed {
			owed += x
		}
		out.Bank, out.Owed = &pots.Bank, &owed
	}
	return nil
}

// PupilPocket opens one pupil's money (FR-015).
func (s *Service) PupilPocket(ctx context.Context, student value.ID) (PupilPocket, error) {
	me, err := s.School.Caller(ctx, ReadPocket)
	if err != nil {
		return PupilPocket{}, err
	}
	known, err := s.School.PupilsByID(ctx, []value.ID{student})
	if err != nil {
		return PupilPocket{}, err
	}
	p, ok := known[student]
	if !ok {
		return PupilPocket{}, d.ErrNotFound
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return PupilPocket{}, err
	}
	p.Class = classes[student]
	out := PupilPocket{Purse: Purse{Pupil: p}, Stalls: map[value.ID]string{}}
	if err := s.Store.Within(ctx, func(tx Session) error {
		rules, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		if err := me.keeps(rules); err != nil {
			return err
		}
		purses, err := tx.Purses(ctx, me.Today, student)
		if err != nil {
			return err
		}
		out.Purse.Purse = purses[student]
		out.Movements, err = tx.Movements(ctx, Wanted{Student: &student, Since: me.At.AddDate(0, 0, -daysShown)})
		if err != nil {
			return err
		}
		stalls, err := tx.Stalls(ctx)
		for _, x := range stalls {
			out.Stalls[x.ID] = x.Name
		}
		return err
	}); err != nil {
		return out, err
	}
	staff := make([]value.ID, len(out.Movements))
	for i, m := range out.Movements {
		staff[i] = m.Staff
	}
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getPupilPocketMoney", "people.student", []value.ID{student})
}

// SetPupilLimit keeps a limit on the guardian's word (FR-003).
func (s *Service) SetPupilLimit(ctx context.Context, student value.ID, limit *value.Rupiah) error {
	me, err := s.writer(ctx, SetLimit)
	if err != nil {
		return err
	}
	known, err := s.School.PupilsByID(ctx, []value.ID{student})
	if err != nil {
		return err
	}
	if !known[student].Active {
		return d.ErrNotFound
	}
	return s.Store.Within(ctx, func(tx Session) error {
		rules, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		if err := me.keeps(rules); err != nil {
			return err
		}
		if err := tx.SaveLimit(ctx, student, limit, "school", me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, limitChange(student, limit))
	})
}

func limitChange(student value.ID, limit *value.Rupiah) Change {
	return Change{Action: "canteen.limit.update", Target: "people.student", ID: student, Fields: map[string]any{"daily_limit": limit}}
}
