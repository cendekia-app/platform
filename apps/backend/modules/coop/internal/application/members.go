package application

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

type (
	// Settings are the rules with the names of who has a task.
	Settings struct {
		Rules
		Names map[value.ID]string
	}
	// Saver is a member with a name, and what the list shows of them.
	Saver struct {
		Member
		Name, Class string
		Bought      value.Rupiah // this year, less returns
		PaidRegular bool         // this month
	}
	// Person can become a member or buy something. Member is nil for who is none.
	Person struct {
		Staff, Student *value.ID
		Name, Class    string
		Member         *value.ID
		Number         int32
	}
	// Account is one member with everything on record.
	Account struct {
		Saver
		Movements []Kept
		Staff     map[value.ID]string
		Shares    []YearShare
	}
	// Mine is what somebody finds of themself. Task is officer, supervisor, reader or empty.
	Mine struct {
		Task           string
		Entry, Regular value.Rupiah // the usual savings
		Account        *Account
	}
)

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
	out.Names, err = s.School.StaffNames(ctx, slices.Concat(out.Officers, out.Supervisors))
	return out, err
}

// SaveSettings keeps who runs the cooperative and who watches over them, at version r.Version+1 (FR-001).
func (s *Service) SaveSettings(ctx context.Context, r Rules) error {
	me, err := s.School.Caller(ctx, SetRules)
	if err != nil {
		return err
	}
	for i, id := range slices.Concat(r.Officers, r.Supervisors) {
		if i >= len(r.Officers) && slices.Contains(r.Officers, id) {
			return &d.FieldError{Field: "body.supervisorIds", Message: "Pengurus tidak boleh menjadi pengawas"}
		}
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
		for _, id := range before.Officers {
			if !slices.Contains(r.Officers, id) && pots.Cash[id] > 0 {
				return d.ErrHoldsMoney
			}
		}
		if err := tx.SaveRules(ctx, r, me.Account, me.At); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.rules.update", Target: "org.unit", ID: me.Unit, Fields: map[string]any{"officers": len(r.Officers), "supervisors": len(r.Supervisors)}})
	})
}

// Colleagues lists who can get a task.
func (s *Service) Colleagues(ctx context.Context) ([]Colleague, error) {
	me, err := s.School.Caller(ctx, SetRules)
	if err != nil {
		return nil, err
	}
	return s.School.Colleagues(ctx, me.Today)
}

// Savers lists the members of now by number (FR-021).
func (s *Service) Savers(ctx context.Context) ([]Saver, error) {
	var out []Saver
	var me Caller
	if err := s.reading(ctx, func(caller Caller, tx Session) error {
		me = caller
		members, err := tx.Members(ctx)
		if err != nil {
			return err
		}
		out, err = savers(ctx, tx, me, slices.DeleteFunc(members, func(m Member) bool { return m.LeftOn != nil }))
		return err
	}); err != nil {
		return nil, err
	}
	if err := s.name(ctx, me, out); err != nil {
		return nil, err
	}
	ids := make([]value.ID, len(out))
	for i, x := range out {
		ids[i] = x.ID
	}
	return out, s.School.Seen(ctx, "listCoopMembers", "coop.member", ids)
}

// savers adds what members bought this year and whether they paid this month.
func savers(ctx context.Context, tx Session, me Caller, members []Member) ([]Saver, error) {
	bases, err := tx.Bases(ctx, int32(me.Today.MidnightUTC().Year())) //nolint:gosec // a year
	if err != nil {
		return nil, err
	}
	bought := make(map[value.ID]value.Rupiah, len(bases))
	for _, b := range bases {
		bought[b.Member] = b.Purchases
	}
	month := me.Today.MidnightUTC().Day() - 1
	paid, err := tx.Movements(ctx, Wanted{Kinds: []string{d.Regular}, Since: me.Today.AddDays(-month).MidnightUTC().Add(-dayStarts)})
	if err != nil {
		return nil, err
	}
	out := make([]Saver, len(members))
	for i, m := range members {
		out[i] = Saver{Member: m, Bought: bought[m.ID], PaidRegular: slices.ContainsFunc(paid, func(k Kept) bool { return *k.Member == m.ID && k.Corrected != d.Approved })}
	}
	return out, nil
}

// name fills in names and classes.
func (s *Service) name(ctx context.Context, me Caller, out []Saver) error {
	var staff, students []value.ID
	for _, x := range out {
		if x.Staff != nil {
			staff = append(staff, *x.Staff)
		} else {
			students = append(students, *x.Student)
		}
	}
	names, err := s.School.StaffNames(ctx, staff)
	if err != nil {
		return err
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return err
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return err
	}
	for i, x := range out {
		if x.Staff != nil {
			out[i].Name = names[*x.Staff]
		} else {
			out[i].Name, out[i].Class = pupils[*x.Student].Name, classes[*x.Student]
		}
	}
	return nil
}

// People lists who can join or buy: everybody who works here, and every pupil with a class.
func (s *Service) People(ctx context.Context) ([]Person, error) {
	me, err := s.writer(ctx, SellGoods)
	if err != nil {
		return nil, err
	}
	var members []Member
	if err := s.Store.Within(ctx, func(tx Session) (err error) {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		members, err = tx.Members(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	staff, err := s.School.Colleagues(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	classes, err := s.School.Classes(ctx, me.Today)
	if err != nil {
		return nil, err
	}
	students := make([]value.ID, 0, len(classes))
	for id := range classes {
		students = append(students, id)
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return nil, err
	}
	out := make([]Person, 0, len(staff)+len(pupils))
	for _, x := range staff {
		out = append(out, Person{Staff: &x.ID, Name: x.Name})
	}
	for id, x := range pupils {
		if x.Active {
			out = append(out, Person{Student: &id, Name: x.Name, Class: classes[id]})
		}
	}
	belongs(out, members)
	slices.SortFunc(out, func(a, b Person) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Class, b.Class), strings.Compare(id(a.Staff, a.Student).String(), id(b.Staff, b.Student).String()))
	})
	return out, s.School.Seen(ctx, "listCoopPeople", "people.student", students)
}

func id(ids ...*value.ID) value.ID {
	for _, x := range ids {
		if x != nil {
			return *x
		}
	}
	return value.ID{}
}

// belongs marks who is a member now.
func belongs(people []Person, members []Member) {
	at := make(map[value.ID]Member, len(members))
	for _, m := range members {
		if m.LeftOn == nil {
			at[id(m.Staff, m.Student)] = m
		}
	}
	for i, p := range people {
		if m, ok := at[id(p.Staff, p.Student)]; ok {
			people[i].Member, people[i].Number = &m.ID, m.Number
		}
	}
}

// Account opens one member, also one who left.
func (s *Service) Account(ctx context.Context, member value.ID) (Account, error) {
	var out Account
	var me Caller
	if err := s.reading(ctx, func(caller Caller, tx Session) (err error) {
		me = caller
		out, err = account(ctx, tx, me, func(m Member) bool { return m.ID == member })
		return err
	}); err != nil {
		return out, err
	}
	if err := s.finish(ctx, me, &out); err != nil {
		return out, err
	}
	return out, s.School.Seen(ctx, "getCoopMember", "coop.member", []value.ID{member})
}

func account(ctx context.Context, tx Session, me Caller, wanted func(Member) bool) (Account, error) {
	all, err := tx.Members(ctx)
	if err != nil {
		return Account{}, err
	}
	i := slices.IndexFunc(all, wanted)
	if i < 0 {
		return Account{}, d.ErrNotFound
	}
	rows, err := savers(ctx, tx, me, all[i:i+1])
	if err != nil {
		return Account{}, err
	}
	out := Account{Saver: rows[0]}
	if out.Movements, err = tx.Movements(ctx, Wanted{Member: &out.ID, Since: me.At.AddDate(-1, 0, 0)}); err != nil {
		return out, err
	}
	out.Shares, err = tx.SharesOf(ctx, out.ID)
	return out, err
}

func (s *Service) finish(ctx context.Context, me Caller, out *Account) error {
	one := []Saver{out.Saver}
	if err := s.name(ctx, me, one); err != nil {
		return err
	}
	out.Saver = one[0]
	var err error
	out.Staff, err = s.School.StaffNames(ctx, recorders(out.Movements))
	return err
}

func recorders(rows []Kept) []value.ID {
	staff := make([]value.ID, 0, len(rows))
	for _, m := range rows {
		staff = append(staff, m.Staff)
		if m.From != nil {
			staff = append(staff, *m.From)
		}
	}
	return staff
}

// Mine shows somebody their own membership, and says which task they have.
func (s *Service) Mine(ctx context.Context) (Mine, error) {
	me, err := s.School.Caller(ctx, ReadMine)
	if err != nil {
		return Mine{}, err
	}
	book, err := s.School.Caller(ctx, ReadBook)
	if err != nil {
		return Mine{}, err
	}
	var out Mine
	var own Account
	err = s.Store.Within(ctx, func(tx Session) error {
		rules, err := tx.Rules(ctx)
		if err != nil {
			return err
		}
		out.Entry, out.Regular = rules.Entry, rules.Regular
		switch {
		case me.has(rules.Officers):
			out.Task = "officer"
		case me.has(rules.Supervisors):
			out.Task = "supervisor"
		case book.All:
			out.Task = "reader"
		}
		own, err = account(ctx, tx, me, func(m Member) bool { return m.LeftOn == nil && m.Staff != nil && *m.Staff == me.Staff })
		return err
	})
	if me.Staff == (value.ID{}) || isNone(err) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Account = &own
	return out, s.finish(ctx, me, &own)
}

// Join makes somebody a member (FR-002).
func (s *Service) Join(ctx context.Context, m Member) (Member, error) {
	me, err := s.writer(ctx, ManageMembers)
	if err != nil {
		return m, err
	}
	if (m.Staff == nil) == (m.Student == nil) {
		return m, &d.FieldError{Field: "body.staffId", Message: "Pilih satu orang"}
	}
	if m.Staff != nil {
		m.AgreedOn = nil
		if err := s.School.Works(ctx, *m.Staff, me.Today); err != nil {
			return m, err
		}
	} else {
		pupils, err := s.School.PupilsByID(ctx, []value.ID{*m.Student})
		if err != nil {
			return m, err
		}
		if !pupils[*m.Student].Active {
			return m, d.ErrNotFound
		}
		if m.AgreedOn == nil || m.AgreedOn.After(me.Today) {
			return m, &d.FieldError{Field: "body.guardianAgreedOn", Message: "Isi tanggal wali menyetujui"}
		}
	}
	m.ID, m.JoinedOn = value.NewID(), me.Today
	return m, s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		if m.Number, err = tx.AddMember(ctx, m, me.Account); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.member.create", Target: "coop.member", ID: m.ID, Fields: map[string]any{"pupil": m.Student != nil}})
	})
}

// Leave pays back everything a member saved and ends the membership (FR-003).
func (s *Service) Leave(ctx context.Context, member value.ID, via, key string) (bool, error) {
	me, err := s.writer(ctx, ManageMembers)
	if err != nil {
		return false, err
	}
	m := me.movement(d.Leaving, key, 1)
	m.Member, m.Via = &member, via
	same := func(before []d.Movement) bool {
		return before[0].Kind == d.Leaving && *before[0].Member == member && before[0].Via == via
	}
	return s.once(ctx, me, key, same, func(tx Session) error {
		x, err := memberOf(ctx, tx, member)
		if err != nil {
			return err
		}
		m.Saved, m.Amount = x.Savings, x.Total()
		if err := post(ctx, tx, m); err != nil {
			return err
		}
		return tx.EndMember(ctx, member, me.Today, me.Account)
	})
}

// memberOf answers ErrNotFound for somebody who is no member now.
func memberOf(ctx context.Context, tx Session, member value.ID) (Member, error) {
	all, err := tx.Members(ctx)
	if err != nil {
		return Member{}, err
	}
	i := slices.IndexFunc(all, func(m Member) bool { return m.ID == member && m.LeftOn == nil })
	if i < 0 {
		return Member{}, d.ErrNotFound
	}
	return all[i], nil
}
