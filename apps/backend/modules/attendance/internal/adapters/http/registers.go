package http

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/attendance/internal/domain"
)

func fault(status int, kind, title string) error {
	return &app.ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

// problems maps each domain error to what the person sees.
var problems = []struct {
	err         error
	status      int
	kind, title string
}{
	{domain.ErrGateOff, 403, "gate-off", "Gerbang belum dibuka"},
	{domain.ErrGateMissing, 404, "gate-missing", "Perangkat tidak ditemukan"},
	{domain.ErrGateConflict, 409, "gate-conflict", "Periksa kartu atau pengaturan gerbang"},
	{domain.ErrGateDenied, 401, "gate-denied", "Hubungkan kembali perangkat"},
	{domain.ErrOff, 403, "attendance-off", "Presensi harian belum dibuka untuk sekolah ini"},
	{domain.ErrDenied, 404, "attendance-class-unknown", "Rombel tidak ditemukan"},
	{domain.ErrNoStaff, 409, "attendance-no-staff-record", "Akun Anda belum terhubung ke data guru"},
	{domain.ErrCalendar, 409, "attendance-calendar-unconfirmed", "Kalender sekolah belum dikonfirmasi kepala sekolah"},
	{domain.ErrNoSemester, 422, "attendance-semester-missing", "Semester belum tersedia"},
	{domain.ErrClosed, 422, "attendance-day-closed", "Tanggal ini bukan hari masuk"},
	{domain.ErrInvalid, 422, "attendance-roster-mismatch", "Daftar murid perlu diperiksa"},
	{domain.ErrLimit, 422, "attendance-class-limit", "Jumlah murid melebihi batas"},
	{domain.ErrReused, 422, "idempotency-key-reused", "Kunci sudah dipakai untuk data lain"},
	{domain.ErrChanged, 409, "attendance-basis-conflict", "Data rombel atau kalender berubah"},
	{domain.ErrExists, 409, "attendance-register-exists", "Presensi rombel sudah tercatat"},
	{domain.ErrWindow, 409, "attendance-correction-window", "Masa pengisian atau koreksi sudah lewat"},
	{domain.ErrVersion, 412, "attendance-version-conflict", "Presensi sudah dikoreksi orang lain"},
	{domain.ErrLeaveOff, 403, "leave-notices-off", "Surat izin belum dibuka untuk sekolah ini"},
	{domain.ErrLeaveUnknown, 404, "leave-notice-unknown", "Surat izin ini tidak ditemukan"},
	{domain.ErrLeaveOver, 409, "leave-notice-over", "Hari izin ini sudah lewat, jadi suratnya tidak bisa dibatalkan"},
	{domain.ErrLeaveDays, 422, "leave-days-out-of-range", "Pilih paling lama 31 hari, mulai 14 hari yang lalu sampai 90 hari ke depan"},
	{domain.ErrLeaveKind, 422, "leave-kind-unknown", "Pilih sakit atau izin"},
	{domain.ErrLeaveReason, 422, "leave-reason-invalid", "Tulis alasan, paling banyak 500 karakter"},
	{domain.ErrPending, 409, "attendance-request-pending", "Sudah ada pengajuan yang menunggu keputusan"},
	{domain.ErrNotHeld, 409, "attendance-not-held", "Presensi ini tidak sedang ditahan"},
	{domain.ErrWindowOpen, 409, "attendance-window-open", "Masih bisa dikoreksi langsung"},
	{domain.ErrMakerChecker, 422, "same-person-refused", "Persetujuan harus oleh orang lain"},
	{domain.ErrDecided, 409, "attendance-request-decided", "Pengajuan ini sudah diputuskan"},
	{domain.ErrNoRequest, 404, "attendance-request-unknown", "Pengajuan tidak ditemukan"},
	{domain.ErrUnavailable, 503, "attendance-source-unavailable", "Data presensi belum bisa diperiksa"},
}

func problem(err error) error {
	for _, p := range problems {
		if errors.Is(err, p.err) {
			return fault(p.status, p.kind, p.title)
		}
	}
	return err
}

func (h Handler) day(raw string) (value.Date, error) {
	if raw == "" {
		return h.service.Today(), nil
	}
	day, err := value.ParseDate(raw)
	if err != nil {
		return day, app.Problem(422, "Tanggal tidak valid", nil)
	}
	return day, nil
}

// month reads the first day of a month, and refuses the year 0000 no calendar has.
func month(raw string) (value.Date, error) {
	first, err := value.ParseDate(raw + "-01")
	if err != nil {
		return first, app.Problem(422, "Bulan tidak valid", nil)
	}
	return first, nil
}

const noStore = "private, no-store"

func private[T any](body T) Result[T] { return Result[T]{Cache: noStore, Body: body} }

func (h Handler) classes(ctx context.Context, in *DayQuery) (*Result[Classes], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	on, err := h.day(in.Day)
	if err != nil {
		return nil, err
	}
	seen, err := h.service.Classes(ctx, on)
	if err != nil {
		return nil, problem(err)
	}
	ids := make([]value.ID, len(seen.Classes))
	for i, c := range seen.Classes {
		ids[i] = c.ID
	}
	arrivals, err := h.gate.Arrivals(ctx, on, ids, false)
	if err != nil {
		return nil, problem(err)
	}
	body := Classes{Items: make([]Class, 0, len(seen.Classes)), Today: h.service.Today(), Calendar: string(seen.Day)}
	for _, c := range seen.Classes {
		item := Class{ID: c.ID, Name: c.Name}
		if group, ok := arrivals[c.ID]; ok {
			count := len(group)
			if count > 200 {
				return nil, problem(domain.ErrUnavailable)
			}
			item.Arrived = new(int32(count))
		}
		if r := c.Accepted; r != nil {
			var t domain.Totals
			t.Add(r.Marks)
			item.Register = &ClassTotals{
				Submitted: r.At, Corrected: r.Version > 1,
				Present: t.Present, Sick: t.Sick, Excused: t.Excused, Unexcused: t.Unexcused, Late: t.Late,
			}
		}
		body.Items = append(body.Items, item)
	}
	out := private(body)
	return &out, nil
}

func (h Handler) preview(ctx context.Context, in *previewInput) (*Result[RegisterPreview], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	day, err := h.day(in.Day)
	if err != nil {
		return nil, err
	}
	p, err := h.service.Preview(ctx, in.ID, day)
	if err != nil {
		return nil, problem(err)
	}
	arrivals, err := h.gate.Arrivals(ctx, day, []value.ID{in.ID}, true)
	if err != nil {
		return nil, problem(err)
	}
	body := RegisterPreview{
		Semester: p.Facts.Semester, Basis: p.Facts.Basis(), Eligible: p.Facts.Open,
		Stale: p.Stale, Editable: p.Editable, Through: p.Through, Pupils: make([]Pupil, 0, len(p.Names)),
		Departed: make([]DepartedPupil, len(p.Departed)),
	}
	for i, gone := range p.Departed {
		body.Departed[i] = DepartedPupil{ID: gone.ID, Name: gone.Name}
	}
	for _, n := range p.Names {
		body.Pupils = append(body.Pupils, Pupil{ID: n.ID, Arrival: arrivalView(arrivals[in.ID][n.ID]), Name: n.Name, Leave: pupilLeave(p.Leaves, n.ID)})
	}
	if p.Accepted != nil {
		r := register(*p.Accepted)
		body.Accepted = &r
	}
	if p.SetAside != nil {
		r := register(*p.SetAside)
		body.SetAside, body.Voided = &r, p.SetAside.Voided
	}
	if p.Pending != nil {
		r := correctionRequest(*p.Pending)
		body.Pending = &r
	}
	out := private(body)
	return &out, nil
}

func register(r domain.Revision) Register {
	return Register{ID: r.ID, Version: r.Version, Marks: r.Marks, Submitted: r.At, Deadline: r.Deadline}
}

func (h Handler) submit(ctx context.Context, in *submitInput) (*receipt, error) {
	return h.record(ctx, application.Command{
		Class: in.Body.Class, Day: in.Body.Day, Basis: in.Body.Basis, Key: in.Key.Key, Marks: in.Body.Marks,
	})
}

func (h Handler) correct(ctx context.Context, in *correctInput) (*receipt, error) {
	version, err := strconv.ParseInt(strings.Trim(in.Match, `"`), 10, 32)
	if err != nil {
		return nil, app.Problem(422, "Versi data tidak valid", nil)
	}
	return h.record(ctx, application.Command{
		Class: in.Body.Class, Register: in.ID, Day: in.Body.Day, Previous: int32(version),
		Basis: in.Body.Basis, Key: in.Key.Key, Reason: in.Body.Reason, Marks: in.Body.Marks,
	})
}

func (h Handler) record(ctx context.Context, c application.Command) (*receipt, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	done, err := h.service.Submit(ctx, c)
	if err != nil {
		return nil, problem(err)
	}
	out := &receipt{Cache: noStore, Body: register(done.Revision)}
	if done.Replay {
		out.Replay = "true"
	}
	return out, nil
}

func (h Handler) month(ctx context.Context, in *reportInput) (*Result[MonthlyReport], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	class, err := value.ParseID(in.Class)
	if err != nil {
		return nil, problem(domain.ErrDenied)
	}
	first, err := month(in.Month)
	if err != nil {
		return nil, err
	}
	t, last, err := h.service.Month(ctx, class, first)
	if errors.Is(err, domain.ErrClosed) {
		return nil, fault(422, "attendance-month-closed", "Bulan ini belum dimulai")
	}
	if err != nil {
		return nil, problem(err)
	}
	out := private(MonthlyReport{
		From: first, Through: last, Expected: t.Expected, Recorded: t.Recorded, Present: t.Present, Sick: t.Sick,
		Excused: t.Excused, Unexcused: t.Unexcused, Late: t.Late, Missing: t.Missing, Held: t.Held,
	})
	return &out, nil
}
