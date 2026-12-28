package application

import (
	"context"
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/library/internal/domain"
)

// RulesView is the lending rules with whether the caller may change them.
type RulesView struct {
	d.Rules
	CanEdit bool
}

// Rules reads the school's lending rules, or those it starts with.
func (s *Service) Rules(ctx context.Context) (RulesView, error) {
	me, err := s.School.Caller(ctx, writeRules)
	if err != nil {
		return RulesView{}, err
	}
	out := RulesView{CanEdit: me.runs()}
	err = s.Store.Lending(ctx, false, func(tx Lending) (e error) {
		out.Rules, e = tx.Rules(ctx, false)
		return e
	})
	return out, err
}

// SaveRules changes the rules. Loans that exist keep their due date.
func (s *Service) SaveRules(ctx context.Context, version int32, r d.Rules) (RulesView, error) {
	if _, err := s.librarian(ctx, writeRules); err != nil {
		return RulesView{}, err
	}
	err := s.Store.Lending(ctx, true, func(tx Lending) error {
		old, err := tx.Rules(ctx, true)
		if err != nil {
			return err
		}
		if old.Version != version {
			return &d.VersionError{Current: old.Version}
		}
		r.Version = old.Version + 1
		if err := tx.SaveRules(ctx, r); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.rules.update", Target: "library.rules", ID: value.NewID(), Fields: map[string]any{
			"pupilBooks": r.Pupils.Books, "pupilDays": r.Pupils.Days, "staffBooks": r.Staff.Books, "staffDays": r.Staff.Days,
		}})
	})
	if err != nil {
		return RulesView{}, err
	}
	return RulesView{Rules: r, CanEdit: true}, nil
}

// Reader is a borrower as the desk sees them. Left tells that they no longer are at the school.
type Reader struct {
	d.Borrower
	Name, NIS, Class string
	Left             bool
}

// Account is a reader with the books they have, first due first, and how many more they may take.
type Account struct {
	Reader
	Loans []LoanView
	Room  int32
	// Renewable are the loans that can be extended today.
	Renewable []value.ID
}

// LoanView is a loan with who has the book and how late it is.
type LoanView struct {
	Lent
	Reader   Reader
	LateDays int32
}

// Directory is who may borrow: classes, the pupils of one of them, and staff.
type Directory struct {
	Classes []Class
	Pupils  []Pupil
	Staff   []Colleague
}

// People lists classes and staff, and the pupils of a class.
func (s *Service) People(ctx context.Context, class value.ID) (Directory, error) {
	me, err := s.librarian(ctx, readLoans)
	if err != nil {
		return Directory{}, err
	}
	out := Directory{}
	if out.Classes, err = s.School.Classes(ctx, me.Today); err != nil {
		return out, err
	}
	if out.Staff, err = s.School.Colleagues(ctx, me.Today); err != nil || class == (value.ID{}) {
		return out, err
	}
	pupils, err := s.School.Pupils(ctx, class, me.Today)
	out.Pupils = slices.DeleteFunc(pupils, func(p Pupil) bool { return !p.Active })
	return out, err
}

// readers names borrowers. One the school no longer knows has an empty name.
func (s *Service) readers(ctx context.Context, on value.Date, who []d.Borrower) (map[d.Borrower]Reader, error) {
	out := make(map[d.Borrower]Reader, len(who))
	if len(who) == 0 {
		return out, nil
	}
	var students []value.ID
	someStaff := false
	for _, b := range who {
		if b.Staff == (value.ID{}) {
			students = append(students, b.Student)
		} else {
			someStaff = true
		}
	}
	pupils, err := s.School.PupilsByID(ctx, students)
	if err != nil {
		return nil, err
	}
	classes := map[value.ID]Class{}
	if len(students) > 0 {
		if classes, err = s.School.Placements(ctx, on); err != nil {
			return nil, err
		}
	}
	names, working := map[value.ID]string{}, map[value.ID]bool{}
	if someStaff {
		if names, working, err = s.staff(ctx, on, who); err != nil {
			return nil, err
		}
	}
	for _, b := range who {
		if b.Staff != (value.ID{}) {
			out[b] = Reader{Borrower: b, Name: names[b.Staff], Left: !working[b.Staff]}
			continue
		}
		p := pupils[b.Student]
		out[b] = Reader{Borrower: b, Name: p.Name, NIS: p.NIS, Class: classes[b.Student].Name, Left: !p.Active}
	}
	return out, nil
}

func (s *Service) staff(ctx context.Context, on value.Date, who []d.Borrower) (map[value.ID]string, map[value.ID]bool, error) {
	var ids []value.ID
	for _, b := range who {
		if b.Staff != (value.ID{}) {
			ids = append(ids, b.Staff)
		}
	}
	names, err := s.School.StaffNames(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	colleagues, err := s.School.Colleagues(ctx, on)
	if err != nil {
		return nil, nil, err
	}
	working := make(map[value.ID]bool, len(colleagues))
	for _, c := range colleagues {
		working[c.ID] = true
	}
	return names, working, nil
}

func (s *Service) reader(ctx context.Context, on value.Date, b d.Borrower) (Reader, error) {
	found, err := s.readers(ctx, on, []d.Borrower{b})
	if err == nil && found[b].Name == "" {
		err = d.ErrNotFound
	}
	return found[b], err
}

// FindReader opens a borrower by card, or by who they are. A blocked card opens nothing, because someone else may hold it.
func (s *Service) FindReader(ctx context.Context, card string, b d.Borrower) (Account, error) {
	me, err := s.librarian(ctx, readLoans)
	if err != nil {
		return Account{}, err
	}
	if card != "" {
		owner, err := s.School.Card(ctx, card)
		if err != nil {
			return Account{}, err
		}
		if owner.Blocked {
			return Account{}, d.ErrCardBlocked
		}
		b = d.Borrower{Student: owner.Student}
	}
	return s.account(ctx, me, b)
}

func (s *Service) account(ctx context.Context, me Person, b d.Borrower) (Account, error) {
	who, err := s.reader(ctx, me.Today, b)
	if err != nil {
		return Account{}, err
	}
	out := Account{Reader: who}
	err = s.Store.Lending(ctx, false, func(tx Lending) error {
		rules, err := tx.Rules(ctx, false)
		if err != nil {
			return err
		}
		open, err := tx.OpenLoans(ctx, b, false)
		if err != nil {
			return err
		}
		out.Loans, out.Renewable = make([]LoanView, len(open)), []value.ID{}
		out.Room = max(rules.For(b).Books-int32(len(open)), 0) //nolint:gosec // a person has few books
		for i, l := range open {
			out.Loans[i] = LoanView{Lent: l, Reader: who, LateDays: l.LateDays(me.Today)}
			if _, err := l.Renew(rules.For(b), me.Today); err == nil && !who.Left {
				out.Renewable = append(out.Renewable, l.ID)
			}
		}
		return nil
	})
	return out, err
}

// Request is a copy somebody wants to take. Anyway tells that the librarian decided to lend it in spite of the limit or a late book.
type Request struct {
	Borrower d.Borrower
	Code     string
	DueOn    value.Date // zero for the day that follows from the rules
	Anyway   bool
}

// Lend records a loan and answers with the borrower's account.
func (s *Service) Lend(ctx context.Context, key string, r Request) (Account, bool, error) {
	me, err := s.librarian(ctx, writeLoans)
	if err != nil {
		return Account{}, false, err
	}
	code, ok := d.Code(r.Code)
	if !ok {
		return Account{}, false, d.ErrCopyUnknown
	}
	who, err := s.reader(ctx, me.Today, r.Borrower)
	if err != nil {
		return Account{}, false, err
	}
	if who.Left {
		return Account{}, false, d.ErrBorrowerLeft
	}
	request, err := submission(key, r.Borrower, code, r.DueOn.String(), r.Anyway)
	if err != nil {
		return Account{}, false, err
	}
	var replay bool
	err = s.Store.Lending(ctx, true, func(tx Lending) error {
		var checkErr error
		replay, checkErr = tx.LoanRecorded(ctx, me.Staff, request)
		if checkErr != nil || replay {
			return checkErr
		}
		return lend(ctx, tx, me, request, r, code)
	})
	if err != nil {
		return Account{}, false, err
	}
	out, err := s.account(ctx, me, r.Borrower)
	return out, replay, err
}

// lend checks the copy first, because the librarian holds it, and then the borrower.
func lend(ctx context.Context, tx Lending, me Person, request Submission, r Request, code string) error {
	c, err := tx.CopyByCode(ctx, code)
	if err != nil {
		return err
	}
	if _, err := tx.OpenLoan(ctx, c.ID); !errors.Is(err, d.ErrNotFound) {
		if err == nil {
			err = d.ErrCopyOut
		}
		return err
	}
	book, err := tx.Book(ctx, c.Book, false)
	if err != nil {
		return err
	}
	if c.State != d.Available || !book.Lendable {
		return d.ErrNotLendable
	}
	rules, err := tx.Rules(ctx, false)
	if err != nil {
		return err
	}
	allowance := rules.For(r.Borrower)
	due, err := allowance.Due(me.Today, r.DueOn)
	if err != nil {
		return err
	}
	open, err := tx.OpenLoans(ctx, r.Borrower, true)
	if err != nil {
		return err
	}
	loans := make([]d.Loan, len(open))
	for i, l := range open {
		loans[i] = l.Loan
	}
	refused := allowance.MayBorrow(d.Stand(loans, me.Today))
	if refused != nil && !r.Anyway {
		return refused
	}
	loan := d.Loan{ID: value.NewID(), Copy: c.ID, Book: c.Book, Borrower: r.Borrower, BorrowedOn: me.Today, DueOn: due, LentBy: me.Staff, Version: 1}
	if err := tx.AddLoan(ctx, loan, request); err != nil {
		return err
	}
	return tx.Record(ctx, Change{Action: "library.loan.create", Target: "library.loan", ID: loan.ID, Fields: map[string]any{"dueOn": due.String(), "againstRules": refused != nil}})
}

// Return ends the loan of a copy, whoever brings it.
func (s *Service) Return(ctx context.Context, raw string) (LoanView, error) {
	me, err := s.librarian(ctx, writeLoans)
	if err != nil {
		return LoanView{}, err
	}
	code, ok := d.Code(raw)
	if !ok {
		return LoanView{}, d.ErrCopyUnknown
	}
	var done Lent
	err = s.Store.Lending(ctx, true, func(tx Lending) error {
		c, err := tx.CopyByCode(ctx, code)
		if err != nil {
			return err
		}
		open, err := tx.OpenLoan(ctx, c.ID)
		if errors.Is(err, d.ErrNotFound) {
			return d.ErrNotOut
		}
		if err != nil {
			return err
		}
		if done, err = tx.Loan(ctx, open.ID); err != nil {
			return err
		}
		done.EndedAt, done.Outcome, done.Version = me.At, d.Returned, done.Version+1
		if err := tx.SaveLoan(ctx, done.Loan); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.loan.end", Target: "library.loan", ID: done.ID, Fields: map[string]any{"status": d.Returned}})
	})
	if err != nil {
		return LoanView{}, err
	}
	return s.view(ctx, me, done)
}

func (s *Service) view(ctx context.Context, me Person, l Lent) (LoanView, error) {
	found, err := s.readers(ctx, me.Today, []d.Borrower{l.Borrower})
	return LoanView{Lent: l, Reader: found[l.Borrower], LateDays: l.LateDays(me.Today)}, err
}

// Renew extends a loan by the rules.
func (s *Service) Renew(ctx context.Context, id value.ID, version int32) (LoanView, error) {
	me, err := s.librarian(ctx, writeLoans)
	if err != nil {
		return LoanView{}, err
	}
	var out Lent
	err = s.Store.Lending(ctx, true, func(tx Lending) error {
		if out, err = tx.Loan(ctx, id); err != nil {
			return err
		}
		if out.Version != version {
			return &d.VersionError{Current: out.Version}
		}
		rules, err := tx.Rules(ctx, false)
		if err != nil {
			return err
		}
		if out.Loan, err = out.Renew(rules.For(out.Borrower), me.Today); err != nil {
			return err
		}
		out.Version++
		if err := tx.SaveLoan(ctx, out.Loan); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "library.loan.renew", Target: "library.loan", ID: id, Fields: map[string]any{"dueOn": out.DueOn.String()}})
	})
	if err != nil {
		return LoanView{}, err
	}
	return s.view(ctx, me, out)
}

// LoansQuery selects open loans. Class and OnlyStaff exclude each other.
type LoansQuery struct {
	Late, OnlyStaff bool
	Class, After    value.ID
	Limit           int
}

// LoanPage is open loans, first due first, with how many there are in the whole school.
type LoanPage struct {
	Items []LoanView
	More  bool
	Total d.Standing
}

// Loans lists the books that are out.
func (s *Service) Loans(ctx context.Context, q LoansQuery) (LoanPage, error) {
	me, err := s.librarian(ctx, readLoans)
	if err != nil {
		return LoanPage{}, err
	}
	f := LoanFilter{OnlyStaff: q.OnlyStaff, After: q.After, Limit: q.Limit + 1}
	if q.Late {
		f.LateOn = me.Today
	}
	if q.Class != (value.ID{}) {
		pupils, err := s.School.Pupils(ctx, q.Class, me.Today)
		if err != nil {
			return LoanPage{}, err
		}
		f.Students = make([]value.ID, len(pupils))
		for i, p := range pupils {
			f.Students[i] = p.ID
		}
	}
	var rows []Lent
	out := LoanPage{}
	if err := s.Store.Lending(ctx, false, func(tx Lending) (e error) {
		if rows, e = tx.Loans(ctx, f); e == nil {
			out.Total, e = tx.CountLoans(ctx, me.Today)
		}
		return e
	}); err != nil {
		return LoanPage{}, err
	}
	if out.More = len(rows) > q.Limit; out.More {
		rows = rows[:q.Limit]
	}
	who := make([]d.Borrower, len(rows))
	for i, l := range rows {
		who[i] = l.Borrower
	}
	found, err := s.readers(ctx, me.Today, who)
	if err != nil {
		return LoanPage{}, err
	}
	out.Items = make([]LoanView, len(rows))
	for i, l := range rows {
		out.Items[i] = LoanView{Lent: l, Reader: found[l.Borrower], LateDays: l.LateDays(me.Today)}
	}
	return out, nil
}
