package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:         app.Refusal(403, "preschool-off", "Layanan PAUD belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:     app.Refusal(409, "preschool-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNotAllowed:  app.Refusal(409, "collector-not-allowed", "Orang ini tidak boleh menjemput"),
	domain.ErrUnchecked:   app.Refusal(422, "identity-not-checked", "Cocokkan dulu dengan kartu identitas"),
	domain.ErrRecorded:    app.Refusal(409, "gate-already-recorded", "Sudah dicatat hari ini"),
	domain.ErrRecordDone:  app.Refusal(409, "gate-record-closed", "Catatan ini tidak bisa dibatalkan lagi"),
	domain.ErrPermitLimit: app.Refusal(409, "collector-limit", "Sudah ada 10 penjemput. Hapus yang tidak dipakai"),
	domain.ErrDayClosed:   app.Refusal(409, "preschool-day-closed", "Catatan hanya bisa diisi sampai 7 hari ke belakang"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrUnavailable: app.Refusal(503, "preschool-unavailable", "Data PAUD belum bisa diperiksa"),
}

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case err == nil:
		return nil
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
	return app.Failure(503, "Data PAUD belum bisa diproses", err)
}

// answer wraps a body, or explains why there is none.
func answer[T any](out T, err error) (*app.PrivateBody[T], error) {
	if err != nil {
		return nil, problem(err)
	}
	return app.Private(out), nil
}

func done(err error) (*noContent, error) {
	if err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) classes(ctx context.Context, _ *struct{}) (*app.PrivateBody[PreschoolClasses], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	me, rows, err := h.service.Classes(ctx)
	out := PreschoolClasses{Items: make([]PreschoolClass, len(rows)), Today: me.Today}
	for i, c := range rows {
		out.Items[i] = PreschoolClass(c)
	}
	return answer(out, err)
}

func (h Handler) gate(ctx context.Context, in *gateInput) (*app.PrivateBody[ClassGate], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	g, err := h.service.Gate(ctx, in.ID, in.Day)
	return answer(gateBody(g), err)
}

func gateBody(g application.GateDay) ClassGate {
	out := ClassGate{ClassID: g.Class.ID, ClassName: g.Class.Name, Day: g.Day, Today: g.Today, Pupils: make([]GatePupil, len(g.Pupils))}
	for i, p := range g.Pupils {
		out.Pupils[i] = GatePupil{StudentID: p.ID, StudentName: p.Name, Voided: make([]GateRecord, len(p.Voided))}
		if p.Arrival != nil {
			out.Pupils[i].Arrival = new(recordBody(*p.Arrival, g.Staff))
		}
		if p.Pickup != nil {
			out.Pupils[i].Pickup = new(recordBody(*p.Pickup, g.Staff))
		}
		for j, r := range p.Voided {
			out.Pupils[i].Voided[j] = recordBody(r, g.Staff)
		}
	}
	return out
}

func recordBody(r domain.GateRecord, staff map[value.ID]string) GateRecord {
	out := GateRecord{ID: r.ID, Kind: r.Kind, RecordedAt: r.At, CollectorName: r.Collector.Name, Relationship: r.Collector.Relationship}
	if r.Staff != nil {
		if name, ok := staff[*r.Staff]; ok {
			out.StaffName = &name
		}
	}
	if r.Voided {
		out.VoidReason = &r.VoidReason
	}
	return out
}

func (h Handler) arrive(ctx context.Context, in *arrivalInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Arrive(ctx, in.Body.ClassID, in.Body.StudentIDs))
}

func (h Handler) pickup(ctx context.Context, in *pickupInput) (*app.CreatedBody[GateRecord], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	r, replay, err := h.service.HandOver(ctx, application.Handover{Student: b.StudentID, Guardian: b.GuardianID, Permit: b.PermitID, IdentityChecked: b.IdentityChecked}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(recordBody(r, nil), replay), nil
}

func (h Handler) void(ctx context.Context, in *voidInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.VoidRecord(ctx, in.ID, in.Body.Reason))
}

func (h Handler) collectors(ctx context.Context, in *StudentPath) (*app.PrivateBody[StudentCollectors], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.Collectors(ctx, in.ID)
	out := StudentCollectors{Today: c.Today, Allowed: make([]Collector, len(c.Allowed)), Guardians: make([]LinkedGuardian, len(c.Guardians)), Permits: make([]CollectorPermit, len(c.Permits))}
	for i, x := range c.Allowed {
		out.Allowed[i] = Collector{GuardianID: x.Guardian, PermitID: x.Permit, Name: x.Name, Relationship: x.Relationship}
	}
	for i, g := range c.Guardians {
		out.Guardians[i] = LinkedGuardian(g)
	}
	for i, p := range c.Permits {
		out.Permits[i] = permitBody(p)
	}
	return answer(out, err)
}

func permitDays(p domain.Permit) PermitDays {
	return PermitDays{Name: p.Name, Relationship: p.Relationship, First: p.First, Last: p.Last}
}

func permitBody(p domain.Permit) CollectorPermit {
	return CollectorPermit{ID: p.ID, PermitDays: permitDays(p), GuardianID: p.Guardian, Via: p.Via, CreatedAt: p.CreatedAt}
}

func permitOf(in PermitDays) domain.Permit {
	return domain.Permit{Name: in.Name, Relationship: in.Relationship, First: in.First, Last: in.Last}
}

func (h Handler) givePermit(ctx context.Context, in *permitInput) (*app.CreatedBody[CollectorPermit], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p := permitOf(in.Body.PermitDays)
	p.Student, p.Guardian, p.Via = in.ID, in.Body.GuardianID, in.Body.Via
	p, replay, err := h.service.GivePermit(ctx, p, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(permitBody(p), replay), nil
}

func (h Handler) withdrawPermit(ctx context.Context, in *PermitPath) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.WithdrawPermit(ctx, in.ID))
}

func (h Handler) diary(ctx context.Context, in *gateInput) (*app.PrivateBody[ClassDiary], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	d, err := h.service.Diary(ctx, in.ID, in.Day)
	return answer(diaryBody(d), err)
}

func (h Handler) saveDiary(ctx context.Context, in *diaryInput) (*app.PrivateBody[ClassDiary], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	text := application.DiaryText{Activity: in.Body.Activity, Send: in.Body.Send, Notes: make([]domain.ChildNote, len(in.Body.Notes))}
	for i, n := range in.Body.Notes {
		text.Notes[i] = domain.ChildNote{Student: n.StudentID, Note: n.Note, Meal: n.Meal, Mood: n.Mood}
	}
	d, err := h.service.SaveDiary(ctx, in.ID, in.Day, in.Version(), text)
	return answer(diaryBody(d), err)
}

func diaryBody(d application.Diary) ClassDiary {
	out := ClassDiary{ClassID: d.Class, ClassName: d.ClassName, Day: d.Day, Today: d.Today, Activity: d.Activity, SentAt: d.Sent, CanWrite: d.Mine, Version: d.Version,
		Pupils: make([]DiaryPupil, len(d.Pupils)), Notes: make([]DiaryNote, len(d.Notes))}
	if d.Version > 0 {
		out.UpdatedAt = &d.UpdatedAt
	}
	for i, p := range d.Pupils {
		out.Pupils[i] = DiaryPupil(p)
	}
	for i, n := range d.Notes {
		out.Notes[i] = DiaryNote{StudentID: n.Student, Note: n.Note, Meal: n.Meal, Mood: n.Mood}
	}
	return out
}
