package export

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// List adapts an owner's list reader. Allowed contains the query keys and their finite values.
// A free search string and UUID filters have no enumerated values.
type List struct {
	ID, Label, Grant string
	Allowed          map[string][]string
	Fields           []Column
	Read             func(context.Context, map[string]string, func([]any) error) error
}

func (l List) Name() string       { return l.ID }
func (l List) Title() string      { return l.Label }
func (l List) Permission() string { return l.Grant }
func (l List) Columns() []Column  { return l.Fields }
func (l List) Filters() []string {
	keys := make([]string, 0, len(l.Allowed))
	for key := range l.Allowed {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

var errFilter = errors.New("invalid export filter")

func (l List) Validate(filters map[string]string) error {
	for k, v := range filters {
		choices, ok := l.Allowed[k]
		if !ok {
			return errFilter
		}
		switch {
		case k == "q":
			n := utf8.RuneCountInString(v)
			if n < 2 || n > 100 || strings.IndexFunc(v, func(r rune) bool { return r < 32 }) >= 0 {
				return errFilter
			}
		case strings.HasSuffix(k, "Id"):
			id, err := value.ParseID(v)
			if err != nil || id.String() != strings.ToLower(v) {
				return errFilter
			}
		default:
			if !slices.Contains(choices, v) {
				return errFilter
			}
		}
	}
	return nil
}

func (l List) Rows(ctx context.Context, filters map[string]string, yield func([]any) error) error {
	if err := l.Validate(filters); err != nil {
		return err
	}
	return l.Read(ctx, filters, yield)
}

func String(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
