package server

import (
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

// OptionalBool is a boolean query parameter that tells an absent value apart from false.
type OptionalBool struct {
	Value bool
	IsSet bool
}

func (o *OptionalBool) Receiver() reflect.Value { return reflect.ValueOf(o).Elem().Field(0) }

func (o *OptionalBool) OnParamSet(isSet bool, _ any) { o.IsSet = isSet }

func (OptionalBool) Schema(huma.Registry) *huma.Schema { return &huma.Schema{Type: huma.TypeBoolean} }
