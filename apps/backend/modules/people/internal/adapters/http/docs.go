package http

import (
	"reflect"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// possibleDuplicate is the problem type of FR-025's duplicate warning.
const possibleDuplicate = "https://cendekia.app/problems/possible-duplicate"

// PossibleDuplicateProblem is the 422 a student create returns when another
// student of the unit has the same normalized name and birth date (FR-025).
type PossibleDuplicateProblem struct {
	Type         string     `json:"type" enum:"https://cendekia.app/problems/possible-duplicate" maxLength:"200"`
	Title        string     `json:"title" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Status       int32      `json:"status" format:"int32" minimum:"422" maximum:"422"`
	Detail       string     `json:"detail,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0e-\\x1f]*$"`
	CandidateIDs []value.ID `json:"candidateIds" minItems:"1" maxItems:"5" format:"uuid" maxLength:"36"`
}

func (PossibleDuplicateProblem) SchemaDescription() string {
	return "An RFC 9457 problem naming up to five students who may be the same person."
}

// documentProblems describes duplicate candidates and rate-limited matches.
func documentProblems(api huma.API) {
	doc := api.OpenAPI()
	if op := operation(doc, "createStudent"); op != nil {
		dup := doc.Components.Schemas.Schema(reflect.TypeFor[PossibleDuplicateProblem](), true, "")
		for _, media := range op.Responses["422"].Content {
			media.Schema = &huma.Schema{OneOf: []*huma.Schema{notPossibleDuplicate(media.Schema), dup}}
		}
		op.Responses["422"].Description = "The request is invalid, or a business rule refused it: " +
			"possible-duplicate (PossibleDuplicateProblem, with candidateIds) or student-quota-exceeded (ProblemDetails)."
	}
	for _, id := range []string{"matchGuardians", "matchStaff"} {
		if op := operation(doc, id); op != nil {
			op.Responses["429"].Headers = map[string]*huma.Param{"Retry-After": {
				Description: "Seconds to wait before matching again.",
				Required:    true,
				Schema:      &huma.Schema{Type: huma.TypeInteger, Format: "int32", Minimum: new(1.0), Maximum: new(3600.0)},
			}}
		}
	}
}

// notPossibleDuplicate is the generic problem minus the possible-duplicate
// type, so a possible duplicate validates only as PossibleDuplicateProblem and
// therefore always carries candidateIds.
func notPossibleDuplicate(generic *huma.Schema) *huma.Schema {
	typeIsDuplicate := &huma.Schema{
		Type:       huma.TypeObject,
		Required:   []string{"type"},
		Properties: map[string]*huma.Schema{"type": {Type: huma.TypeString, Enum: []any{possibleDuplicate}}},
	}
	typeIsDuplicate.PrecomputeMessages()
	return &huma.Schema{AllOf: []*huma.Schema{generic, {Not: typeIsDuplicate}}}
}

func operation(doc *huma.OpenAPI, id string) *huma.Operation {
	for _, op := range server.Operations(doc) {
		if op.OperationID == id {
			return op
		}
	}
	return nil
}
