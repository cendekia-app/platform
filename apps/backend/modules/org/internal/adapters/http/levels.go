// Package http is org's HTTP adapter.
package http

import (
	"context"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// UnitLevel is one level of education a unit can have.
type UnitLevel string

// TransformSchema lists the levels in the contract, from domain.Levels.
func (*UnitLevel) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Description = "A level of education, such as tk, mi or mts."
	s.Enum = make([]any, len(domain.Levels))
	for i, l := range domain.Levels {
		s.Enum[i] = l
	}
	return s
}

type levelsOutput struct {
	Body []UnitLevel `maxItems:"50" doc:"Unit levels Cendekia supports."`
}

// Register adds the org operations to api.
func Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listUnitLevels", Method: nethttp.MethodGet, Path: "/levels",
		Extensions: map[string]any{"x-permission": "org.level.read", "x-scope": "account"}, Metadata: map[string]any{"permission": "org.level.read"},
		Tags: []string{"org"}, Summary: "Unit levels Cendekia supports",
		Description: "The levels a unit can be created with, in display order.",
		Errors:      []int{nethttp.StatusUnauthorized},
	}, func(context.Context, *struct{}) (*levelsOutput, error) {
		out := make([]UnitLevel, len(domain.Levels))
		for i, l := range domain.Levels {
			out[i] = UnitLevel(l)
		}
		return &levelsOutput{Body: out}, nil
	})
}
