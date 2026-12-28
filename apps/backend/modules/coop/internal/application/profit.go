package application

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/coop/internal/domain"
)

type (
	// Year is what happened in a year and how its profit was divided, if it was.
	Year struct {
		Year int32
		Sums
		Funds     []Fund
		Division  *d.Division
		Members   map[value.ID]Saver // of the division
		Staff     map[value.ID]string
		Open      bool // can be divided now
		MayDecide bool
		Me        value.ID
	}
)

func yearOf(day value.Date) int32 { return int32(day.MidnightUTC().Year()) } //nolint:gosec // a year

// Year shows a year for the members' meeting (FR-017).
func (s *Service) Year(ctx context.Context, year int32) (Year, error) {
	out := Year{Year: year, Members: map[value.ID]Saver{}}
	var me Caller
	var members []Member
	if err := s.reading(ctx, func(caller Caller, tx Session) (err error) {
		me = caller
		out.Me, out.MayDecide = me.Staff, me.Staff != (value.ID{}) && me.may(ctx, tx, Caller.watches) == nil
		if out.Sums, err = tx.Sums(ctx, year); err != nil {
			return err
		}
		if out.Funds, err = tx.Funds(ctx); err != nil {
			return err
		}
		x, err := tx.Division(ctx, year)
		if err == nil {
			out.Division = &x
		} else if !errors.Is(err, d.ErrNotFound) {
			return err
		}
		members, err = tx.Members(ctx)
		return err
	}); err != nil {
		return out, err
	}
	for i, f := range out.Funds {
		out.Funds[i].Amount = out.Pots.Funds[f.ID]
	}
	out.Open = year == yearOf(me.Today)-1 && out.Result > 0 && (out.Division == nil || out.Division.ApprovedAt == nil)
	if out.Division == nil {
		return out, nil
	}
	return out, s.nameDivision(ctx, me, members, &out)
}

func (s *Service) nameDivision(ctx context.Context, me Caller, members []Member, out *Year) error {
	rows := make([]Saver, 0, len(out.Division.Shares))
	seen := make([]value.ID, 0, len(out.Division.Shares))
	for _, m := range members {
		if slices.ContainsFunc(out.Division.Shares, func(x d.Share) bool { return x.Member == m.ID }) {
			rows, seen = append(rows, Saver{Member: m}), append(seen, m.ID)
		}
	}
	if err := s.name(ctx, me, rows); err != nil {
		return err
	}
	for _, r := range rows {
		out.Members[r.ID] = r
	}
	staff := []value.ID{out.Division.PreparedBy}
	if out.Division.ApprovedBy != nil {
		staff = append(staff, *out.Division.ApprovedBy)
	}
	var err error
	if out.Staff, err = s.School.StaffNames(ctx, staff); err != nil {
		return err
	}
	return s.School.Seen(ctx, "getCoopYear", "coop.member", seen)
}

// calculate works out who gets what of the profit of last year (FR-018).
func calculate(ctx context.Context, tx Session, me Caller, year int32, parts []d.Part) (d.Division, error) {
	out := d.Division{Year: year, PreparedBy: me.Staff, PreparedAt: me.At}
	if year != yearOf(me.Today)-1 {
		return out, d.ErrYearOpen
	}
	sums, err := tx.Sums(ctx, year)
	if err != nil {
		return out, err
	}
	if out.Amount = sums.Result; out.Amount <= 0 {
		return out, d.ErrNoProfit
	}
	bases, err := tx.Bases(ctx, year)
	if err != nil {
		return out, err
	}
	out.Parts, out.Shares, err = d.Divide(out.Amount, parts, bases)
	return out, err
}

// PrepareProfit keeps a division until somebody else approves it.
func (s *Service) PrepareProfit(ctx context.Context, year int32, parts []d.Part) error {
	me, err := s.writer(ctx, PrepareProfit)
	if err != nil {
		return err
	}
	if err := d.CheckParts(parts); err != nil {
		return err
	}
	return s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.runs); err != nil {
			return err
		}
		if before, err := tx.Division(ctx, year); err == nil && before.ApprovedAt != nil {
			return d.ErrDivided
		} else if err != nil && !isNone(err) {
			return err
		}
		x, err := calculate(ctx, tx, me, year, parts)
		if err != nil {
			return err
		}
		if err := tx.SaveDivision(ctx, x); err != nil {
			return err
		}
		return tx.Record(ctx, Change{Action: "coop.profit.create", Target: "org.unit", ID: me.Unit, Fields: map[string]any{"year": year, "amount": x.Amount, "members": len(x.Shares)}})
	})
}

// ApproveProfit gives the shares out as the meeting decided (FR-019). amount is what the approver saw.
func (s *Service) ApproveProfit(ctx context.Context, year, version int32, meeting value.Date, amount value.Rupiah) error {
	me, err := s.writer(ctx, ApproveProfit)
	if err != nil {
		return err
	}
	if yearOf(meeting) <= year || meeting.After(me.Today) {
		return &d.FieldError{Field: "body.meetingOn", Message: "Isi tanggal rapat anggota yang sudah berlangsung"}
	}
	return s.Store.Moving(ctx, func(tx Session) error {
		if err := me.may(ctx, tx, Caller.watches); err != nil {
			return err
		}
		x, err := tx.Division(ctx, year)
		if err != nil {
			return err
		}
		if x.ApprovedAt != nil {
			return d.ErrDivided
		}
		if x.PreparedBy == me.Staff {
			return d.ErrOwnRequest
		}
		if x.Version != version {
			return d.ErrProfitChanged
		}
		now, err := calculate(ctx, tx, me, year, x.Parts)
		if err != nil {
			return err
		}
		if now.Amount != amount || now.Amount != x.Amount || !slices.Equal(now.Shares, x.Shares) {
			return d.ErrProfitChanged
		}
		m := me.movement(d.Profit, fmt.Sprintf("profit-%d", year), 1)
		if m.Amount, m.Shares, m.Funds, err = given(ctx, tx, x); err != nil {
			return err
		}
		if err := post(ctx, tx, m); err != nil {
			return err
		}
		x.MeetingOn, x.ApprovedBy, x.ApprovedAt = &meeting, &me.Staff, &me.At
		return tx.ApproveDivision(ctx, x, m.ID)
	})
}

// given sums what each member and each fund gets.
func given(ctx context.Context, tx Session, x d.Division) (value.Rupiah, map[value.ID]value.Rupiah, map[value.ID]value.Rupiah, error) {
	shares, funds := make(map[value.ID]value.Rupiah, len(x.Shares)), map[value.ID]value.Rupiah{}
	for _, s := range x.Shares {
		shares[s.Member] = s.Total()
	}
	for _, p := range x.Parts {
		if p.Kind != d.ToFund || p.Amount == 0 {
			continue
		}
		fund, err := tx.Fund(ctx, p.Name)
		if err != nil {
			return 0, nil, nil, err
		}
		funds[fund] += p.Amount
	}
	return x.Amount, shares, funds, nil
}
