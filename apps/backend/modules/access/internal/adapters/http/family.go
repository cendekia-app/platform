package http

import (
	"context"
	nethttp "net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/access/internal/domain"
)

// MyChild is one child the caller may see now.
type MyChild struct {
	ID        value.ID `json:"id" format:"uuid" maxLength:"36" doc:"Send it as X-Child-ID to read about this child."`
	FullName  string   `json:"fullName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"Aisyah Rahmawati"`
	UnitID    value.ID `json:"unitId" format:"uuid" maxLength:"36" doc:"School the child attends."`
	UnitName  string   `json:"unitName" maxLength:"150" pattern:"^[^\\x00-\\x1f\\x7f]*$" example:"SD Contoh Harapan"`
	ClassName *string  `json:"className,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f\\x7f]*$" doc:"Absent while the child is in no class today." example:"4A"`
	Self      bool     `json:"self" doc:"The caller is this child: a student who signed in as themself."`
}

// SchemaDescription documents the schema.
func (MyChild) SchemaDescription() string {
	return "A child the signed-in guardian may see now."
}

// MyChildren is the caller's own children.
type MyChildren struct {
	Items []MyChild `json:"items" maxItems:"100" nullable:"false"`
}

// SchemaDescription documents the schema.
func (MyChildren) SchemaDescription() string {
	return "The children the signed-in guardian may see now."
}

// RegisterFamily registers what a signed-in guardian asks before choosing a child (spec 0036).
func RegisterFamily(c app.Contracts, families *application.Families) {
	app.Handle(c, globalScope, domain.OwnChildren, huma.Operation{
		OperationID: "listMyChildren", Method: nethttp.MethodGet, Path: "/my-children",
		Summary:     "Anak saya",
		Description: "Lists the children the caller may see now as a guardian: linked by the school, with verified authority and the guardian's consent. A student who signs in as themself gets only themself. Empty for everybody else, without a reason.",
	}, func(ctx context.Context, _ *struct{}) (*result[MyChildren], error) {
		children, err := families.MyChildren(ctx)
		if err != nil {
			return nil, err
		}
		out := MyChildren{Items: make([]MyChild, 0, len(children))}
		for _, child := range children {
			item := MyChild{ID: child.ID, FullName: child.Name, UnitID: child.UnitID, UnitName: child.UnitName, Self: child.Self}
			if child.ClassName != "" {
				item.ClassName = &child.ClassName
			}
			out.Items = append(out.Items, item)
		}
		return &result[MyChildren]{Body: out}, nil
	})
}
