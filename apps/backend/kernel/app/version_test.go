package app

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
)

func TestDocumentVersionConflict(t *testing.T) {
	t.Parallel()
	_, api := humatest.New(t)
	op := huma.Operation{
		OperationID: "updateThing", Method: http.MethodPost, Path: "/things/{id}",
		Errors: []int{http.StatusConflict, http.StatusPreconditionFailed, http.StatusPreconditionRequired},
	}
	errs := op.Errors
	DocumentVersionConflict(api, &op)
	huma.Register(api, op, func(context.Context, *struct {
		ID string `path:"id"`
	}) (*struct{}, error) {
		return nil, nil
	})

	if errs[1] != http.StatusPreconditionFailed {
		t.Fatal("the caller's Errors slice was changed")
	}
	got := api.OpenAPI().Paths["/things/{id}"].Post.Responses
	ref := got["412"].Content["application/problem+json"].Schema.Ref
	if ref != "#/components/schemas/VersionConflict" {
		t.Fatalf("412 schema = %q, want VersionConflict", ref)
	}
	if got["428"] == nil || got["409"] == nil {
		t.Fatal("other error responses are missing")
	}
	schema := api.OpenAPI().Components.Schemas.Map()["VersionConflict"]
	if schema == nil || !slices.Contains(schema.Required, "currentVersion") {
		t.Fatal("VersionConflict does not require currentVersion")
	}
}
