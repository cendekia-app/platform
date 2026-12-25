package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/payroll/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

const unavailable = "Data gaji belum bisa diperiksa"

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:          app.Refusal(403, "payroll-off", "Penggajian belum dibuka untuk sekolah ini"),
	domain.ErrOwnRun:       app.Refusal(403, "payroll-own-run", "Gaji yang Anda susun harus disetujui orang lain"),
	domain.ErrNoStaff:      app.Refusal(409, "payroll-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:     app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNameTaken:    app.Refusal(409, "payroll-component-exists", "Komponen dengan nama ini sudah ada"),
	domain.ErrMonthExists:  app.Refusal(409, "payroll-month-exists", "Gaji bulan ini sudah dibuat"),
	domain.ErrMonthOrder:   app.Refusal(409, "payroll-month-order", "Selesaikan bulan lain dulu, karena gaji setahun dihitung berurutan"),
	domain.ErrMonthRange:   app.Refusal(409, "payroll-month-range", "Bulan ini belum bisa dipakai"),
	domain.ErrNationalRate: app.Refusal(409, "payroll-rate-missing", "Tarif pajak atau BPJS untuk bulan ini belum ada di Cendekia"),
	domain.ErrSchoolRate:   app.Refusal(409, "payroll-rate-missing", "Isi dulu tarif BPJS sekolah untuk bulan ini"),
	domain.ErrNobody:       app.Refusal(409, "payroll-nobody", "Belum ada pegawai di gaji bulan ini"),
	domain.ErrNegativeNet:  app.Refusal(409, "payroll-net-negative", "Ada gaji bersih di bawah nol"),
	domain.ErrClosed:       app.Refusal(409, "payroll-run-closed", "Status gaji bulan ini sudah berubah"),
	domain.ErrKeyReused:    app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:  app.Refusal(503, "payroll-unavailable", unavailable),
	roster.ErrUnavailable:  app.Refusal(503, "payroll-unavailable", unavailable),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case errors.As(err, &version):
		return app.StaleVersion(version.Current)
	case errors.As(err, &field):
		return app.FieldProblem(field.Field, field.Message)
	}
	for reason, p := range known {
		if errors.Is(err, reason) {
			copied := *p
			return &copied
		}
	}
	return app.Failure(503, "Gaji belum bisa diproses", err)
}

// private runs a use case and shows what it returns to its reader only.
func private[D, T any](h Handler, run func() (D, error), show func(D) T) (*app.PrivateBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(show(out)), nil
}

func created[D, T any](h Handler, run func() (D, bool, error), show func(D) T) (*app.CreatedBody[T], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	out, replay, err := run()
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(show(out), replay), nil
}

// firstDay reads a month that the contract has checked already.
func firstDay(month string) value.Date {
	day, _ := value.ParseDate(month + "-01")
	return day
}

func (h Handler) listComponents(ctx context.Context, _ *struct{}) (*app.PrivateBody[PayComponentList], error) {
	return private(h, func() ([]domain.Component, error) { return h.service.Components(ctx) }, componentList)
}

func (h Handler) addComponent(ctx context.Context, in *addComponentInput) (*app.CreatedBody[PayComponent], error) {
	return created(h, func() (domain.Component, bool, error) {
		return h.service.AddComponent(ctx, in.Key, domain.Component{Name: in.Body.Name, Kind: in.Body.Kind})
	}, componentBody)
}

func (h Handler) saveComponent(ctx context.Context, in *saveComponentInput) (*app.PrivateBody[PayComponent], error) {
	return private(h, func() (domain.Component, error) {
		return h.service.SaveComponent(ctx, in.Version(), domain.Component{ID: in.ID, Name: in.Body.Name, Archived: in.Body.Archived})
	}, componentBody)
}

func (h Handler) listSetups(ctx context.Context, _ *struct{}) (*app.PrivateBody[PaySetupList], error) {
	return private(h, func() ([]application.PaidPerson, error) { return h.service.People(ctx) }, setupList)
}

func (h Handler) getSetup(ctx context.Context, in *StaffPath) (*app.PrivateBody[PaySetup], error) {
	return private(h, func() (application.PaidPerson, error) { return h.service.Person(ctx, in.Staff) }, setupBody)
}

func (h Handler) saveSetup(ctx context.Context, in *saveSetupInput) (*app.PrivateBody[PaySetup], error) {
	return private(h, func() (application.PaidPerson, error) {
		return h.service.SaveSetup(ctx, in.Version(), in.Body.setup(in.Staff))
	}, setupBody)
}

func (h Handler) getRates(ctx context.Context, _ *struct{}) (*app.PrivateBody[PayRates], error) {
	return private(h, func() (application.RateBook, error) { return h.service.Rates(ctx) }, ratesBody)
}

func (h Handler) saveRates(ctx context.Context, in *saveRatesInput) (*app.PrivateBody[PayRates], error) {
	b := in.Body
	next := domain.SchoolRates{From: firstDay(in.Month), Accident: b.AccidentRate, PensionCeiling: b.PensionCeiling, MinimumWage: b.MinimumWage, Source: b.Source}
	return private(h, func() (application.RateBook, error) { return h.service.SaveRates(ctx, in.Version(), next) }, ratesBody)
}

func (h Handler) listRuns(ctx context.Context, _ *struct{}) (*app.PrivateBody[PayRunList], error) {
	return private(h, func() ([]application.RunSummary, error) { return h.service.Runs(ctx) }, runList)
}

func (h Handler) addRun(ctx context.Context, in *addRunInput) (*app.CreatedBody[PayRun], error) {
	return created(h, func() (application.RunView, bool, error) {
		return h.service.CreateRun(ctx, in.Key, firstDay(in.Body.Month))
	}, runBody)
}

func (h Handler) getRun(ctx context.Context, in *RunPath) (*app.PrivateBody[PayRun], error) {
	return private(h, func() (application.RunView, error) { return h.service.Run(ctx, in.Run) }, runBody)
}

func (h Handler) rebuildRun(ctx context.Context, in *runInput) (*app.PrivateBody[PayRun], error) {
	return private(h, func() (application.RunView, error) { return h.service.Rebuild(ctx, in.Run, in.Version()) }, runBody)
}

func (h Handler) saveSlip(ctx context.Context, in *saveSlipInput) (*app.PrivateBody[PayRun], error) {
	lines := each(in.Body.Lines, func(l PaySlipLineForm) application.LineForm {
		return application.LineForm{Component: l.ComponentID, Lessons: l.Lessons, Amount: l.Amount}
	})
	return private(h, func() (application.RunView, error) {
		return h.service.SaveSlip(ctx, in.Run, in.Version(), in.Staff, in.Body.Final, lines)
	}, runBody)
}

func (h Handler) submitRun(ctx context.Context, in *runInput) (*app.PrivateBody[PayRun], error) {
	return private(h, func() (application.RunView, error) { return h.service.Submit(ctx, in.Run, in.Version()) }, runBody)
}

func (h Handler) decideRun(ctx context.Context, in *decideRunInput) (*app.PrivateBody[PayRun], error) {
	return private(h, func() (application.RunView, error) {
		return h.service.Decide(ctx, in.Run, in.Version(), in.Body.Decision, in.Body.Note)
	}, runBody)
}

func (h Handler) payRun(ctx context.Context, in *payRunInput) (*app.PrivateBody[PayRun], error) {
	return private(h, func() (application.RunView, error) { return h.service.Pay(ctx, in.Run, in.Version(), in.Body.PaidOn) }, runBody)
}

func (h Handler) myPayslips(ctx context.Context, _ *struct{}) (*app.PrivateBody[OwnPayslips], error) {
	return private(h, func() ([]application.Payslip, error) { return h.service.Mine(ctx) }, ownPayslips)
}
