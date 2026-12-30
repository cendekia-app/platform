package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/hr/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

const unavailable = "Data kepegawaian belum bisa diperiksa"

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrCircle:         app.Refusal(409, "hr-circle", "Hubungan atasan membentuk lingkaran"),
	domain.ErrPeriodConflict: app.Refusal(409, "hr-period-conflict", "Tanggal bertabrakan dengan catatan lain"),
	roster.ErrOff:            app.Refusal(403, "hr-off", "Kepegawaian belum dibuka untuk sekolah ini"),
	domain.ErrNotYours:       app.Refusal(403, "hr-not-yours", "Anda tidak berwenang untuk cuti ini"),
	domain.ErrOwnLeave:       app.Refusal(403, "hr-own-leave", "Cuti sendiri atau yang Anda catat harus diputuskan orang lain"),
	domain.ErrNoStaff:        app.Refusal(409, "hr-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:       app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrTooLong:        app.Refusal(409, "hr-contract-too-long", "Kontrak kerja paling lama 5 tahun"),
	domain.ErrPaperOverlap:   app.Refusal(409, "hr-contract-overlap", "Tanggalnya bertabrakan dengan kontrak lain"),
	domain.ErrPaperEnded:     app.Refusal(409, "hr-contract-ended", "Kontrak ini sudah diakhiri"),
	domain.ErrLeaveOverlap:   app.Refusal(409, "hr-leave-overlap", "Sudah ada cuti lain di tanggal ini"),
	domain.ErrAllowance:      app.Refusal(409, "hr-allowance", "Sisa cuti tahunan tidak cukup"),
	domain.ErrNoOpenDay:      app.Refusal(409, "hr-no-open-day", "Sekolah libur di semua tanggal ini"),
	domain.ErrDecided:        app.Refusal(409, "hr-decided", "Status cuti ini sudah berubah"),
	domain.ErrKeyReused:      app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable:    app.Refusal(503, "hr-unavailable", unavailable),
	roster.ErrUnavailable:    app.Refusal(503, "hr-unavailable", unavailable),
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
	return app.Failure(503, "Data kepegawaian belum bisa diproses", err)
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

func (h Handler) listEmployees(ctx context.Context, _ *struct{}) (*app.PrivateBody[EmployeeList], error) {
	return private(h, func() ([]application.Employee, error) { return h.service.Employees(ctx) }, employeeList)
}

func (h Handler) getEmployee(ctx context.Context, in *StaffPath) (*app.PrivateBody[Employee], error) {
	return private(h, func() (application.EmployeeFile, error) { return h.service.Employee(ctx, in.ID) }, employeeBody)
}

func (h Handler) saveEmployment(ctx context.Context, in *saveEmploymentInput) (*app.PrivateBody[Employee], error) {
	return private(h, func() (application.EmployeeFile, error) {
		return h.service.SaveEmployment(ctx, in.Version(), in.Body.employment(in.ID))
	}, employeeBody)
}

func (h Handler) addContract(ctx context.Context, in *addContractInput) (*app.CreatedBody[Employee], error) {
	paper := in.Body.paper()
	paper.Staff = in.Body.StaffID
	return created(h, func() (application.EmployeeFile, bool, error) { return h.service.AddPaper(ctx, in.Key, paper) }, employeeBody)
}

func (h Handler) saveContract(ctx context.Context, in *saveContractInput) (*app.PrivateBody[Employee], error) {
	next := in.Body.paper()
	next.ID = in.ID
	return private(h, func() (application.EmployeeFile, error) { return h.service.SavePaper(ctx, in.Version(), next) }, employeeBody)
}

func (h Handler) endContract(ctx context.Context, in *endContractInput) (*app.PrivateBody[Employee], error) {
	return private(h, func() (application.EmployeeFile, error) {
		return h.service.EndPaper(ctx, in.ID, in.Version(), in.Body.EndedOn, in.Body.Reason)
	}, employeeBody)
}

func (h Handler) listLeaves(ctx context.Context, in *listLeavesInput) (*app.PrivateBody[StaffLeavePage], error) {
	return private(h, func() (application.LeavePage, error) {
		return h.service.Leaves(ctx, application.LeaveFilter{State: in.State, Before: in.Cursor, Limit: in.Limit})
	}, leavePage)
}

func (h Handler) myLeave(ctx context.Context, _ *struct{}) (*app.PrivateBody[OwnStaffLeave], error) {
	return private(h, func() (application.OwnLeave, error) { return h.service.Mine(ctx) }, ownLeaveBody)
}

func (h Handler) measureLeave(ctx context.Context, in *measureInput) (*app.PrivateBody[StaffLeaveDays], error) {
	return private(h, func() (application.Measured, error) { return h.service.Measure(ctx, in.StartsOn, in.EndsOn) }, leaveDaysBody)
}

func (h Handler) askLeave(ctx context.Context, in *askLeaveInput) (*app.CreatedBody[StaffLeave], error) {
	return created(h, func() (application.LeaveView, bool, error) { return h.service.Ask(ctx, in.Key, in.Body.leave()) }, leaveBody)
}

func (h Handler) decideLeave(ctx context.Context, in *decideLeaveInput) (*app.PrivateBody[StaffLeave], error) {
	return private(h, func() (application.LeaveView, error) {
		return h.service.Decide(ctx, in.ID, in.Version(), in.Body.State, in.Body.Note)
	}, leaveBody)
}

func (h Handler) withdrawLeave(ctx context.Context, in *withdrawLeaveInput) (*app.PrivateBody[StaffLeave], error) {
	return private(h, func() (application.LeaveView, error) { return h.service.Withdraw(ctx, in.ID, in.Version()) }, leaveBody)
}

func (h Handler) getLeaveRules(ctx context.Context, _ *struct{}) (*app.PrivateBody[StaffLeaveRules], error) {
	return private(h, func() (domain.LeaveRules, error) { return h.service.Rules(ctx) }, leaveRulesBody)
}

func (h Handler) saveLeaveRules(ctx context.Context, in *saveLeaveRulesInput) (*app.PrivateBody[StaffLeaveRules], error) {
	return private(h, func() (domain.LeaveRules, error) {
		return h.service.SaveRules(ctx, in.Version(), domain.LeaveRules{AnnualDays: in.Body.AnnualDays, AfterMonths: in.Body.AfterMonths})
	}, leaveRulesBody)
}
