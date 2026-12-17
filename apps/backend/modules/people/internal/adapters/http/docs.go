package http

import (
	"reflect"

	"github.com/danielgtaylor/huma/v2"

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

// VersionConflictProblem is the 412 an If-Match write returns when the record
// changed since the client read it. It carries the version now saved.
type VersionConflictProblem struct {
	Type           string `json:"type" enum:"https://cendekia.app/problems/version-conflict" maxLength:"200"`
	Title          string `json:"title" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Status         int32  `json:"status" format:"int32" minimum:"412" maximum:"412"`
	Detail         string `json:"detail,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0e-\\x1f]*$"`
	CurrentVersion int32  `json:"currentVersion" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (VersionConflictProblem) SchemaDescription() string {
	return "An RFC 9457 version-conflict problem with the version now saved."
}

// documentProblems adds what Huma's shared error responses cannot say: the
// candidate IDs of a possible duplicate, the current version of a conflicting
// write, the replay header of a keyed create, and how long a rate-limited
// match should wait. Runs after the operations are registered.
func documentProblems(api huma.API) {
	doc := api.OpenAPI()
	documentConventions(doc)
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

// documentConventions publishes the write conventions (docs/specs/conventions.md)
// on every operation: a 412 carries the current version, and a success that a
// retry with the same Idempotency-Key replays may carry Idempotent-Replayed.
func documentConventions(doc *huma.OpenAPI) {
	conflict := conflictSchema(doc.Components.Schemas)
	for _, op := range operations(doc) {
		if r := op.Responses["412"]; r != nil {
			for _, media := range r.Content {
				media.Schema = conflict
			}
			r.Description = "version-conflict: the record changed since it was read. currentVersion is the version now saved."
		}
		if !keyed(op) {
			continue
		}
		for status, r := range op.Responses {
			if len(status) == 3 && status[0] == '2' {
				if r.Headers == nil {
					r.Headers = map[string]*huma.Param{}
				}
				r.Headers["Idempotent-Replayed"] = &huma.Param{
					Description: "true when this is the stored first response to a retry with the same Idempotency-Key and body. Absent on the first success.",
					Schema:      &huma.Schema{Type: huma.TypeBoolean, Enum: []any{true}},
				}
			}
		}
	}
}

// conflictSchema reuses the version-conflict component when another module on
// the same API registered it first: the shapes are identical, and Huma refuses
// two types under one name.
func conflictSchema(r huma.Registry) *huma.Schema {
	if _, ok := r.Map()["VersionConflictProblem"]; ok {
		return &huma.Schema{Ref: "#/components/schemas/VersionConflictProblem"}
	}
	return r.Schema(reflect.TypeFor[VersionConflictProblem](), true, "")
}

func keyed(op *huma.Operation) bool {
	for _, p := range op.Parameters {
		if p.In == "header" && p.Name == "Idempotency-Key" {
			return true
		}
	}
	return false
}

func operations(doc *huma.OpenAPI) []*huma.Operation {
	var ops []*huma.Operation
	for _, item := range doc.Paths {
		for _, op := range []*huma.Operation{item.Get, item.Put, item.Post, item.Delete, item.Patch} {
			if op != nil {
				ops = append(ops, op)
			}
		}
	}
	return ops
}

func operation(doc *huma.OpenAPI, id string) *huma.Operation {
	for _, op := range operations(doc) {
		if op.OperationID == id {
			return op
		}
	}
	return nil
}
