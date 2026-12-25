package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/engines/ledger"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/accounting/internal/domain"
)

// officeLevel is the unit of a foundation that asks the others for contributions.
const officeLevel = "office"

// MonthDue is one month of a contribution. Due is nil when only the school can work it out, from its own fees.
type MonthDue struct {
	Month          value.Date
	Due            *value.Rupiah
	Sent, Received value.Rupiah
}

// ContributionView is a contribution as the office or the school sees it.
type ContributionView struct {
	d.Contribution
	Out    bool
	Other  Unit
	Months []MonthDue
}

// ContributionPage is what a unit pays or asks.
type ContributionPage struct {
	Items []ContributionView
	// Schools can be asked. Empty in a unit that is not an office.
	Schools []Unit
	Today   value.Date
}

// Contributions works out the months of every contribution of the unit.
func (s *Service) Contributions(ctx context.Context) (ContributionPage, error) {
	out := ContributionPage{Items: []ContributionView{}, Schools: []Unit{}}
	me, units, err := s.among(ctx)
	if err != nil {
		return out, err
	}
	out.Today = me.Today
	if units[me.Unit].Level == officeLevel {
		for _, u := range units {
			if u.ID != me.Unit {
				out.Schools = append(out.Schools, u)
			}
		}
	}
	var paid []Paid
	if err := s.Store.Contributions(ctx, false, func(tx Contributions) error {
		rows, err := tx.Contributions(ctx)
		if err != nil {
			return err
		}
		for _, c := range rows {
			out.Items = append(out.Items, contributionView(c, me, units))
		}
		paid, err = tx.Paid(ctx)
		return err
	}); err != nil {
		return out, err
	}
	fees, err := s.feesByMonth(ctx, me, out.Items)
	if err != nil {
		return out, err
	}
	for i := range out.Items {
		out.Items[i].work(me.Today, fees, paid)
	}
	return out, nil
}

func contributionView(c d.Contribution, me Person, units map[value.ID]Unit) ContributionView {
	if c.School == me.Unit {
		return ContributionView{Contribution: c, Out: true, Other: units[c.Office]}
	}
	return ContributionView{Contribution: c, Other: units[c.School]}
}

func (v *ContributionView) work(today value.Date, fees map[value.Date]value.Rupiah, paid []Paid) {
	v.Months = []MonthDue{}
	for _, m := range v.Contribution.Months(today) {
		row := MonthDue{Month: m}
		if v.Out || v.Share == 0 {
			row.Due = new(v.Due(fees[m]))
		}
		for _, p := range paid {
			if p.ContributionMonth == (d.ContributionMonth{Contribution: v.ID, Month: m}) {
				row.Sent, row.Received = p.Sent, p.Received
			}
		}
		v.Months = append(v.Months, row)
	}
}

// feesByMonth is what families paid in each month that a share is asked of. A unit that only pays fixed amounts reads nothing.
func (s *Service) feesByMonth(ctx context.Context, me Person, items []ContributionView) (map[value.Date]value.Rupiah, error) {
	from := me.Today
	for _, v := range items {
		if months := v.Contribution.Months(me.Today); v.Out && v.Share > 0 && len(months) > 0 && months[len(months)-1].Before(from) {
			from = months[len(months)-1]
		}
	}
	out := map[value.Date]value.Rupiah{}
	if from == me.Today {
		return out, nil
	}
	sums, err := s.Finance.Sums(ctx, from, me.Today)
	if err != nil {
		return out, err
	}
	for _, sum := range sums {
		if sum.Source == string(ledger.SourceFeePayment) && sum.Kind == ledger.KindFeeReceivable && !sum.Day.Before(from) {
			out[d.MonthStart(sum.Day)] -= sum.Amount
		}
	}
	return out, nil
}

// AddContribution asks a school for a monthly amount. Only the office of a foundation asks.
func (s *Service) AddContribution(ctx context.Context, key string, t d.ContributionText) (ContributionView, bool, error) {
	me, units, err := s.among(ctx)
	if err != nil {
		return ContributionView{}, false, err
	}
	if units[me.Unit].Level != officeLevel {
		return ContributionView{}, false, d.ErrNotOffice
	}
	if t, err = t.Clean(); err != nil {
		return ContributionView{}, false, err
	}
	if _, known := units[t.School]; !known || t.School == me.Unit {
		return ContributionView{}, false, &d.FieldError{Field: "body.schoolId", Message: "Pilih lembaga di yayasan ini"}
	}
	c, added := d.Contribution{ID: value.NewID(), Office: me.Unit, ContributionText: t, Version: 1}, false
	err = s.Store.Contributions(ctx, true, func(tx Contributions) error {
		id, fresh, err := tx.AddContribution(ctx, c, key)
		if err != nil {
			return err
		}
		if added = fresh; fresh {
			return tx.Record(ctx, contributionChange("ask", c))
		}
		if c, err = tx.Contribution(ctx, id); err == nil && c.ContributionText != t {
			err = d.ErrKeyReused
		}
		return err
	})
	v := contributionView(c, me, units)
	v.work(me.Today, nil, nil)
	return v, !added, err
}

// EndContribution stops a request after a month.
func (s *Service) EndContribution(ctx context.Context, id value.ID, read int32, last value.Date) (ContributionView, error) {
	me, units, err := s.among(ctx)
	if err != nil {
		return ContributionView{}, err
	}
	var c d.Contribution
	var paid []Paid
	err = s.Store.Contributions(ctx, true, func(tx Contributions) error {
		if c, err = tx.Contribution(ctx, id); err != nil {
			return err
		}
		if c.Office != me.Unit {
			return d.ErrNotOffice
		}
		if err := atVersion(c.Version, read); err != nil {
			return err
		}
		if paid, err = tx.Paid(ctx); err != nil {
			return err
		}
		if err := c.End(last, lastPaid(paid, id)); err != nil {
			return err
		}
		if err := tx.SaveContribution(ctx, c); err != nil {
			return err
		}
		return tx.Record(ctx, contributionChange("end", c))
	})
	v := contributionView(c, me, units)
	v.work(me.Today, nil, paid)
	return v, err
}

func lastPaid(paid []Paid, id value.ID) *value.Date {
	var last *value.Date
	for _, p := range paid {
		if p.Contribution == id && (last == nil || p.Month.After(*last)) {
			last = &p.Month
		}
	}
	return last
}

func contributionChange(done string, c d.Contribution) Change {
	return Change{Action: "accounting.contribution." + done, Target: "accounting.contribution", ID: c.ID, Fields: map[string]any{"firstMonth": c.First.String()}}
}
