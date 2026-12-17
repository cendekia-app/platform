package app

import (
	"net/http"
	"reflect"
	"slices"
	"strconv"

	"github.com/danielgtaylor/huma/v2"
)

// VersionConflict is the 412 version-conflict problem: the update carried a
// stale If-Match. It always names the resource's current version, so a client
// can reload and let the user reassess the change instead of replaying it.
type VersionConflict struct {
	ProblemDetails
	CurrentVersion int32 `json:"currentVersion" format:"int32" minimum:"1" maximum:"2147483647" example:"4" doc:"Version of the resource now."`
}

// SchemaDescription describes the problem schema in the OpenAPI document.
func (VersionConflict) SchemaDescription() string {
	return "An RFC 9457 version-conflict problem with the resource's current version."
}

// DocumentVersionConflict documents a 412 on op as VersionConflict rather
// than the generic problem. Call it before huma.Register, which documents
// every code left in op.Errors with the generic problem schema.
func DocumentVersionConflict(api huma.API, op *huma.Operation) {
	i := slices.Index(op.Errors, http.StatusPreconditionFailed)
	if i < 0 {
		return
	}
	op.Errors = slices.Delete(slices.Clone(op.Errors), i, i+1)
	if op.Responses == nil {
		op.Responses = map[string]*huma.Response{}
	}
	schema := api.OpenAPI().Components.Schemas.Schema(reflect.TypeFor[VersionConflict](), true, "VersionConflict")
	op.Responses[strconv.Itoa(http.StatusPreconditionFailed)] = &huma.Response{
		Description: http.StatusText(http.StatusPreconditionFailed),
		Content:     map[string]*huma.MediaType{"application/problem+json": {Schema: schema}},
	}
}
