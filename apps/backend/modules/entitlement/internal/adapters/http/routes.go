// Package http is entitlement's HTTP adapter.
package http

import (
	"context"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement/internal/application"
)

type result[T any] struct{ Body T }

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"[1-9][0-9]{0,9}\"$" doc:"Quoted record version."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

// Page100 is a page of up to 200 records, 100 by default.
type Page100 struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"100" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

// Page50 is a page of up to 200 records, 50 by default.
type Page50 struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]+$" doc:"Opaque token returned by the previous page."`
}

type listAgreementsInput struct {
	Page50
	FoundationID string `query:"foundationId" format:"uuid" maxLength:"36" doc:"Only this foundation's agreements."`
	ActiveOn     string `query:"activeOn" format:"date" maxLength:"10" doc:"Only agreements covering this day."`
}

type createAgreementInput struct {
	CreationHeaders
	Body AgreementCreate
}

type AgreementPath struct {
	AgreementID value.ID `path:"agreementId" format:"uuid" maxLength:"36" doc:"Agreement ID."`
}

type updateAgreementInput struct {
	AgreementPath
	VersionHeaders
	Body AgreementUpdate
}

type listActivationsInput struct {
	AgreementPath
	Page100
	UnitID string `query:"unitId" format:"uuid" maxLength:"36" doc:"Only this unit's activations."`
	Module string `query:"module" maxLength:"31" pattern:"^[a-z][a-z0-9]{1,30}$" doc:"Only this module's activations."`
}

type createActivationInput struct {
	AgreementPath
	CreationHeaders
	Body ActivationCreate
}

type updateActivationInput struct {
	ActivationID value.ID `path:"activationId" format:"uuid" maxLength:"36" doc:"Activation ID."`
	VersionHeaders
	Body ActivationUpdate
}

type listQuotaChecksInput struct {
	AgreementPath
	Page50
	Allowed server.OptionalBool `query:"allowed" doc:"Only allowed or only refused checks; absent means both."`
}

type listFlagValuesInput struct {
	Page100
	Key    string `query:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" doc:"Only this flag's values."`
	UnitID string `query:"unitId" format:"uuid" maxLength:"36" doc:"Only this unit's values."`
	Scope  string `query:"scope" enum:"global,unit" doc:"Only global or only unit values."`
}

type createFlagValueInput struct {
	CreationHeaders
	Body FeatureFlagValueCreate
}

type FlagValuePath struct {
	FlagValueID value.ID `path:"flagValueId" format:"uuid" maxLength:"36" doc:"Feature flag value ID."`
}

type updateFlagValueInput struct {
	FlagValuePath
	VersionHeaders
	Body FeatureFlagValueUpdate
}

type removeFlagValueInput struct {
	FlagValuePath
	Body FeatureFlagValueRemove
}

type listFlagChangesInput struct {
	Page50
	Key    string `query:"key" maxLength:"80" pattern:"^[a-z][a-z0-9]*\\.[a-z][a-z0-9_]*$" doc:"Only this flag's changes."`
	UnitID string `query:"unitId" format:"uuid" maxLength:"36" doc:"Only changes to this unit's values."`
}

// RegisterContracts serves the unit catalogue alongside the console contracts.
func RegisterContracts(c app.Contracts, a *application.Access, keys map[string]string) {
	registerUnit(c, a, keys)
	registerAgreements(c)
	registerFlags(c)
}

func registerUnit(c app.Contracts, a *application.Access, keys map[string]string) {
	modules := make([]string, 0, len(keys))
	for _, key := range keys {
		modules = append(modules, key)
	}
	slices.Sort(modules)
	modules = slices.Compact(modules)
	app.Handle[Page100, result[UnitEntitlementList]](c, "unit", "entitlement.module.read", huma.Operation{
		OperationID: "listUnitEntitlements", Method: "GET", Path: "/entitlements",
		Summary: "Daftar hak modul unit", Description: "Every catalogue module with its state today, ordered by module.",
	}, func(ctx context.Context, in *Page100) (*result[UnitEntitlementList], error) {
		rows, on, err := a.Calendar(ctx)
		if err != nil {
			return nil, app.Problem(503, "Hak modul belum bisa dimuat", nil)
		}
		limit := int(in.Limit)
		if limit == 0 {
			limit = 100
		}
		out := UnitEntitlementList{Items: []UnitEntitlement{}}
		for _, key := range modules {
			if key <= in.Cursor {
				continue
			}
			if len(out.Items) == limit {
				out.NextCursor = &out.Items[limit-1].Module
				break
			}
			state, period := application.Select(rows, key, on)
			title := titles[key]
			if title == "" {
				title = key
			}
			item := UnitEntitlement{Module: key, Title: title, State: state}
			if period != nil {
				item.ActivationID = &period.ID
				item.StartsOn = &period.Start
				item.EndsOn = &period.End
			}
			out.Items = append(out.Items, item)
		}
		return &result[UnitEntitlementList]{Body: out}, nil
	})
	app.Stub[struct{}, result[StudentQuota]](c, "unit", "entitlement.quota.read", huma.Operation{
		OperationID: "getStudentQuota", Method: "GET", Path: "/student-quota",
		Summary: "Kuota siswa", Description: "The foundation's quota under today's agreement. Problems: no-agreement.",
		Errors: []int{404},
	})
	app.Stub[struct{}, result[CurrentAgreement]](c, "unit", "entitlement.agreement.read", huma.Operation{
		OperationID: "getCurrentAgreement", Method: "GET", Path: "/agreement",
		Summary:     "Perjanjian layanan yang berlaku",
		Description: "The foundation's agreement covering today with its quota and latest active count. Problems: no-agreement.",
		Errors:      []int{404},
	})
	app.Stub[Page100, result[UnitFlagList]](c, "unit", "entitlement.unit_flag.read", huma.Operation{
		OperationID: "listUnitFlags", Method: "GET", Path: "/flags",
		Summary: "Daftar fitur unit", Description: "Client flags with their value for the unit, ordered by key.",
	})
}

func registerAgreements(c app.Contracts) {
	app.Stub[Page100, result[ModuleCatalogueList]](c, "console", "entitlement.agreement.read", huma.Operation{
		OperationID: "listModuleCatalogue", Method: "GET", Path: "/console/modules",
		Summary: "Katalog modul", Description: "Ordered by key.",
	})
	app.Stub[listAgreementsInput, result[AgreementList]](c, "console", "entitlement.agreement.read", huma.Operation{
		OperationID: "listAgreements", Method: "GET", Path: "/console/agreements",
		Summary: "Daftar perjanjian layanan", Description: "Latest start first, then ID.",
	})
	app.Stub[createAgreementInput, result[Agreement]](c, "console", "entitlement.agreement.create", huma.Operation{
		OperationID: "createAgreement", Method: "POST", Path: "/console/agreements",
		Summary: "Buat perjanjian layanan", DefaultStatus: 201,
		Description: "Problems: invalid-date-range, agreement-overlap, foundation-not-found, unknown-plan.",
		RequestBody: &huma.RequestBody{Description: "The agreement's terms."},
	})
	app.Stub[AgreementPath, result[Agreement]](c, "console", "entitlement.agreement.read", huma.Operation{
		OperationID: "getAgreement", Method: "GET", Path: "/console/agreements/{agreementId}",
		Summary: "Detail perjanjian layanan", Description: "One agreement.",
	})
	app.Stub[updateAgreementInput, result[Agreement]](c, "console", "entitlement.agreement.update", huma.Operation{
		OperationID: "updateAgreement", Method: "PATCH", Path: "/console/agreements/{agreementId}",
		Summary: "Ubah perjanjian layanan", Errors: []int{412, 428},
		Description: "Problems: invalid-date-range, end-date-in-past, start-date-passed, agreement-overlap, " +
			"activation-outside-agreement, unknown-plan.",
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	})
	app.Stub[listActivationsInput, result[ActivationList]](c, "console", "entitlement.activation.read", huma.Operation{
		OperationID: "listActivations", Method: "GET", Path: "/console/agreements/{agreementId}/activations",
		Summary: "Daftar aktivasi modul", Description: "Ordered by unit, module, start, then ID.",
	})
	app.Stub[createActivationInput, result[Activation]](c, "console", "entitlement.activation.create", huma.Operation{
		OperationID: "createActivation", Method: "POST", Path: "/console/agreements/{agreementId}/activations",
		Summary: "Aktifkan modul", DefaultStatus: 201, Errors: []int{409},
		Description: "Problems: unit-not-in-foundation, unknown-module, invalid-date-range, dates-outside-agreement, " +
			"activation-overlap, core-required, activation-precondition-failed.",
		RequestBody: &huma.RequestBody{Description: "The unit, module and dates."},
	})
	app.Stub[updateActivationInput, result[Activation]](c, "console", "entitlement.activation.update", huma.Operation{
		OperationID: "updateActivation", Method: "PATCH", Path: "/console/activations/{activationId}",
		Summary: "Ubah aktivasi modul", Errors: []int{412, 428},
		Description: "Problems: invalid-date-range, end-date-in-past, start-date-passed, dates-outside-agreement, " +
			"activation-overlap, core-required.",
		RequestBody: &huma.RequestBody{Description: "The changed dates."},
	})
	app.Stub[listQuotaChecksInput, result[QuotaCheckList]](c, "console", "entitlement.agreement.read", huma.Operation{
		OperationID: "listQuotaChecks", Method: "GET", Path: "/console/agreements/{agreementId}/quota-checks",
		Summary: "Daftar pemeriksaan kuota", Description: "Newest first, then ID.",
	})
}

func registerFlags(c app.Contracts) {
	app.Stub[Page100, result[FeatureFlagList]](c, "console", "entitlement.flag.read", huma.Operation{
		OperationID: "listFeatureFlags", Method: "GET", Path: "/console/flags",
		Summary: "Daftar fitur yang dapat diatur", Description: "Declared flags by key.",
	})
	app.Stub[listFlagValuesInput, result[FeatureFlagValueList]](c, "console", "entitlement.flag.read", huma.Operation{
		OperationID: "listFeatureFlagValues", Method: "GET", Path: "/console/flag-values",
		Summary: "Daftar pengaturan fitur", Description: "Ordered by key, global first, then unit and ID.",
	})
	app.Stub[createFlagValueInput, result[FeatureFlagValue]](c, "console", "entitlement.flag.update", huma.Operation{
		OperationID: "createFeatureFlagValue", Method: "POST", Path: "/console/flag-values",
		Summary: "Buat pengaturan fitur", DefaultStatus: 201, Errors: []int{409},
		Description: "Records the change with its reason. Problems: unknown-flag, flag-value-exists, unit-not-found.",
		RequestBody: &huma.RequestBody{Description: "The flag, its scope and value, and why."},
	})
	app.Stub[updateFlagValueInput, result[FeatureFlagValue]](c, "console", "entitlement.flag.update", huma.Operation{
		OperationID: "updateFeatureFlagValue", Method: "PATCH", Path: "/console/flag-values/{flagValueId}",
		Summary: "Ubah pengaturan fitur", Description: "Records the change with its reason.", Errors: []int{412, 428},
		RequestBody: &huma.RequestBody{Description: "The new value and why."},
	})
	app.Stub[removeFlagValueInput, result[FeatureFlagChange]](c, "console", "entitlement.flag.update", huma.Operation{
		OperationID: "removeFeatureFlagValue", Method: "POST", Path: "/console/flag-values/{flagValueId}/remove",
		Summary: "Hapus pengaturan fitur", Errors: []int{409},
		Description: "The key falls back to the global value or the default; returns the recorded change. " +
			"Problems: already-removed.",
		RequestBody: &huma.RequestBody{Description: "Why the value is removed."},
	})
	app.Stub[listFlagChangesInput, result[FeatureFlagChangeList]](c, "console", "entitlement.flag.read", huma.Operation{
		OperationID: "listFeatureFlagChanges", Method: "GET", Path: "/console/flag-changes",
		Summary: "Riwayat pengaturan fitur", Description: "Newest first, then ID.",
	})
}

var titles = map[string]string{
	"core":           "Data Dasar",
	"finance":        "Keuangan Siswa",
	"academic":       "Akademik",
	"attendance":     "Kehadiran",
	"admission":      "Penerimaan Siswa",
	"course":         "Kursus",
	"coop":           "Koperasi",
	"affairs":        "Kesiswaan",
	"learning":       "Pembelajaran",
	"diniyah":        "Diniyah",
	"communication":  "Komunikasi",
	"administration": "Tata Usaha",
	"consolidation":  "Konsolidasi",
	"accounting":     "Akuntansi",
	"hr":             "Kepegawaian",
	"inclusive":      "Pendidikan Inklusif",
	"pkbm":           "PKBM",
	"canteen":        "Kantin",
	"boarding":       "Asrama",
	"vocational":     "Kejuruan",
	"grading":        "Penilaian",
	"quality":        "Mutu",
	"tahfizh":        "Tahfizh",
	"exam":           "Ujian",
	"library":        "Perpustakaan",
	"payroll":        "Penggajian",
	"transport":      "Transportasi",
	"procurement":    "Pengadaan",
	"preschool":      "PAUD",
}
