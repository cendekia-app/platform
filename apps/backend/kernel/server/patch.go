package server

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// PatchValue accepts omission or a value and rejects explicit null during
// resolution. Use a value field so the JSON decoder sees explicit nulls.
type PatchValue[T any] struct {
	Value *T
	null  bool
}

func (PatchValue[T]) Schema(r huma.Registry) *huma.Schema {
	s := r.Schema(reflect.TypeFor[T](), false, "")
	s.Nullable = false
	return s
}

func (v PatchValue[T]) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(v.Value)
	if err != nil {
		return nil, fmt.Errorf("encode PATCH field: %w", err)
	}
	return b, nil
}

func (v *PatchValue[T]) UnmarshalJSON(data []byte) error {
	if err := json.Unmarshal(data, &v.Value); err != nil {
		return fmt.Errorf("decode PATCH field: %w", err)
	}
	v.null = v.Value == nil
	return nil
}

func (v *PatchValue[T]) Resolve(_ huma.Context, path *huma.PathBuffer) []error {
	if v.null {
		return []error{&huma.ErrorDetail{Location: path.String(), Message: "Nilai tidak boleh null"}}
	}
	return nil
}

// Clearable is an optional PATCH property that null clears. It keeps three
// states apart: omitted (Set is false, leave the stored value), null (Set is
// true and Value is nil, clear it) and a value.
type Clearable[T any] struct {
	Value *T
	Set   bool
}

// IsZero reports an omitted property, so omitzero leaves it out when encoding.
func (c Clearable[T]) IsZero() bool { return !c.Set }

// Cleared reports an explicit null.
func (c Clearable[T]) Cleared() bool { return c.Set && c.Value == nil }

func (Clearable[T]) Schema(r huma.Registry) *huma.Schema {
	s := r.Schema(reflect.TypeFor[T](), true, "")
	if s.Ref != "" {
		return &huma.Schema{OneOf: []*huma.Schema{s, {Type: "null"}}}
	}
	n := *s
	n.Nullable = true
	return &n
}

func (c Clearable[T]) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(c.Value)
	if err != nil {
		return nil, fmt.Errorf("encode PATCH field: %w", err)
	}
	return b, nil
}

func (c *Clearable[T]) UnmarshalJSON(data []byte) error {
	c.Set = true
	c.Value = nil
	if err := json.Unmarshal(data, &c.Value); err != nil {
		return fmt.Errorf("decode PATCH field: %w", err)
	}
	return nil
}
