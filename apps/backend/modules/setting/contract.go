package setting

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

var (
	// ErrUnknownKey means the policy key is not in the registry.
	ErrUnknownKey = errors.New("setting: unknown key")
	// ErrUnknownSeries means the number series code is not in the registry.
	ErrUnknownSeries = domain.ErrUnknownSeries
)

// ErrNotImplemented wraps every Service method whose story has not landed; the message names the story.
var ErrNotImplemented = errors.New("setting: not implemented")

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

// CustomError is one invalid custom value. Message is in Indonesian and holds no personal data.
type CustomError struct{ Key, Message string }

// CustomErrors lists every invalid custom value (FR-013).
type CustomErrors []CustomError

func (e CustomErrors) Error() string {
	keys := make([]string, len(e))
	for i, c := range e {
		keys[i] = c.Key
	}
	return "setting: invalid custom values: " + strings.Join(keys, ", ")
}

// Service is setting's contract for other modules.
type Service interface {
	// Policy fills out (*string, *[]string, *AmountLimit, *TimeOfDay, *[]value.Date, *[]Denomination, *[]int32,
	// *int32 or *bool) with the value in force on day on for the ctx unit (FR-002). A type mismatch or unknown key
	// is an error, never a default.
	Policy(ctx context.Context, key string, on value.Date, out any) error
	// NextNumber runs in tx, the caller's transaction that stores the document (FR-016–FR-018). on is the
	// document's school day (BR-005).
	NextNumber(ctx context.Context, tx pgx.Tx, series string, on value.Date) (string, error)
	// NextNumbers issues 0 to 60 consecutive numbers in order, under the same lock as NextNumber.
	// Rolling back tx gives back every number. A zero count leaves the series untouched.
	NextNumbers(ctx context.Context, tx pgx.Tx, series string, on value.Date, count int) ([]string, error)
	// CustomFields returns the unit's fields for entity ("student", "guardian", "staff"), active first.
	CustomFields(ctx context.Context, entity string, includeArchived bool) ([]CustomField, error)
	// ValidateCustomValues checks values (key → JSON value) and returns them normalized, or CustomErrors (FR-013).
	ValidateCustomValues(ctx context.Context, entity string, values map[string]json.RawMessage) (map[string]json.RawMessage, error)
}

// CustomField is one unit-defined field on a student, guardian or staff record.
type CustomField struct {
	ID       value.ID
	Key      string
	Label    string
	Type     string
	Required bool
	Active   bool
	Options  []CustomFieldOption
	MaxLen   int
}

// CustomFieldOption is one choice of a choice field.
type CustomFieldOption struct{ Value, Label string }
