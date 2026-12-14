package http

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Huma skips null on optional properties. A value field (not a
// pointer field) lets the decoder distinguish an explicit null from omission.
// Only use this for PATCH properties that cannot be cleared.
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

// The URI format alone permits an empty authority. Require a host before
// the optional port, path, query or fragment, including bracketed IPv6.
type website string

func (website) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Format: "uri", MaxLength: new(200),
		Pattern: `^https://([^/?#@\s]+@)?(\[[0-9A-Fa-f:.]+\]|[^/?#@:\s\[\]\\]+)(:[0-9]+)?([/?#]|$)`}
}
