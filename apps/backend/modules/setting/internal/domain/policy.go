package domain

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// Policy errors (spec 0010, Errors).
var (
	ErrUnknownPolicy  = errors.New("unknown policy")
	ErrInvalidValue   = errors.New("invalid policy value")
	ErrDatePassed     = errors.New("effective date passed")
	ErrChangePending  = errors.New("change pending")
	ErrSamePerson     = errors.New("same person")
	ErrDecided        = errors.New("already decided")
	ErrNotProposer    = errors.New("not the proposer")
	ErrChangeNotFound = errors.New("policy change not found")
	ErrKeyReused      = errors.New("idempotency key reused")
)

// Status is a change's state.
type Status string

// The states of a change.
const (
	Proposed   Status = "proposed"
	Approved   Status = "approved"
	Rejected   Status = "rejected"
	Withdrawn  Status = "withdrawn"
	Superseded Status = "superseded"
)

// Denomination is one cash note or coin.
type Denomination struct {
	Value value.Rupiah `json:"value"`
	Form  string       `json:"form"`
}

// Value is a policy value: exactly one member, stored and sent as the contract's PolicyValue.
type Value struct {
	Choice        *string         `json:"choice,omitempty"`
	Choices       *[]string       `json:"choices,omitempty"`
	Amount        *value.Rupiah   `json:"amount,omitempty"`
	NoLimit       *bool           `json:"noLimit,omitempty"`
	TimeOfDay     *string         `json:"timeOfDay,omitempty"`
	Dates         *[]value.Date   `json:"dates,omitempty"`
	Denominations *[]Denomination `json:"denominations,omitempty"`
	Weekdays      *[]int32        `json:"weekdays,omitempty"`
	Integer       *int32          `json:"integer,omitempty"`
	Boolean       *bool           `json:"boolean,omitempty"`
}

// The value types of the registry.
const (
	TypeChoice        = "choice"
	TypeChoices       = "choices"
	TypeAmountLimit   = "amount_limit"
	TypeTimeOfDay     = "time_of_day"
	TypeDates         = "dates"
	TypeDenominations = "denominations"
	TypeWeekdays      = "weekdays"
	TypeInteger       = "integer"
	TypeBoolean       = "boolean"
)

// PolicyDef is one registered key.
type PolicyDef struct {
	Key, Module, Type      string
	Default                Value
	Options                []string
	MinItems, MaxItems     int32
	MinAmount, MaxAmount   value.Rupiah
	MinInteger, MaxInteger int32
	Earliest, Latest       string // "HH:MM", time_of_day only
	NoLimitOK, Money       bool
	Unlisted               bool // registered and readable, not yet shown (used from a later release)
}

func copyPointer[T any](v *T) *T {
	if v == nil {
		return nil
	}
	return new(*v)
}

func copyList[T any](v *[]T) *[]T {
	if v == nil {
		return nil
	}
	return new(slices.Clone(*v))
}

// Clone gives each caller its own options and default, including list elements.
func (d PolicyDef) Clone() PolicyDef {
	d.Options = slices.Clone(d.Options)
	v := d.Default
	d.Default = Value{
		Choice: copyPointer(v.Choice), Choices: copyList(v.Choices), Amount: copyPointer(v.Amount),
		NoLimit: copyPointer(v.NoLimit), TimeOfDay: copyPointer(v.TimeOfDay), Dates: copyList(v.Dates),
		Denominations: copyList(v.Denominations), Weekdays: copyList(v.Weekdays),
		Integer: copyPointer(v.Integer), Boolean: copyPointer(v.Boolean),
	}
	return d
}

func (v Value) members() int {
	n := 0
	for _, set := range []bool{v.Choice != nil, v.Choices != nil, v.Amount != nil, v.NoLimit != nil, v.TimeOfDay != nil,
		v.Dates != nil, v.Denominations != nil, v.Weekdays != nil, v.Integer != nil, v.Boolean != nil} {
		if set {
			n++
		}
	}
	return n
}

func (d PolicyDef) count(n int) bool {
	return n >= int(d.MinItems) && (d.MaxItems == 0 || n <= int(d.MaxItems))
}

func unique[T comparable](list []T) bool {
	seen := make(map[T]bool, len(list))
	for _, v := range list {
		if seen[v] {
			return false
		}
		seen[v] = true
	}
	return true
}

// Check reports why v is not a value of this key, wrapping ErrInvalidValue.
func (d PolicyDef) Check(v Value) error {
	fits, known := checks[d.Type]
	if v.members() != 1 || !known || !fits(d, v) {
		return fmt.Errorf("%w: %s", ErrInvalidValue, d.Key)
	}
	return nil
}

// checks holds, per type, whether the one member set is that type's and within the key's bounds.
var checks = map[string]func(PolicyDef, Value) bool{
	TypeChoice: func(d PolicyDef, v Value) bool { return v.Choice != nil && slices.Contains(d.Options, *v.Choice) },
	TypeChoices: func(d PolicyDef, v Value) bool {
		return v.Choices != nil && d.count(len(*v.Choices)) && unique(*v.Choices) &&
			!slices.ContainsFunc(*v.Choices, func(c string) bool { return !slices.Contains(d.Options, c) })
	},
	TypeAmountLimit: func(d PolicyDef, v Value) bool {
		return v.NoLimit != nil && *v.NoLimit && d.NoLimitOK ||
			v.Amount != nil && *v.Amount >= d.MinAmount && *v.Amount <= d.MaxAmount
	},
	TypeTimeOfDay:     checkTime,
	TypeDates:         checkDates,
	TypeDenominations: checkDenominations,
	TypeWeekdays: func(d PolicyDef, v Value) bool {
		return v.Weekdays != nil && d.count(len(*v.Weekdays)) && unique(*v.Weekdays) &&
			!slices.ContainsFunc(*v.Weekdays, func(w int32) bool { return w < 1 || w > 7 })
	},
	TypeInteger: func(d PolicyDef, v Value) bool {
		return v.Integer != nil && *v.Integer >= d.MinInteger && *v.Integer <= d.MaxInteger
	},
	TypeBoolean: func(_ PolicyDef, v Value) bool { return v.Boolean != nil },
}

func checkTime(d PolicyDef, v Value) bool {
	if v.TimeOfDay == nil || len(*v.TimeOfDay) != 5 {
		return false
	}
	t, err := time.Parse("15:04", *v.TimeOfDay)
	return err == nil && t.Minute()%5 == 0 && *v.TimeOfDay >= d.Earliest && *v.TimeOfDay <= d.Latest
}

func checkDates(d PolicyDef, v Value) bool {
	if v.Dates == nil || !d.count(len(*v.Dates)) {
		return false
	}
	for i := 1; i < len(*v.Dates); i++ {
		if !(*v.Dates)[i-1].Before((*v.Dates)[i]) {
			return false
		}
	}
	return true
}

func checkDenominations(d PolicyDef, v Value) bool {
	return v.Denominations != nil && d.count(len(*v.Denominations)) && unique(*v.Denominations) &&
		!slices.ContainsFunc(*v.Denominations, func(n Denomination) bool {
			return n.Value < d.MinAmount || n.Value > d.MaxAmount || n.Form != "note" && n.Form != "coin"
		})
}

// Change is one proposed or decided change of a key. It is never edited beyond its decision (BR-001).
type Change struct {
	Replayed      bool `json:"-"`
	ID            value.ID
	Key           string
	Value         Value
	Previous      *Value // in force on EffectiveFrom when proposed
	EffectiveFrom value.Date
	Status        Status
	Reason        string
	ProposedBy    string
	DecidedBy     *string
	DecidedAt     *time.Time
	Note          *string
	CreatedAt     time.Time
	Version       int32
}

// Decision is what a person does with a proposed change.
type Decision string

// The decisions.
const (
	Approve  Decision = "approve"
	Reject   Decision = "reject"
	Withdraw Decision = "withdraw"
)

// Decide returns the change after by makes decision d on day today (FR-005 to FR-009).
func (c Change) Decide(d Decision, by string, note *string, now time.Time, today value.Date) (Change, error) {
	if d == Withdraw && c.ProposedBy != by {
		return c, ErrNotProposer
	}
	if c.Status != Proposed {
		return c, ErrDecided
	}
	switch d {
	case Approve:
		if c.ProposedBy == by {
			return c, ErrSamePerson
		}
		if c.EffectiveFrom.Before(today) {
			return c, ErrDatePassed
		}
		c.Status = Approved
	case Reject:
		c.Status = Rejected
	case Withdraw:
		c.Status = Withdrawn
	}
	c.DecidedBy, c.DecidedAt, c.Note = &by, &now, note
	c.Version++
	return c, nil
}

// Overview is what the registry's keys hold in a unit on one day.
type Overview struct {
	Current  map[string]Change // approved, latest effective on or before the day
	Upcoming map[string]Change // approved, earliest effective after the day
	Pending  map[string]Change // proposed
}
