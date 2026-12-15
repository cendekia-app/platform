package http

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"([1-9][0-9]{0,8}|1[0-9]{9}|20[0-9]{8}|21[0-3][0-9]{7}|214[0-6][0-9]{6}|2147[0-3][0-9]{5}|21474[0-7][0-9]{4}|214748[0-2][0-9]{3}|2147483[0-5][0-9]{2}|21474836[0-3][0-9]|214748364[0-7])\"$" doc:"Quoted record version, 1 to 2147483647."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type result[T any] struct{ Body T }

type StudentPath struct {
	StudentID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Student ID."`
}

type GuardianPath struct {
	GuardianID value.ID `path:"guardianId" format:"uuid" maxLength:"36" doc:"Guardian ID."`
}

type StaffPath struct {
	StaffID value.ID `path:"staffId" format:"uuid" maxLength:"36" doc:"Staff ID."`
}

// Huma skips null on optional properties. A value field (not a pointer
// field) lets the decoder distinguish an explicit null from omission. Use it
// for optional properties that refuse null: PATCH properties that cannot be
// cleared and optional create properties.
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

// atLeastOne marks a PATCH body that must change something.
func atLeastOne(s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}

// selector is a oneOf branch that requires pick and allows only the parent's
// properties outside excluded, so a body naming two selectors matches no
// branch. Generated client validators then agree with Resolve.
func selector(parent *huma.Schema, pick string, excluded ...string) *huma.Schema {
	s := requires(pick)
	for name := range parent.Properties {
		if name != pick && !slices.Contains(excluded, name) {
			s.Properties[name] = &huma.Schema{}
		}
	}
	s.AdditionalProperties = false
	return s
}

// requires is an object schema needing the named properties. Huma checks
// required only for listed properties, so each is listed with an open schema.
func requires(names ...string) *huma.Schema {
	s := &huma.Schema{Type: huma.TypeObject, Properties: map[string]*huma.Schema{}, Required: names}
	for _, n := range names {
		s.Properties[n] = &huma.Schema{}
	}
	return s
}
