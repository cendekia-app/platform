package server

import (
	"reflect"

	"github.com/danielgtaylor/huma/v2"
)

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

// DocumentConventions publishes the write conventions (docs/specs/conventions.md)
// on every operation: a 412 carries the current version, and a success that a
// retry with the same Idempotency-Key replays may carry Idempotent-Replayed.
func DocumentConventions(doc *huma.OpenAPI) {
	conflict := doc.Components.Schemas.Schema(reflect.TypeFor[VersionConflictProblem](), true, "")
	for _, op := range Operations(doc) {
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

func keyed(op *huma.Operation) bool {
	for _, p := range op.Parameters {
		if p.In == "header" && p.Name == "Idempotency-Key" {
			return true
		}
	}
	return false
}

// Operations lists the HTTP operations used in Cendekia contracts.
func Operations(doc *huma.OpenAPI) []*huma.Operation {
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
