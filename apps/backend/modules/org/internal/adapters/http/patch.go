package http

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Huma skips null on optional properties. A value field (not a
// pointer field) lets the decoder distinguish an explicit null from omission.
// Use patchValue for optional properties that refuse null: PATCH properties
// that cannot be cleared and optional create properties.
type patchValue[T any] struct {
	Value *T
	null  bool
}

func (patchValue[T]) Schema(r huma.Registry) *huma.Schema {
	s := r.Schema(reflect.TypeFor[T](), false, "")
	s.Nullable = false
	return s
}

func (v patchValue[T]) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(v.Value)
	if err != nil {
		return nil, fmt.Errorf("encode PATCH field: %w", err)
	}
	return b, nil
}

func (v *patchValue[T]) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &v.Value); err != nil {
		return fmt.Errorf("decode PATCH field: %w", err)
	}
	v.null = v.Value == nil
	return nil
}

func (v *patchValue[T]) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if v.null {
		return []error{&huma.ErrorDetail{Location: path.String(), Message: "Nilai tidak boleh null"}}
	}
	return nil
}

// clearable is an optional PATCH property that null clears. It keeps three
// states apart: omitted (Set is false, leave the stored value), null (Set is
// true and Value is nil, clear it) and a value.
type clearable[T any] struct {
	Value *T
	Set   bool
}

// IsZero reports an omitted property, so omitzero leaves it out when encoding.
func (c clearable[T]) IsZero() bool { return !c.Set }

// Cleared reports an explicit null.
func (c clearable[T]) Cleared() bool { return c.Set && c.Value == nil }

func (clearable[T]) Schema(r huma.Registry) *huma.Schema {
	s := r.Schema(reflect.TypeFor[T](), true, "")
	if s.Ref != "" {
		return &huma.Schema{OneOf: []*huma.Schema{s, {Type: "null"}}}
	}
	n := *s
	n.Nullable = true
	return &n
}

func (c clearable[T]) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(c.Value)
	if err != nil {
		return nil, fmt.Errorf("encode PATCH field: %w", err)
	}
	return b, nil
}

func (c *clearable[T]) UnmarshalJSON(data []byte) error {
	c.Set = true
	c.Value = nil
	if err := json.Unmarshal(data, &c.Value); err != nil {
		return fmt.Errorf("decode PATCH field: %w", err)
	}
	return nil
}

// The URI format alone permits an empty authority. Require a host before
// the optional port, path, query or fragment, including bracketed IPv6.
type website string

func (website) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Format: "uri", MaxLength: new(200),
		Pattern: `^https://([^/?#@\s]+@)?(\[[0-9A-Fa-f:.]+\]|[^/?#@:\s\[\]\\]+)(:[0-9]+)?([/?#]|$)`}
}
