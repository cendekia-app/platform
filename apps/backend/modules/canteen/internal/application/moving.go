package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/canteen/internal/domain"
)

type (
	// Entry is one pupil's part of a list.
	Entry struct {
		Student value.ID
		Amount  value.Rupiah
	}
	// Batch is one kind of movement for several pupils.
	Batch struct {
		Kind, Via, Note string
		Entries         []Entry
	}
	// Transfer moves money between pots, always into the caller's hands or to the bank (BR-005).
	Transfer struct {
		Kind   string
		From   *value.ID
		Amount value.Rupiah
	}
)

func (c Caller) movement(kind, key string) d.Movement {
	return d.Movement{ID: value.NewID(), Kind: kind, Key: key, Day: c.Today, Staff: c.Staff, Account: c.Account, At: c.At}
}

// Give records money for or from several pupils, all of them or none (FR-004, FR-005).
func (s *Service) Give(ctx context.Context, b Batch, key string) (bool, error) {
	me, err := s.writer(ctx, MovePocket)
	if err != nil {
		return false, err
	}
	if b.Via == d.Bank && !me.All {
		return false, d.ErrBankOnly
	}
	if (b.Kind == d.Need || b.Kind == d.Returned) && b.Note == "" {
		return false, &d.FieldError{Field: "body.note", Message: "Tulis untuk apa uang ini"}
	}
	ms, err := s.entries(ctx, me, b, key)
	if err != nil {
		return false, err
	}
	replay := false
	err = s.Store.Moving(ctx, func(tx Session) (err error) {
		if err := keeper(ctx, tx, me); err != nil {
			return err
		}
		if replay, err = repeated(ctx, tx, key, ms); replay || err != nil {
			return err
		}
		if err := roomFor(ctx, tx, me.Today, ms); err != nil {
			return err
		}
		return post(ctx, tx, ms...)
	})
	return replay, err
}

func keeper(ctx context.Context, tx Session, me Caller) error {
	rules, err := tx.Rules(ctx)
	if err != nil {
		return err
	}
	return me.keeps(rules)
}

// entries turns a list into movements. A pupil who left only gets money back (FR-017).
func (s *Service) entries(ctx context.Context, me Caller, b Batch, key string) ([]d.Movement, error) {
	students := make([]value.ID, len(b.Entries))
	for i, e := range b.Entries {
		students[i] = e.Student
	}
	known, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return nil, err
	}
	seen := make(map[value.ID]bool, len(students))
	ms := make([]d.Movement, len(b.Entries))
	for i, e := range b.Entries {
		p, ok := known[e.Student]
		if !ok || seen[e.Student] || !p.Active && b.Kind != d.Returned {
			return nil, &d.EntryError{Index: i, Err: d.ErrNotFound}
		}
		seen[e.Student] = true
		m := me.movement(b.Kind, key)
		m.Student, m.Via, m.Note, m.Amount = &students[i], b.Via, b.Note, e.Amount
		if b.Kind == d.Allowance {
			m.Counted = e.Amount
		}
		ms[i] = m
	}
	return ms, nil
}

// repeated reports whether the key recorded exactly this before, and refuses it for anything else (NFR-002).
func repeated(ctx context.Context, tx Session, key string, ms []d.Movement) (bool, error) {
	before, err := tx.ByKey(ctx, key)
	if err != nil || len(before) == 0 {
		return false, err
	}
	same := len(before) == len(ms)
	for _, m := range ms {
		found := false
		for _, b := range before {
			found = found || b.SameAs(m)
		}
		same = same && found
	}
	if !same {
		return false, d.ErrKeyReused
	}
	return true, nil
}

// roomFor checks the limit of money that counts and the ceilings of a deposit (BR-002, BR-003).
func roomFor(ctx context.Context, tx Session, day value.Date, ms []d.Movement) error {
	students := make([]value.ID, len(ms))
	var sum value.Rupiah
	for i, m := range ms {
		students[i] = *m.Student
		sum += m.Amount
	}
	purses, err := tx.Purses(ctx, day, students...)
	if err != nil {
		return err
	}
	for i, m := range ms {
		p := purses[*m.Student]
		if !p.Allows(m.Counted) {
			return &d.EntryError{Index: i, Err: d.ErrLimit}
		}
		if m.Kind == d.Deposit && p.Balance+m.Amount > d.MostPerPupil {
			return &d.EntryError{Index: i, Err: d.ErrBalanceHigh}
		}
	}
	if ms[0].Kind != d.Deposit {
		return nil
	}
	pots, err := tx.Pots(ctx)
	if err != nil {
		return err
	}
	if pots.Pocket+sum > d.MostPerUnit {
		return d.ErrTotalHigh
	}
	return nil
}

// post writes movements and one line in the audit log for each.
func post(ctx context.Context, tx Session, ms ...d.Movement) error {
	if err := tx.Post(ctx, ms); err != nil {
		return err
	}
	for _, m := range ms {
		if err := tx.Record(ctx, Change{Action: "canteen.movement." + m.Kind, Target: "canteen.movement", ID: m.ID, Fields: map[string]any{"amount": m.Amount, "late": m.Late}}); err != nil {
			return err
		}
	}
	return nil
}

// Transfer moves cash between hands or to and from the bank (FR-006).
func (s *Service) Transfer(ctx context.Context, t Transfer, key string) (bool, error) {
	me, err := s.writer(ctx, MovePocket)
	if err != nil {
		return false, err
	}
	if t.Kind != d.Handover && !me.All {
		return false, d.ErrBankOnly
	}
	if (t.Kind == d.Handover) != (t.From != nil) || t.From != nil && *t.From == me.Staff {
		return false, &d.FieldError{Field: "body.fromStaffId", Message: "Pilih dari siapa uangnya"}
	}
	m := me.movement(t.Kind, key)
	m.From, m.Amount = t.From, t.Amount
	return s.once(ctx, key, m, func(tx Session) error { return keeper(ctx, tx, me) })
}

// PayStall lowers what the school owes a stall (FR-014).
func (s *Service) PayStall(ctx context.Context, stall value.ID, via string, amount value.Rupiah, key string) (bool, error) {
	me, err := s.writer(ctx, PayStalls)
	if err != nil {
		return false, err
	}
	m := me.movement(d.StallPayment, key)
	m.Stall, m.Via, m.Amount = &stall, via, amount
	return s.once(ctx, key, m, func(tx Session) error {
		_, err := stallOf(ctx, tx, stall)
		return err
	})
}

// once records a single movement unless the key did so before.
func (s *Service) once(ctx context.Context, key string, m d.Movement, allowed func(Session) error) (bool, error) {
	replay := false
	err := s.Store.Moving(ctx, func(tx Session) (err error) {
		if err := allowed(tx); err != nil {
			return err
		}
		if replay, err = repeated(ctx, tx, key, []d.Movement{m}); replay || err != nil {
			return err
		}
		return post(ctx, tx, m)
	})
	return replay, err
}
