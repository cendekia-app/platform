package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/privacy/internal/application"
)

type Handler struct {
	Incidents               IncidentStore // nil leaves incidents unavailable
	Requests                application.Requests
	RequestsEnabled         bool
	Consent                 *application.Consent
	Register                application.Register
	Enabled, ConsentEnabled bool
}

func (h Handler) decide(ctx context.Context, in *createDecisionInput) (*result[ConsentDecision], error) {
	b := in.Body
	d, err := h.Consent.Record(ctx, application.Decision{StudentID: b.StudentID, GuardianID: b.GuardianID, AuthorityID: b.AuthorityID, PurposeID: b.PurposeID, NoticeID: b.NoticeID, Decision: b.Decision, Evidence: b.Evidence, UploadID: b.UploadID.Value, DecidedOn: b.DecidedOn}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return &result[ConsentDecision]{Body: ConsentDecision(d)}, nil
}

func decisionProblem(err error) error {
	titles := map[application.Problem]string{
		application.MissingRoles: "Peran pengelola data belum tersedia. Hubungi pengelola yayasan.",
		application.Evidence:     "Lampirkan foto formulir yang ditandatangani",
		application.Guardian:     "Wali tidak ditemukan",
		application.Authority:    "Kewenangan wali belum terverifikasi",
		application.Inactive:     "Tujuan persetujuan ini sudah tidak aktif",
		application.WrongNotice:  "Versi pemberitahuan privasi tidak sesuai tanggal persetujuan",
		application.InvalidDate:  "Gunakan tanggal hari ini atau paling lama 30 hari lalu",
	}
	var p application.Problem
	if !errors.As(err, &p) || titles[p] == "" {
		return app.Failure(503, "Persetujuan belum bisa dicatat. Coba lagi sebentar lagi.", err)
	}
	status := 422
	if p == application.MissingRoles {
		status = 503
	}
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + string(p), Status: status, Title: titles[p]}
}
