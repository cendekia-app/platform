package http

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/entitlement"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

type Students struct {
	Guardians application.Guardians
	Transfers application.Transfers
	Use       *application.Students
	Directory application.Directory
	Access    access.Service
	Core      entitlement.Service
	Audit     audit.Service
	Staff     *application.Staff
	Clock     value.Clock
	Peers     org.TransferDirectory
	Cards     *application.Cards
	Biodata   *application.Biodata
	Custom    *application.Custom
}

func (p *PossibleDuplicateProblem) Error() string { return p.Title }

func (p *PossibleDuplicateProblem) GetStatus() int { return 422 }

func (p *PossibleDuplicateProblem) ContentType(string) string { return "application/problem+json" }

// indonesianCount groups thousands with ".", as in 1.000.
func indonesianCount(n int32) string {
	s := strconv.Itoa(int(n))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

func studentError(err error) error {
	if ids, ok := application.IsPossibleDuplicate(err); ok {
		return &PossibleDuplicateProblem{Type: possibleDuplicate, Title: "Siswa mungkin sudah terdaftar", Status: 422, CandidateIDs: ids}
	}
	var quota *domain.StudentQuotaError
	if errors.As(err, &quota) {
		return &app.ProblemDetails{
			Type:   "https://cendekia.app/problems/student-quota-exceeded",
			Title:  "Kuota siswa yayasan sudah penuh (" + indonesianCount(quota.Limit) + " siswa). Hubungi tim Cendekia untuk menambah kuota.",
			Status: 422,
			Errors: []app.ProblemDetail{{Location: "quota.limit", Message: strconv.Itoa(int(quota.Limit))}},
		}
	}
	for _, p := range []struct {
		err         error
		status      int
		slug, title string
	}{
		{domain.ErrBiodataOff, 403, "biodata-off", "Biodata lengkap belum dibuka untuk sekolah ini"},
		{domain.ErrCardsOff, 409, "cards-off", "Kartu belum diaktifkan untuk sekolah ini"},
		{domain.ErrCardBlocked, 409, "card-blocked", "Kartu ini sudah diblokir"},
		{domain.ErrHolderLeft, 409, "card-holder-left", "Pemilik kartu sudah tidak aktif di sekolah ini"},
		{application.ErrDestination, 422, "destination-unit-invalid", "Pilih unit lain di yayasan ini"},
		{application.ErrAccepted, 409, "transfer-already-accepted", "Unit tujuan sudah menerima siswa"},
		{application.ErrPending, 409, "transfer-not-pending", "Mutasi sudah diproses atau kedaluwarsa"},
		{application.ErrReinstate, 409, "student-not-reinstatable", "Siswa sudah aktif"},
		{application.ErrGuardianExists, 409, "guardian-exists", "Wali dengan NIK ini sudah terdaftar di yayasan"},
		{application.ErrGuardianDuplicate, 422, "possible-duplicate-guardian", "Nomor HP ini sudah dipakai wali lain"},
		{application.ErrGuardianLinked, 409, "guardian-already-linked", "Wali sudah terhubung dengan siswa ini"},
		{application.ErrGuardianMatch, 404, "no-guardian-match", "Wali tidak ditemukan"},
		{application.ErrLinkEnded, 409, "link-ended", "Hubungan sudah berakhir"},
		{application.ErrPINExists, 409, "pin-already-set", "Wali sudah punya PIN"},
		{application.ErrNoPIN, 409, "pin-not-set", "Wali belum punya PIN"},
		{application.ErrPINMismatch, 422, "pin-mismatch", "Kedua PIN tidak sama"},
		{application.ErrWeakPIN, 422, "pin-too-simple", "PIN terlalu mudah ditebak"},
		{application.ErrEvidence, 422, "validation-failed", "Periksa bukti dan masa berlaku kewenangan"},
		{application.ErrAudit, 503, "audit-unavailable", "Pencatatan aktivitas belum tersedia"},
		{application.ErrUnavailable, 501, "not-implemented", "Fitur ini belum tersedia"},
		{domain.ErrNotFound, 404, "not-found", "Data tidak ditemukan"},
		{domain.ErrStaffExists, 409, "staff-exists", "Pegawai sudah terdaftar di yayasan ini"},
		{domain.ErrAssignmentExists, 409, "assignment-exists", "Pegawai sudah punya jabatan ini di unit ini"},
		{domain.ErrAssignmentEnded, 409, "assignment-ended", "Tugas pegawai sudah berakhir"},
		{domain.ErrNoStaffMatch, 404, "no-staff-match", "Pegawai tidak ditemukan"},
		{domain.ErrMatchTokenInvalid, 422, "match-token-invalid", "Hasil pencarian sudah kedaluwarsa, cari ulang"},
		{application.ErrRateLimited, 429, "rate-limited", "Terlalu banyak pencarian, coba lagi nanti"},
		{access.ErrNotFound, 404, "not-found", "Siswa tidak ditemukan"},
		{access.ErrForbidden, 403, "forbidden", "Anda tidak punya akses"},
		{entitlement.ErrModuleNotActive, 403, "module-not-active", "Modul belum aktif"},
		{entitlement.ErrModuleReadOnly, 403, "module-read-only", "Modul hanya bisa dibaca"},
		{domain.ErrDuplicateNISN, 409, "duplicate-nisn", "NISN sudah dipakai siswa lain di unit ini"},
		{domain.ErrDuplicateNIS, 409, "duplicate-nis", "NIS sudah dipakai siswa lain di unit ini"},
		{domain.ErrStudentReadOnly, 409, "student-read-only", "Data siswa ini hanya bisa dilihat"},
		{domain.ErrStudentNotActive, 409, "student-read-only", "Data siswa ini hanya bisa dilihat"},
		{domain.ErrVersionMismatch, 412, "version-conflict", "Data sudah berubah, muat ulang untuk melihat perubahan"},
		{domain.ErrStudentQuotaExceeded, 422, "student-quota-exceeded", "Kuota siswa yayasan sudah penuh, hubungi dukungan"},
		{domain.ErrIdempotencyKeyReused, 409, "idempotency-key-reused", "Kunci idempotensi sudah dipakai"},
		{domain.ErrCandidateUnavailable, 422, "validation-failed", "Data pengenal tidak tersedia untuk diperiksa"},
	} {
		if errors.Is(err, p.err) {
			return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + p.slug, Title: p.title, Status: p.status}
		}
	}
	var invalid *domain.ValidationError
	var field *domain.FieldError
	if errors.As(err, &field) {
		invalid = &domain.ValidationError{Fields: []*domain.FieldError{field}}
	}
	if invalid != nil || errors.As(err, &invalid) {
		p := &app.ProblemDetails{Type: "https://cendekia.app/problems/validation-failed", Title: "Periksa kembali data yang diisi", Status: 422}
		for _, f := range invalid.Fields {
			p.Errors = append(p.Errors, app.ProblemDetail{Location: f.Location, Message: f.Message})
		}
		return p
	}
	return app.Failure(503, "Layanan siswa belum tersedia", err)
}

func (h *Students) allow(ctx context.Context, action string, id *value.ID, write bool) error {
	if h.Access == nil || h.Core == nil {
		return studentError(application.ErrUnavailable)
	}
	if err := h.Access.Can(ctx, "people.student."+action, access.Target{StudentID: id}); err != nil {
		return studentError(err)
	}
	if err := h.Core.Check(ctx, "core", write); err != nil {
		return studentError(err)
	}
	if write && h.Audit == nil {
		return studentError(application.ErrAudit)
	}
	return nil
}

func (h *Students) recordRead(ctx context.Context, op string, id value.ID) error {
	// Both are views. The operation identifies a full NIK reveal separately from masked detail.
	if h.Audit == nil || h.Audit.RecordRead(ctx, audit.Read{Operation: op, Purpose: "view", TargetType: "people.student", TargetIDs: []value.ID{id}, TargetCount: 1}) != nil {
		return studentError(application.ErrAudit)
	}
	return nil
}

func optional[T comparable](v T) *T {
	var zero T
	if v == zero {
		return nil
	}
	return &v
}

func get[T any](v server.PatchValue[T]) T {
	if v.Value == nil {
		var zero T
		return zero
	}
	return *v.Value
}

func patch(v server.Clearable[string]) *string {
	if v.Cleared() {
		return new(string)
	}
	return v.Value
}

func version(v string) int32 {
	n, _ := strconv.ParseInt(strings.Trim(v, "\""), 10, 32)
	return int32(n)
}

func summary(s domain.Student) StudentSummary {
	return StudentSummary{ID: s.ID, FullName: s.FullName, Gender: Gender(s.Gender), NIS: optional(s.NIS), Status: StudentStatus(s.Status), Version: s.Version}
}

func identityStatus(v string, pending bool) string {
	if v != "" && !pending {
		return "verified"
	}
	return "pending"
}

func (h *Students) detail(ctx context.Context, op string, s domain.Student, err error) (*result[Student], error) {
	if err != nil {
		return nil, studentError(err)
	}
	if err := h.recordRead(ctx, op, s.ID); err != nil {
		return nil, err
	}
	out := Student{StudentSummary: summary(s), BirthDate: s.BirthDate, BirthPlace: optional(s.BirthPlace), NIKMasked: optional(domain.MaskNIK(s.NIK)), Address: optional(s.Address), StatusSince: s.StatusSince, CreatedAt: s.CreatedAt, OriginSchoolName: optional(s.Admission.OriginSchoolName), OriginNPSN: optional(s.Admission.OriginNPSN), TransferredFromUnitID: s.SourceUnit}
	if h.Access.Can(ctx, "people.student.update", access.Target{StudentID: &s.ID}) == nil {
		out.IdentityStatus = &IdentityStatus{NISN: identityStatus(s.NISN, s.PendingNISN), NIK: identityStatus(s.NIK, s.PendingNIK)}
		out.NISN = optional(s.NISN)
	}
	return &result[Student]{out}, nil
}

func (h *Students) listStudents(ctx context.Context, in *listStudentsInput) (*result[StudentSummaryPage], error) {
	if err := h.allow(ctx, "list", nil, false); err != nil {
		return nil, err
	}
	rows, next, err := h.Directory.SearchStatus(ctx, domain.NameKey(in.Q), in.Status, in.Cursor, in.Limit)
	if err != nil {
		return nil, studentError(err)
	}
	items := make([]StudentSummary, len(rows))
	for i, s := range rows {
		items[i] = summary(s)
	}
	if scope, ok := tenancy.From(ctx); ok && scope.Support != "" {
		ids := make([]value.ID, len(items))
		for i, item := range items {
			ids[i] = item.ID
		}
		if h.Audit == nil || h.Audit.RecordRead(ctx, audit.Read{Operation: "listStudents", Purpose: "support", TargetType: "people.student", TargetIDs: ids}) != nil {
			return nil, studentError(application.ErrAudit)
		}
	}
	return &result[StudentSummaryPage]{StudentSummaryPage{Items: items, NextCursor: optional(next)}}, nil
}

func (h *Students) getStudent(ctx context.Context, in *StudentPath) (*result[Student], error) {
	if err := h.allow(ctx, "read", &in.StudentID, false); err != nil {
		return nil, err
	}
	s, err := h.Use.Get(ctx, in.StudentID)
	return h.detail(ctx, "getStudent", s, err)
}

func (h *Students) revealStudentNik(ctx context.Context, in *StudentPath) (*result[StudentNIK], error) {
	if err := h.allow(ctx, "reveal", &in.StudentID, false); err != nil {
		return nil, err
	}
	if err := h.recordRead(ctx, "revealStudentNik", in.StudentID); err != nil {
		return nil, err
	}
	nik, err := h.Directory.Reveal(ctx, in.StudentID)
	if err != nil {
		return nil, studentError(err)
	}
	return &result[StudentNIK]{StudentNIK{NIK: nik}}, nil
}

func (h *Students) intake(ctx context.Context, checks []StudentIdentityCheck) (*application.Intake, error) {
	by, err := h.Access.CurrentStaff(ctx)
	if err != nil {
		return nil, studentError(err)
	}
	if by == (value.ID{}) {
		return nil, studentError(access.ErrForbidden)
	}
	input := &application.Intake{By: by, Checks: map[string]domain.IssuerCheck{}}
	for _, c := range checks {
		if _, ok := input.Checks[c.Kind]; ok {
			return nil, studentError(&domain.FieldError{Location: "body.identityChecks", Message: "Cukup satu pemeriksaan per pengenal"})
		}
		input.Checks[c.Kind] = domain.IssuerCheck{CheckedOn: c.CheckedOn, Source: c.Source, Outcome: c.Result}
	}
	return input, nil
}

func writeSummary(s domain.Student, err error) (*result[StudentSummary], error) {
	if err != nil {
		return nil, studentError(err)
	}
	return &result[StudentSummary]{summary(s)}, nil
}
func (h *Students) createStudent(ctx context.Context, in *createStudentInput) (*result[StudentSummary], error) {
	if err := h.allow(ctx, "create", nil, true); err != nil {
		return nil, err
	}
	b := in.Body
	intake, err := h.intake(ctx, get(b.IdentityChecks))
	if err != nil {
		return nil, err
	}
	d := domain.StudentInput{FullName: b.FullName, Gender: string(b.Gender), BirthDate: b.BirthDate, BirthPlace: get(b.BirthPlace), NIS: get(b.NIS), NISN: get(b.NISN), NIK: get(b.NIK), Address: get(b.Address)}
	d.Admission.Kind = b.Admission.Kind
	d.Admission.OriginSchoolName = get(b.Admission.OriginSchoolName)
	d.Admission.OriginNPSN = get(b.Admission.OriginNPSN)
	s, err := h.Use.Create(ctx, application.CreateStudent{Key: in.Key, Input: d, AcknowledgePossibleDuplicate: get(b.AcknowledgePossibleDuplicate), Intake: intake})
	return writeSummary(s, err)
}

func (h *Students) updateStudent(ctx context.Context, in *updateStudentInput) (*result[StudentSummary], error) {
	if err := h.allow(ctx, "update", &in.StudentID, true); err != nil {
		return nil, err
	}
	b := in.Body
	intake, err := h.intake(ctx, get(b.IdentityChecks))
	if err != nil {
		return nil, err
	}
	p := domain.StudentPatch{FullName: b.FullName.Value, Gender: (*string)(b.Gender.Value), BirthDate: b.BirthDate.Value, BirthPlace: patch(b.BirthPlace), NIS: patch(b.NIS), NISN: patch(b.NISN), NIK: patch(b.NIK), Address: patch(b.Address)}
	s, err := h.Use.EditReviewed(ctx, in.StudentID, p, version(in.IfMatch), intake)
	return writeSummary(s, err)
}

func (h *Students) graduateStudent(ctx context.Context, in *versionedStudent[GraduateRequest]) (*result[StudentSummary], error) {
	if err := h.allow(ctx, "graduate", &in.StudentID, true); err != nil {
		return nil, err
	}
	s, err := h.Use.Graduate(ctx, in.StudentID, in.Body.EffectiveOn, version(in.IfMatch))
	return writeSummary(s, err)
}

func (h *Students) withdrawStudent(ctx context.Context, in *versionedStudent[WithdrawRequest]) (*result[StudentSummary], error) {
	if err := h.allow(ctx, "withdraw", &in.StudentID, true); err != nil {
		return nil, err
	}
	s, err := h.Use.Withdraw(ctx, in.StudentID, in.Body.EffectiveOn, string(in.Body.Reason), version(in.IfMatch), get(in.Body.Note))
	return writeSummary(s, err)
}

func (h *Students) listStudentStatusHistory(ctx context.Context, in *listStatusHistoryInput) (*result[StatusEntryPage], error) {
	if err := h.allow(ctx, "read", &in.StudentID, false); err != nil {
		return nil, err
	}
	rows, err := h.Directory.History(ctx, in.StudentID)
	if err != nil {
		return nil, studentError(err)
	}
	if in.Cursor != "" {
		i := slices.IndexFunc(rows, func(e application.HistoryEntry) bool { return e.ID.String() == in.Cursor })
		if i < 0 {
			return nil, studentError(&domain.FieldError{Location: "query.cursor", Message: "Penanda halaman tidak valid"})
		}
		rows = rows[i+1:]
	}
	var next *string
	if in.Limit > 0 && len(rows) > int(in.Limit) {
		rows = rows[:in.Limit]
		next = new(rows[len(rows)-1].ID.String())
	}
	items := make([]StatusEntry, len(rows))
	for i, e := range rows {
		items[i] = StatusEntry{ID: e.ID, Event: string(e.Event), FromStatus: optional(StudentStatus(e.From)), ToStatus: StudentStatus(e.To), WithdrawalReason: optional(WithdrawalReason(e.WithdrawalReason)), Note: optional(e.Note), DestinationUnitID: e.Destination, DestinationSchoolName: optional(e.School), ReversesEntryID: e.Reverses, EffectiveOn: e.EffectiveOn, CreatedAt: e.CreatedAt}
	}
	return &result[StatusEntryPage]{StatusEntryPage{Items: items, NextCursor: next}}, nil
}

func isRateLimited(err error) bool { return errors.Is(err, application.ErrRateLimited) }
