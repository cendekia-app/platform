// Package http is org's HTTP adapter.
package http

import (
	"context"
	nethttp "net/http"
	"strconv"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/modules/org/internal/domain"
)

// UnitLevel is one level of education a unit can have.
type UnitLevel string

// TransformSchema lists the levels in the contract, from domain.Levels.
func (*UnitLevel) TransformSchema(_ huma.Registry, s *huma.Schema) *huma.Schema {
	s.Description = "A level of education, such as tk, mi or mts, or the office of a foundation."
	s.Enum = make([]any, len(domain.Levels))
	for i, l := range domain.Levels {
		s.Enum[i] = l
	}
	return s
}

// UnitLevelInfo is one level with its display label and ministry.
type UnitLevelInfo struct {
	Code     UnitLevel `json:"code"`
	Label    string    `json:"label" minLength:"1" maxLength:"20" pattern:"^[A-Za-z ]+$" doc:"Short name schools use, e.g. MTs."`
	Ministry string    `json:"ministry" enum:"kemendikdasmen,kemenag,none" doc:"None for the office of a foundation."`
}

func (UnitLevelInfo) SchemaDescription() string {
	return "A unit level with its label and the ministry that oversees it."
}

// UnitLevelPage lists levels in display order.
type UnitLevelPage struct {
	Items      []UnitLevelInfo `json:"items" maxItems:"50"`
	NextCursor *string         `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (UnitLevelPage) SchemaDescription() string { return "Unit levels in display order." }

type listUnitLevelsInput struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"50" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

// Resolve refuses a cursor that does not name a level after the first.
func (in *listUnitLevelsInput) Resolve(huma.Context) []error {
	if _, ok := levelStart(in.Cursor); !ok {
		return []error{&huma.ErrorDetail{Location: "query.cursor", Message: "Cursor tidak valid"}}
	}
	return nil
}

// levelStart returns the position cursor names: 0 for no cursor, otherwise a
// level after the first.
func levelStart(cursor string) (int, bool) {
	if cursor == "" {
		return 0, true
	}
	n, err := strconv.Atoi(cursor)
	if err != nil || n < 1 || n >= len(domain.LevelInfos) {
		return 0, false
	}
	return n, true
}

// levelPage returns at most limit levels from start. The next cursor is the
// position of the next level.
func levelPage(limit int32, start int) UnitLevelPage {
	end := min(start+int(limit), len(domain.LevelInfos))
	page := UnitLevelPage{Items: make([]UnitLevelInfo, 0, end-start)}
	for _, l := range domain.LevelInfos[start:end] {
		page.Items = append(page.Items, UnitLevelInfo{Code: UnitLevel(l.Code), Label: l.Label, Ministry: l.Ministry})
	}
	if end < len(domain.LevelInfos) {
		next := strconv.Itoa(end)
		page.NextCursor = &next
	}
	return page
}

type levelsOutput struct {
	Body UnitLevelPage
}

// Register adds the org operations to api.
func Register(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listUnitLevels", Method: nethttp.MethodGet, Path: "/levels",
		Extensions: map[string]any{"x-permission": "org.level.read", "x-scope": "account"}, Metadata: map[string]any{"permission": "org.level.read"},
		Tags: []string{"org"}, Summary: "Unit levels Cendekia supports",
		Description: "The levels a unit can be created with, in display order, with label and ministry.",
		Errors:      []int{nethttp.StatusUnauthorized, nethttp.StatusUnprocessableEntity},
	}, func(_ context.Context, in *listUnitLevelsInput) (*levelsOutput, error) {
		start, _ := levelStart(in.Cursor) // Resolve refused a bad cursor
		return &levelsOutput{Body: levelPage(in.Limit, start)}, nil
	})
}
