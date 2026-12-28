// Package modules lists every module the backend loads. Each command (cmd/api,
// cmd/worker, cmd/job) starts from this list, so a module's routes, event
// handlers and migrations reach every deploy unit without further wiring.
package modules

import (
	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/accounting"
	"github.com/cendekia-app/platform/apps/backend/modules/administration"
	"github.com/cendekia-app/platform/apps/backend/modules/admission"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	"github.com/cendekia-app/platform/apps/backend/modules/billing"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding"
	"github.com/cendekia-app/platform/apps/backend/modules/canteen"
	"github.com/cendekia-app/platform/apps/backend/modules/communication"
	"github.com/cendekia-app/platform/apps/backend/modules/consolidation"
	"github.com/cendekia-app/platform/apps/backend/modules/coop"
	"github.com/cendekia-app/platform/apps/backend/modules/course"
	"github.com/cendekia-app/platform/apps/backend/modules/diniyah"
	"github.com/cendekia-app/platform/apps/backend/modules/document"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/events"
	"github.com/cendekia-app/platform/apps/backend/modules/exam"
	"github.com/cendekia-app/platform/apps/backend/modules/finance"
	"github.com/cendekia-app/platform/apps/backend/modules/grading"
	"github.com/cendekia-app/platform/apps/backend/modules/hr"
	"github.com/cendekia-app/platform/apps/backend/modules/importer"
	"github.com/cendekia-app/platform/apps/backend/modules/inclusive"
	"github.com/cendekia-app/platform/apps/backend/modules/integration"
	"github.com/cendekia-app/platform/apps/backend/modules/learning"
	"github.com/cendekia-app/platform/apps/backend/modules/library"
	"github.com/cendekia-app/platform/apps/backend/modules/meals"
	"github.com/cendekia-app/platform/apps/backend/modules/notify"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/pkbm"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy"
	"github.com/cendekia-app/platform/apps/backend/modules/procurement"
	"github.com/cendekia-app/platform/apps/backend/modules/quality"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
	"github.com/cendekia-app/platform/apps/backend/modules/search"
	"github.com/cendekia-app/platform/apps/backend/modules/security"
	"github.com/cendekia-app/platform/apps/backend/modules/setting"
	"github.com/cendekia-app/platform/apps/backend/modules/tahfizh"
	"github.com/cendekia-app/platform/apps/backend/modules/transport"
	"github.com/cendekia-app/platform/apps/backend/modules/vocational"
)

// Catalog is every module, platform modules first. Adding a module is one
// line here; fx wires its dependencies, routes, handlers and migrations.
var Catalog = []app.Unit{
	auth.Module,
	org.Module,
	access.Module,
	audit.Module,
	privacy.Module,
	entitlement.Module,
	people.Module,
	roster.Module,
	setting.Module,
	importer.Module,
	notify.Module,
	document.Module,
	billing.Module,
	search.Module,
	integration.Module,
	finance.Module,
	academic.Module,
	attendance.Module,
	grading.Module,
	learning.Module,
	exam.Module,
	communication.Module,
	affairs.Module,
	administration.Module,
	library.Module,
	admission.Module,
	quality.Module,
	tahfizh.Module,
	diniyah.Module,
	boarding.Module,
	vocational.Module,
	preschool.Module,
	inclusive.Module,
	pkbm.Module,
	course.Module,
	hr.Module,
	payroll.Module,
	accounting.Module,
	procurement.Module,
	canteen.Module,
	coop.Module,
	transport.Module,
	consolidation.Module,
	security.Module,
	events.Module,
	meals.Module,
}

// All is the whole catalog as one fx option.
var All = func() fx.Option {
	opts := make([]fx.Option, len(Catalog))
	for i, u := range Catalog {
		opts[i] = u
	}
	return fx.Options(fx.Options(opts...), BindRelations)
}()
