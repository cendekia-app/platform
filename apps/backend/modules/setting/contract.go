package setting

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

var (
	// ErrUnknownKey means the policy key is not in the registry.
	ErrUnknownKey = errors.New("setting: unknown key")
	// ErrUnknownSeries means the number series code is not in the registry.
	ErrUnknownSeries = domain.ErrUnknownSeries
)

// ProvideSeries registers the number series a module issues from. Add it to the module's fx options; a series with
// an invalid default format stops the application at start-up.
func ProvideSeries(defs ...SeriesDef) fx.Option {
	return fx.Provide(fx.Annotate(func() []SeriesDef { return defs }, fx.ResultTags(`group:"setting.series,flatten"`)))
}

// Type is a policy's value type: "choice", "choices", "amount_limit", "time_of_day", "dates", "denominations",
// "weekdays", "integer" or "boolean".
type Type string

// AmountLimit is an amount_limit value. Amount is valid only when NoLimit is false.
type AmountLimit struct {
	Amount  value.Rupiah
	NoLimit bool
}

// TimeOfDay is a time_of_day value in Asia/Jakarta.
type TimeOfDay struct{ Hour, Minute int }

// Denomination is one cash note or coin. Form is "note" or "coin".
type Denomination struct {
	Value value.Rupiah
	Form  string
}

// KeyDef is declared by the owner module and registered at start-up (FR-001).
type KeyDef struct {
	Key    string // module.name
	Module string
	Type   Type
	// Default is a string, []string, AmountLimit, TimeOfDay, []value.Date, []Denomination, []int32, int32 or bool,
	// matching Type.
	Default    any
	Options    []string
	MinItems   int
	MaxItems   int
	MinAmount  value.Rupiah
	MaxAmount  value.Rupiah
	MinInteger int32
	MaxInteger int32
	NoLimitOK  bool
	Earliest   TimeOfDay // time_of_day bounds, inclusive
	Latest     TimeOfDay
	Money      bool // maker-checker (BR-003)
	Unlisted   bool // registered and readable, not yet listed (used from a later release)
}

// ProvidePolicies registers the policy keys a module owns. Add it to the module's fx options; a duplicate key or an
// invalid default stops the application at start-up (FR-001).
func ProvidePolicies(defs ...KeyDef) fx.Option {
	return fx.Provide(fx.Annotate(func() []KeyDef { return defs }, fx.ResultTags(`group:"setting.policies,flatten"`)))
}

// SeriesDef is declared by the owner module and registered at start-up.
type SeriesDef struct {
	Code, Title, DefaultFormat string
	DefaultReset               string // "yearly", "monthly", "never"
}

// Period is the values in force from a day until the next period starts.
type Period struct {
	From   value.Date
	values map[string]domain.Value
}

// History is the periods of a span of days, oldest first.
type History []Period

// On fills out, as Policies takes it, with the values in force on a day of the span.
func (h History) On(day value.Date, out map[string]any) error {
	i := len(h) - 1
	for i >= 0 && h[i].From.After(day) {
		i--
	}
	if i < 0 {
		return fmt.Errorf("policies: %s is before the period that was read", day)
	}
	for key, dst := range out {
		v, ok := h[i].values[key]
		if !ok {
			return fmt.Errorf("policy %q was not read: %w", key, ErrUnknownKey)
		}
		if err := decodeInto(v, dst); err != nil {
			return fmt.Errorf("policy %q: %w", key, err)
		}
	}
	return nil
}

// Service is setting's contract for other modules.
type Service interface {
	// Policy fills out (*string, *[]string, *AmountLimit, *TimeOfDay, *[]value.Date, *[]Denomination, *[]int32,
	// *int32 or *bool) with the value in force on day on for the ctx unit (FR-002). A type mismatch or unknown key
	// is an error, never a default.
	Policy(ctx context.Context, key string, on value.Date, out any) error
	// Policies fills several values in force on the same day in one query: out holds a pointer for each key, as Policy
	// takes it.
	Policies(ctx context.Context, on value.Date, out map[string]any) error
	// PoliciesBetween returns the values of keys on day first, then one period for each later day up to last on which
	// one changes, oldest first, in one query.
	PoliciesBetween(ctx context.Context, keys []string, first, last value.Date) (History, error)
	// NextNumber runs in tx, the caller's transaction that stores the document (FR-016–FR-018). on is the
	// document's school day (BR-005).
	NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
	// NextNumbers issues 0 to 60 consecutive numbers in order, under the same lock as NextNumber.
	// Rolling back tx gives back every number. A zero count leaves the series untouched.
	NextNumbers(ctx context.Context, tx pgx.Tx, series string, on value.Date, count int) ([]string, error)
	// CustomForm returns the questions the unit added to entity ("student", "guardian", "staff"), in the order of its form.
	// The owner of the record checks answers with form.Part (FR-013) and keeps those of an archived field (FR-015).
	CustomForm(ctx context.Context, entity string, archived bool) ([]form.Field, error)
}
