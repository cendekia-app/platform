package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/boarding/internal/domain"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	domain.ErrOff:         app.Refusal(403, "boarding-off", "Layanan asrama belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:     app.Refusal(409, "boarding-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:    app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrNameTaken:   app.Refusal(409, "dormitory-name-taken", "Nama asrama ini sudah dipakai"),
	domain.ErrFull:        app.Refusal(409, "room-full", "Kamar ini sudah penuh"),
	domain.ErrOtherGender: app.Refusal(409, "room-other-gender", "Asrama ini bukan untuk murid ini"),
	domain.ErrOccupied:    app.Refusal(409, "room-occupied", "Masih ada penghuni di kamar ini"),
	domain.ErrNotResident: app.Refusal(409, "not-resident", "Murid ini belum punya kamar"),
	domain.ErrLeaveOpen:   app.Refusal(409, "leave-open", "Murid ini masih punya izin yang berjalan"),
	domain.ErrMayNotGo:    app.Refusal(409, "leave-not-allowed", "Murid belum boleh pergi dengan izin ini"),
	domain.ErrMovedOn:     app.Refusal(409, "leave-moved-on", "Izin ini sudah berubah. Muat ulang"),
	domain.ErrUnverified:  app.Refusal(409, "guardian-not-verified", "Wali ini belum diverifikasi sekolah"),
	domain.ErrUnchecked:   app.Refusal(422, "identity-not-checked", "Cocokkan dulu dengan kartu identitas"),
	domain.ErrKeepersOnly: app.Refusal(403, "health-keepers-only", "Hanya petugas pos kesehatan yang bisa membuka data ini"),
	domain.ErrVoided:      app.Refusal(409, "health-voided", "Catatan ini sudah dibatalkan"),
	domain.ErrKeyReused:   app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrSameHoliday: app.Refusal(409, "holiday-exists", "Libur ini sudah ada"),
	domain.ErrHolidayUsed: app.Refusal(409, "holiday-in-use", "Masih ada murid yang pulang dengan libur ini"),
	domain.ErrUnavailable: app.Refusal(503, "boarding-unavailable", "Data asrama belum bisa diperiksa"),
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
	return app.Failure(503, "Data asrama belum bisa diproses", err)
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

func (h Handler) dormitories(ctx context.Context, _ *struct{}) (*app.PrivateBody[Dormitories], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	found, err := h.service.Houses(ctx)
	out := Dormitories{Items: make([]Dormitory, len(found.Items)), Today: found.Today}
	for i, x := range found.Items {
		out.Items[i] = dormitoryBody(x)
	}
	return answer(out, err)
}

func dormitoryBody(x application.House) Dormitory {
	out := Dormitory{ID: x.ID, Name: x.Name, Gender: x.Gender, StaffID: x.Staff, StaffName: x.Caretaker, Rooms: make([]Room, len(x.Rooms)), Version: x.Version}
	for i, r := range x.Rooms {
		out.Rooms[i] = Room{ID: r.ID, Name: r.Name, Beds: r.Beds, Residents: []Resident{}}
		for _, p := range x.Residents {
			if p.Room == r.ID {
				out.Rooms[i].Residents = append(out.Rooms[i].Residents, residentBody(p))
			}
		}
	}
	return out
}

func residentBody(p application.Resident) Resident {
	out := Resident{StudentID: p.ID, StudentName: p.Name, LeftSchool: p.Left}
	if p.Leave != nil {
		out.Away = &ResidentAway{LeaveID: p.Leave.ID, DueAt: p.Leave.Due, Late: p.Late}
	}
	if p.Condition != nil {
		out.Condition = &ResidentCondition{Outcome: p.Condition.Outcome, Until: p.Condition.Until}
	}
	return out
}

func (f DormitoryForm) dormitory() domain.Dormitory {
	out := domain.Dormitory{Name: f.Name, Gender: f.Gender, Staff: f.StaffID, Rooms: make([]domain.Room, len(f.Rooms))}
	for i, r := range f.Rooms {
		out.Rooms[i] = domain.Room{Name: r.Name, Beds: r.Beds}
		if r.ID != nil {
			out.Rooms[i].ID = *r.ID
		}
	}
	return out
}

func (h Handler) createDormitory(ctx context.Context, in *createDormitoryInput) (*app.PrivateBody[DormitorySaved], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	id, err := h.service.SaveHouse(ctx, in.Body.dormitory())
	return answer(DormitorySaved{ID: id}, err)
}

func (h Handler) updateDormitory(ctx context.Context, in *updateDormitoryInput) (*app.PrivateBody[DormitorySaved], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	x := in.Body.dormitory()
	x.ID, x.Version, x.Archived = in.ID, in.Version(), in.Body.Archived
	id, err := h.service.SaveHouse(ctx, x)
	return answer(DormitorySaved{ID: id}, err)
}

func (h Handler) setRoom(ctx context.Context, in *roomInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetRoom(ctx, in.ID, in.Body.RoomID))
}

func (h Handler) keepers(ctx context.Context, _ *struct{}) (*app.PrivateBody[HealthKeepers], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Keepers(ctx)
	return answer(HealthKeepers{Items: named(rows)}, err)
}

func named(rows []application.Named) []BoardingNamed {
	out := make([]BoardingNamed, len(rows))
	for i, r := range rows {
		out[i] = BoardingNamed{ID: r.ID, Name: r.Name}
	}
	return out
}

func (h Handler) setKeepers(ctx context.Context, in *keepersInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetKeepers(ctx, in.Body.StaffIDs))
}

func (h Handler) visits(ctx context.Context, _ *struct{}) (*app.PrivateBody[HealthVisits], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Post(ctx)
	out := HealthVisits{Items: make([]ResidentVisit, len(p.Visits)), Residents: named(p.Residents), Today: p.Today}
	for i, v := range p.Visits {
		out.Items[i] = ResidentVisit{HealthVisit: visitBody(v.Visit), StudentID: v.Student, StudentName: v.Pupil.Name}
	}
	return answer(out, err)
}

func visitBody(v domain.Visit) HealthVisit {
	out := HealthVisit{ID: v.ID, HealthVisitText: HealthVisitText{VisitedAt: v.At, Complaint: v.Complaint, Care: v.Care, Medicine: v.Medicine, Outcome: v.Outcome, RestUntil: v.RestUntil, Facility: v.Facility}}
	if v.Voided {
		out.VoidReason = &v.VoidReason
	}
	return out
}

func (h Handler) studentHealth(ctx context.Context, in *StudentPath) (*app.PrivateBody[StudentHealth], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	p, err := h.service.Health(ctx, in.ID)
	out := StudentHealth{StudentID: p.Pupil.ID, StudentName: p.Pupil.Name, Note: p.Note.Text, NoteVersion: p.Note.Version, Visits: make([]KeptVisit, len(p.Visits)), Today: p.Today}
	for i, v := range p.Visits {
		out.Visits[i] = KeptVisit{HealthVisit: visitBody(v)}
		if v.Staff != nil {
			out.Visits[i].StaffName, out.Visits[i].Mine = p.Staff[*v.Staff], *v.Staff == p.Me
		}
	}
	return answer(out, err)
}

func (h Handler) setNote(ctx context.Context, in *noteInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.SetNote(ctx, in.ID, domain.HealthNote{Text: in.Body.Note, Version: in.Version()}))
}

func (h Handler) recordVisit(ctx context.Context, in *visitInput) (*app.CreatedBody[HealthVisit], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	b := in.Body
	v, replay, err := h.service.RecordVisit(ctx, domain.Visit{Student: b.StudentID, At: b.VisitedAt, Complaint: b.Complaint, Care: b.Care, Medicine: b.Medicine, Outcome: b.Outcome, RestUntil: b.RestUntil, Facility: b.Facility}, in.Key)
	if err != nil {
		return nil, problem(err)
	}
	return app.Created(visitBody(v), replay), nil
}

func (h Handler) voidVisit(ctx context.Context, in *voidInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.VoidVisit(ctx, in.ID, in.Body.Reason))
}

func (h Handler) childBed(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildBoarding], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	stay, err := h.family.Stay(ctx)
	out := ChildBoarding{Holidays: make([]ChildHoliday, len(stay.Holidays))}
	if stay.Bed != nil {
		out.Bed = &ChildBed{Dormitory: stay.Bed.Dormitory, Room: stay.Bed.Room}
	}
	for i, f := range stay.Holidays {
		out.Holidays[i] = ChildHoliday{ID: f.ID, Name: f.Name, Message: f.Message, From: f.From, DueAt: f.Due}
	}
	return answer(out, err)
}

func (h Handler) childVisits(ctx context.Context, _ *struct{}) (*app.PrivateBody[ChildHealthVisits], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	rows, err := h.family.Visits(ctx)
	out := ChildHealthVisits{Items: make([]HealthVisit, len(rows))}
	for i, v := range rows {
		out.Items[i] = visitBody(v)
	}
	return answer(out, err)
}
