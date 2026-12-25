package http

import (
	"errors"
	"fmt"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

const problemType = "https://cendekia.app/problems/"

func fault(status int, kind, title string) *app.ProblemDetails {
	return &app.ProblemDetails{Type: problemType + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

// problems maps each domain error to what the person sees.
var problems = []struct {
	err         error
	status      int
	kind, title string
}{
	{domain.ErrOff, 403, "admission-off", "Penerimaan murid belum dibuka untuk sekolah ini"},
	{domain.ErrNoStaff, 409, "admission-no-staff-record", "Akun Anda belum terhubung ke data pegawai"},
	{domain.ErrNotFound, 404, "not-found", "Data tidak ditemukan"},
	{domain.ErrReused, 422, "idempotency-key-reused", "Kunci sudah dipakai untuk data lain"},
	{domain.ErrSamePerson, 422, "same-person-refused", "Harus diputuskan oleh orang lain, bukan yang menyiapkannya"},
	{domain.ErrIntakeState, 409, "intake-state", "Status gelombang sudah berubah"},
	{domain.ErrIntakeDay, 409, "intake-closed-day", "Gelombang ini tidak menerima pendaftar hari ini"},
	{domain.ErrYearEnded, 422, "intake-year-ended", "Tahun ajaran ini sudah berakhir"},
	{domain.ErrScoreForbidden, 422, "intake-score-forbidden", "TK, RA, dan kelas pertama SD atau MI tidak boleh diseleksi dengan nilai"},
	{domain.ErrStepForbidden, 422, "step-forbidden", "TK, RA, dan kelas pertama SD atau MI tidak boleh dites atau dinilai dengan angka"},
	{domain.ErrSessionFull, 409, "session-full", "Jadwal ini sudah penuh"},
	{domain.ErrSessionUsed, 409, "session-used", "Pindahkan dulu semua anak dari jadwal ini"},
	{domain.ErrHasResult, 409, "step-has-result", "Tahap ini sudah ada hasilnya"},
	{domain.ErrDuplicate, 409, "application-duplicate", "Anak ini sudah terdaftar untuk tahun ajaran ini"},
	{domain.ErrState, 409, "application-state", "Status pendaftar sudah berubah"},
	{domain.ErrOfferExpired, 409, "offer-expired", "Batas ambil kursi sudah lewat"},
	{domain.ErrNothingReady, 422, "selection-empty", "Belum ada pendaftar yang siap diputuskan"},
	{domain.ErrTooEarly, 409, "selection-early", "Tunggu sampai pendaftaran ditutup"},
	{domain.ErrWaiting, 409, "selection-waiting", "Masih ada usulan yang menunggu keputusan"},
	{domain.ErrStale, 409, "selection-stale", "Data pendaftar berubah. Susun ulang urutannya."},
	{domain.ErrNoFreeSeat, 409, "no-free-seat", "Belum ada kursi kosong"},
	{domain.ErrNoSeatToMove, 409, "no-seat-to-move", "Tidak ada kursi kosong yang bisa dipindahkan"},
	{domain.ErrNoReserve, 409, "no-reserve", "Tidak ada cadangan yang menunggu"},
	{domain.ErrNoPage, 404, "page-not-found", "Halaman pendaftaran tidak ditemukan"},
	{domain.ErrNoOwn, 404, "own-application-not-found", "Kode pendaftaran tidak cocok"},
	{domain.ErrOnlineClosed, 409, "online-closed", "Gelombang ini tidak menerima pendaftaran online saat ini"},
	{domain.ErrSubmission, 409, "submission-state", "Status pendaftaran sudah berubah"},
	{domain.ErrPhoto, 422, "photo-invalid", "Foto harus JPEG atau PNG, paling besar 2 MB"},
	{domain.ErrAddressTaken, 409, "address-taken", "Alamat ini sudah dipakai"},
	{domain.ErrCentralOff, 409, "central-off", "Pendaftaran satu yayasan belum dinyalakan untuk sekolah ini"},
	{domain.ErrNotOffice, 409, "not-the-office", "Halaman yayasan diatur dari kantor yayasan"},
	{domain.ErrSensitive, 403, "sensitive-answers", "Akun Anda tidak bisa membuka data kesehatan, penghasilan, dan nomor dokumen"},
	{domain.ErrUnavailable, 503, "admission-unavailable", "Data penerimaan belum bisa diperiksa"},
}

// gaps tell a guardian what to do before their child can be sent.
var gaps = map[domain.Gap]string{
	domain.GapInactive: "Murid ini sudah tidak aktif di sekolah.",
	domain.GapGuardian: "Data wali belum tercatat. Hubungi kantor sekolah.",
	domain.GapPhone:    "Nomor HP Anda belum tercatat. Hubungi kantor sekolah.",
	domain.GapDetails:  "Data murid belum lengkap. Hubungi kantor sekolah.",
	domain.GapSent:     "Murid ini sudah didaftarkan ke gelombang itu.",
}

func problem(err error) error {
	var version *domain.VersionError
	var tie *domain.TieError
	var field *domain.FieldError
	var gap *domain.GapError
	var answers *domain.AnswerError
	switch {
	case errors.As(err, &answers):
		return answerProblem(answers)
	case errors.As(err, &gap):
		p := fault(409, "onward-refused", "Murid ini belum bisa didaftarkan")
		p.Detail = gaps[gap.Gap]
		return p
	case errors.As(err, &version):
		return &app.VersionConflict{ProblemDetails: *fault(412, "version-conflict", "Data ini baru saja diubah orang lain"), CurrentVersion: version.Current}
	case errors.As(err, &tie):
		p := fault(409, "selection-tie", "Ada urutan yang sama di batas kursi")
		numbers := make([]string, len(tie.Numbers))
		for i, n := range tie.Numbers {
			numbers[i] = fmt.Sprint(n)
			if i < 100 { // the contract lists at most 100 fields
				p.Errors = append(p.Errors, app.ProblemDetail{Location: "body.tieOrder", Message: numbers[i]})
			}
		}
		p.Detail = "Nomor " + strings.Join(numbers[:min(len(numbers), 100)], ", ")
		return p
	case errors.As(err, &field):
		p := fault(422, "validation-failed", field.Message)
		p.Errors = []app.ProblemDetail{{Location: field.Field, Message: field.Message}}
		return p
	}
	for _, p := range problems {
		if errors.Is(err, p.err) {
			return fault(p.status, p.kind, p.title)
		}
	}
	return app.Failure(503, "Data penerimaan belum bisa diproses", err)
}

// answerProblem names the questions, never the answers.
func answerProblem(e *domain.AnswerError) error {
	title := "Periksa lagi isiannya"
	if len(e.Problems) == 1 { // the form shows the title, so one mistake is named there
		title = e.Problems[0].Message
	}
	p := fault(422, "validation-failed", title)
	if e.Missing {
		p = fault(422, "answers-missing", "Masih ada isian wajib yang kosong")
	}
	for _, x := range e.Problems[:min(len(e.Problems), 100)] { // the contract lists at most 100 fields
		p.Errors = append(p.Errors, app.ProblemDetail{Location: "body.answers." + x.Field, Message: x.Message})
	}
	return p
}

func version(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return 0
	}
	return v
}

func hundredths(score *float64) (*int32, error) {
	if score == nil {
		return nil, nil
	}
	v := int32(*score*100 + 0.5)
	if diff := *score*100 - float64(v); diff > 1e-6 || diff < -1e-6 {
		return nil, fault(422, "validation-failed", "Nilai paling banyak dua angka di belakang koma")
	}
	return &v, nil
}

func (h Handler) today() value.Date { return value.Today(h.service.Clock) }
