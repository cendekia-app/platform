package server_test

import (
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"

	"github.com/cendekia-app/platform/apps/backend/kernel/server"
)

func TestDocumentConventions(t *testing.T) {
	t.Parallel()
	_, api := humatest.New(t)
	doc := api.OpenAPI()
	problem := &huma.MediaType{}
	created, read := &huma.Response{}, &huma.Response{}
	doc.Paths = map[string]*huma.PathItem{
		"/items": {
			Get: &huma.Operation{Responses: map[string]*huma.Response{"200": read}},
			Post: &huma.Operation{
				Parameters: []*huma.Param{{In: "header", Name: "Idempotency-Key"}},
				Responses: map[string]*huma.Response{
					"201": created,
					"412": {Content: map[string]*huma.MediaType{"application/problem+json": problem}},
				},
			},
		},
	}
	server.DocumentConventions(doc)
	if problem.Schema == nil || problem.Schema.Ref != "#/components/schemas/VersionConflictProblem" {
		t.Errorf("unexpected conflict schema: %+v", problem.Schema)
	}
	if created.Headers["Idempotent-Replayed"] == nil || read.Headers["Idempotent-Replayed"] != nil {
		t.Error("only keyed successes should document replay")
	}
}
