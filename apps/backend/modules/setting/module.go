// Package setting owns each unit's typed policy settings with effective dates and maker-checker changes, custom
// fields on student, guardian and staff records, and gapless document number series. Roadmap: EP-09.
package setting

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/adapters/http"
)

// Name is the module's name: its database schema, URL segment and log field.
const Name = "setting"

// Module is the setting module. Its operations are contract stubs until ST-09.1 and its siblings land.
var Module = app.Module(app.Manifest{Name: Name, Kind: app.Platform, Requires: []string{"access", "audit"}},
	app.ProvideRoutes(func() app.Routes {
		return app.Routes{
			Module: Name, Title: "Cendekia Setting API",
			Description: "Each unit's own rules as typed policies with effective dates, changed with a second person's " +
				"approval when they touch money; custom fields on student, guardian and staff records; and document " +
				"number series that never repeat or skip.",
			Tags:      []*huma.Tag{{Name: "setting", Description: "Pengaturan unit"}},
			Contracts: http.RegisterContracts,
		}
	}),
)
