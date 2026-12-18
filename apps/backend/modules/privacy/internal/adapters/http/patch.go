package http

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// Huma skips null on optional properties, and a pointer field cannot tell an
// explicit null from omission. patchValue keeps the two apart so a PATCH
// property that cannot be cleared refuses null with 422. It mirrors the org
// module's helper; modules do not share adapter code.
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
