package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

var (
	ErrInvalid   = errors.New("invalid meal details")
	ErrDuplicate = errors.New("duplicate service")
	ErrStage     = errors.New("wrong service date or stage")
	ErrPending   = errors.New("outstanding handoffs")
	ErrShortage  = errors.New("insufficient portions")
)

func Monday(day value.Date) value.Date { return day.AddDays(-(int(day.Weekday()) + 6) % 7) }

func (p Portions) valid() bool {
	return p.Regular >= 0 && p.Special >= 0 && p.Regular <= 100000 && p.Special <= 100000
}
func (p Portions) covers(q Portions) bool { return p.Regular >= q.Regular && p.Special >= q.Special }
func (p Portions) less(q Portions) Portions {
	return Portions{p.Regular - q.Regular, p.Special - q.Special}
}

func (s MealService) open() bool { return s.Cancellation == nil && s.Closing == nil }

func (s *MealService) Schedule(day value.Date, duty value.ID, plan MealPlan, names map[value.ID]string) error {
	if !s.open() || s.Receipt != nil || plan.Day.Before(day) {
		return ErrStage
	}
	if strings.TrimSpace(plan.Menu) == "" || len(plan.Classes) == 0 || len(plan.Classes) > 250 {
		return ErrInvalid
	}
	switch plan.Source {
	case "mbg":
		if strings.TrimSpace(plan.Supplier) == "" {
			return ErrInvalid
		}
	case "kitchen":
		if plan.Supplier != "" {
			return ErrInvalid
		}
	default:
		return ErrInvalid
	}
	switch plan.Slot {
	case "dawn", "breakfast", "lunch", "snack", "dinner", "iftar":
	default:
		return ErrInvalid
	}
	groups, err := allocations(plan, names)
	if err != nil {
		return err
	}
	if s.ID == (value.ID{}) {
		s.ID = value.NewID()
		s.Duty = duty
	}
	s.Plan, s.Groups = plan, groups
	return nil
}

func allocations(plan MealPlan, names map[value.ID]string) ([]MealGroup, error) {
	groups := make([]MealGroup, 0, len(plan.Classes))
	seen := make(map[value.ID]bool, len(plan.Classes))
	for _, c := range plan.Classes {
		if names[c.Group] == "" || seen[c.Group] || !c.Count.valid() || c.Count == (Portions{}) {
			return nil, ErrInvalid
		}
		if c.Count.Special > 0 && strings.TrimSpace(plan.Alternative) == "" {
			return nil, ErrInvalid
		}
		seen[c.Group] = true
		groups = append(groups, MealGroup{Group: c.Group, Name: names[c.Group]})
	}
	return groups, nil
}

func (s *MealService) Cancel(c MealCancellation) error {
	if !s.open() || s.Receipt != nil {
		return ErrStage
	}
	if strings.TrimSpace(c.Reason) == "" {
		return ErrInvalid
	}
	s.Cancellation = &c
	return nil
}

func (s *MealService) Receive(today value.Date, r MealReceipt) error {
	if !s.open() || s.Plan.Day != today || s.Receipt != nil {
		return ErrStage
	}
	if _, err := time.Parse("15:04", r.Time); err != nil || strings.TrimSpace(r.Notes) == "" || strings.TrimSpace(r.Packaging) == "" {
		return ErrInvalid
	}
	if s.Plan.Source == "mbg" && strings.TrimSpace(r.Reference) == "" {
		return ErrInvalid
	}
	if !r.Arrived.valid() || !r.Rejected.valid() || !r.Arrived.covers(r.Rejected) {
		return ErrShortage
	}
	switch r.Check {
	case "pass":
		if r.Arrived == r.Rejected {
			return ErrInvalid
		}
	case "stop":
	default:
		return ErrInvalid
	}
	s.Receipt = &r
	return nil
}

func (s MealService) NeedsCheck(today value.Date, group value.ID) bool {
	if !s.open() || today != s.Plan.Day || (s.Receipt != nil && s.Receipt.Check != "pass") {
		return false
	}
	for _, g := range s.Groups {
		if g.Group == group {
			return g.Served == nil
		}
	}
	return false
}

func (s *MealService) Handoff(today value.Date, h MealHandoff) error {
	if !s.open() || s.Plan.Day != today || s.Receipt == nil || s.Receipt.Check != "pass" {
		return ErrStage
	}
	if !h.Checked || !h.Served.valid() {
		return ErrInvalid
	}
	// A correction replaces one class's counts. All other handoffs still use stock.
	available := s.Receipt.Arrived.less(s.Receipt.Rejected)
	index := -1
	for i, g := range s.Groups {
		if g.Group == h.Group {
			index = i
		} else if g.Served != nil {
			available = available.less(*g.Served)
		}
	}
	if index < 0 {
		return ErrInvalid
	}
	if !available.covers(h.Served) || !s.Plan.Classes[index].Count.covers(h.Served) {
		return ErrShortage
	}
	s.Groups[index].Served = &h.Served
	return nil
}

func (s *MealService) Finish(c MealReturn) error {
	if !s.open() || s.Receipt == nil {
		return ErrStage
	}
	if strings.TrimSpace(c.Returns) == "" || strings.TrimSpace(c.FollowUp) == "" {
		return ErrInvalid
	}
	if s.Receipt.Check == "pass" {
		for _, g := range s.Groups {
			if g.Served == nil {
				return ErrPending
			}
		}
	}
	s.Closing = &c
	return nil
}
