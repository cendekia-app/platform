package http

import (
	"context"
	"errors"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

var errNoDatabase = app.Refusal(501, "not-implemented", "Fitur ini belum tersedia")

// known maps what the rules refuse to what a person reads.
var known = map[error]*app.ProblemDetails{
	roster.ErrOff:             app.Refusal(403, "affairs-off", "Kesiswaan belum dibuka untuk sekolah ini"),
	domain.ErrNoStaff:         app.Refusal(409, "affairs-no-staff-record", "Akun Anda belum terhubung ke data pegawai"),
	domain.ErrNotFound:        app.Refusal(404, "not-found", "Data tidak ditemukan"),
	domain.ErrForbidden:       app.Refusal(403, "forbidden", "Anda tidak punya akses untuk ini"),
	domain.ErrCounsellorsOnly: app.Refusal(403, "affairs-counsellors-only", "Hanya guru BK yang bisa membuka catatan konseling"),
	domain.ErrMeetingTaken:    app.Refusal(412, "affairs-meeting-taken", "Pertemuan tanggal ini sudah dicatat. Buka dari daftar pertemuan."),
	domain.ErrRule:            app.Refusal(422, "affairs-rule-invalid", "Pilih aturan dari tata tertib"),
	domain.ErrConcluded:       app.Refusal(409, "affairs-concluded", "Catatan ini sudah ditindaklanjuti"),
	domain.ErrKeyReused:       app.Refusal(422, "idempotency-key-reused", "Permintaan ini sudah dipakai untuk isian lain"),
	domain.ErrAidIdentity:     app.Refusal(409, "aid-identity-changed", "NISN tidak lagi cocok. Muat ulang daftar dan periksa kembali hasil resmi."),
	domain.ErrUnavailable:     app.Refusal(503, "affairs-unavailable", "Data kesiswaan belum bisa diperiksa"),
	roster.ErrUnavailable:     app.Refusal(503, "affairs-unavailable", "Data kesiswaan belum bisa diperiksa"),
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
	return app.Failure(503, "Data kesiswaan belum bisa diproses", err)
}

// body runs a use case and shows what it returns with the names of the staff in it.
func body[D, T any](ctx context.Context, h Handler, run func() (D, error), staff func(D) []value.ID, show func(D, names) T) (T, error) {
	var none T
	if h.service == nil {
		return none, errNoDatabase
	}
	out, err := run()
	if err != nil {
		return none, problem(err)
	}
	by, err := h.service.School.StaffNames(ctx, staff(out))
	if err != nil {
		return none, problem(err)
	}
	return show(out, by), nil
}

func private[D, T any](ctx context.Context, h Handler, run func() (D, error), staff func(D) []value.ID, show func(D, names) T) (*app.PrivateBody[T], error) {
	out, err := body(ctx, h, run, staff, show)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

// created binds the key to the whole request, so a retry with anything changed is refused.
func created[D, T any](ctx context.Context, h Handler, key string, request any, run func(value.Submission) (D, bool, error), staff func(D) []value.ID, show func(D, names) T) (*app.CreatedBody[T], error) {
	replay := false
	out, err := body(ctx, h, func() (d D, err error) {
		once, err := value.NewSubmission(key, request)
		if err != nil {
			return d, err
		}
		d, replay, err = run(once)
		return d, err
	}, staff, show)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

func nobody[D any](D) []value.ID { return nil }

// unnamed shows what mentions no staff.
func unnamed[D, T any](show func(D) T) func(D, names) T {
	return func(d D, _ names) T { return show(d) }
}

func (h Handler) pupils(ctx context.Context, in *pupilsInput) (*app.PrivateBody[AffairsPupils], error) {
	return private(ctx, h, func() (application.Directory, error) { return h.service.Pupils(ctx, in.Class) }, nobody, unnamed(directoryBody))
}

func (h Handler) getPolicy(ctx context.Context, _ *struct{}) (*app.PrivateBody[ConductPolicy], error) {
	return private(ctx, h, func() (domain.Policy, error) { return h.service.Policy(ctx) }, nobody, unnamed(policyBody))
}

func (h Handler) savePolicy(ctx context.Context, in *savePolicyInput) (*app.PrivateBody[ConductPolicy], error) {
	return private(ctx, h, func() (domain.Policy, error) { return h.service.SavePolicy(ctx, in.Version(), policy(in.Body)) }, nobody, unnamed(policyBody))
}

func oneReport(r application.Report) []value.ID { return reportStaff([]application.Report{r}) }

func (h Handler) listIncidents(ctx context.Context, in *listIncidentsInput) (*app.PrivateBody[ConductReportPage], error) {
	return private(ctx, h, func() (application.ReportPage, error) {
		return h.service.Incidents(ctx, application.IncidentFilter{State: in.State, Before: in.Cursor, Limit: in.Limit})
	}, func(p application.ReportPage) []value.ID { return reportStaff(p.Items) }, func(p application.ReportPage, by names) ConductReportPage {
		out := ConductReportPage{Items: each(p.Items, func(r application.Report) ConductReport { return incidentBody(r, by) })}
		if p.More {
			out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
		}
		return out
	})
}

func (h Handler) addIncident(ctx context.Context, in *addIncidentInput) (*app.CreatedBody[ConductReport], error) {
	return created(ctx, h, in.Key, in.Body, func(once value.Submission) (application.Report, bool, error) {
		return h.service.AddIncident(ctx, once, incident(in.Body))
	}, oneReport, incidentBody)
}

func (h Handler) saveIncident(ctx context.Context, in *saveIncidentInput) (*app.PrivateBody[ConductReport], error) {
	return private(ctx, h, func() (application.Report, error) {
		return h.service.SaveIncident(ctx, in.ID, in.Version(), incident(in.Body))
	}, oneReport, incidentBody)
}

func (h Handler) conclude(ctx context.Context, in *concludeInput) (*app.PrivateBody[ConductReport], error) {
	return private(ctx, h, func() (application.Report, error) {
		return h.service.Conclude(ctx, in.ID, in.Version(), in.Body.Outcome, in.Body.Guidance)
	}, oneReport, incidentBody)
}

func (h Handler) record(ctx context.Context, in *recordInput) (*app.PrivateBody[PupilRecord], error) {
	return private(ctx, h, func() (application.Record, error) { return h.service.PupilRecord(ctx, in.ID) },
		func(r application.Record) []value.ID { return reportStaff(r.Reports) }, recordBody)
}

func (h Handler) listAchievements(ctx context.Context, in *listAchievementsInput) (*app.PrivateBody[AchievementPage], error) {
	return private(ctx, h, func() (application.WonPage, error) { return h.service.Achievements(ctx, in.Cursor, in.Limit) }, nobody, unnamed(func(p application.WonPage) AchievementPage {
		out := AchievementPage{Items: each(p.Items, wonBody)}
		if p.More {
			out.NextCursor = new(p.Items[len(p.Items)-1].ID.String())
		}
		return out
	}))
}

func (h Handler) addAchievement(ctx context.Context, in *addAchievementInput) (*app.CreatedBody[Achievement], error) {
	return created(ctx, h, in.Key, in.Body, func(once value.Submission) (application.Won, bool, error) {
		return h.service.AddAchievement(ctx, once, achievement(in.Body), in.Body.StudentIDs)
	}, nobody, unnamed(wonBody))
}

func (h Handler) saveAchievement(ctx context.Context, in *saveAchievementInput) (*app.PrivateBody[Achievement], error) {
	next := achievement(in.Body)
	next.ID = in.ID
	return private(ctx, h, func() (application.Won, error) {
		return h.service.SaveAchievement(ctx, in.Version(), next, in.Body.StudentIDs)
	}, nobody, unnamed(wonBody))
}

func (h Handler) discardAchievement(ctx context.Context, in *discardAchievementInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if err := h.service.DiscardAchievement(ctx, in.ID, in.Version()); err != nil {
		return nil, problem(err)
	}
	return &noContent{}, nil
}

func (h Handler) listClubs(ctx context.Context, _ *struct{}) (*app.PrivateBody[ClubList], error) {
	return private(ctx, h, func() (application.ClubList, error) { return h.service.Clubs(ctx) }, func(l application.ClubList) []value.ID {
		return each(l.Items, func(c application.ClubSize) value.ID { return c.Coach })
	}, func(l application.ClubList, by names) ClubList {
		return ClubList{CanManage: l.CanManage, Items: each(l.Items, func(c application.ClubSize) ClubLine {
			return ClubLine{ID: c.ID, ClubUpdate: clubFields(c.Club), CoachName: by.of(c.Coach), Members: c.Members}
		})}
	})
}

func coach(c application.ClubDetail) []value.ID { return []value.ID{c.Coach} }

func (h Handler) addClub(ctx context.Context, in *addClubInput) (*app.CreatedBody[Club], error) {
	return created(ctx, h, in.Key, in.Body, func(once value.Submission) (application.ClubDetail, bool, error) {
		return h.service.AddClub(ctx, once, club(in.Body))
	}, coach, clubBody)
}

func (h Handler) getClub(ctx context.Context, in *ClubPath) (*app.PrivateBody[Club], error) {
	return private(ctx, h, func() (application.ClubDetail, error) { return h.service.Club(ctx, in.ID) }, coach, clubBody)
}

func (h Handler) saveClub(ctx context.Context, in *saveClubInput) (*app.PrivateBody[Club], error) {
	next := club(in.Body.ClubForm)
	next.ID, next.Archived = in.ID, in.Body.Archived
	return private(ctx, h, func() (application.ClubDetail, error) { return h.service.SaveClub(ctx, in.Version(), next) }, coach, clubBody)
}

func (h Handler) saveMembers(ctx context.Context, in *saveMembersInput) (*app.PrivateBody[Club], error) {
	return private(ctx, h, func() (application.ClubDetail, error) {
		return h.service.SetMembers(ctx, in.ID, in.Version(), in.Body.StudentIDs)
	}, coach, clubBody)
}

func (h Handler) getMeeting(ctx context.Context, in *MeetingPath) (*app.PrivateBody[ClubMeeting], error) {
	return private(ctx, h, func() (application.MeetingDetail, error) { return h.service.Meeting(ctx, in.ID, in.Day) }, nobody, unnamed(meetingBody))
}

func (h Handler) saveMeeting(ctx context.Context, in *saveMeetingInput) (*app.PrivateBody[ClubMeeting], error) {
	next := domain.Meeting{HeldOn: in.Day, Activity: in.Body.Activity, Marks: make(map[value.ID]string, len(in.Body.Marks))}
	for _, m := range in.Body.Marks {
		next.Marks[m.StudentID] = m.State
	}
	return private(ctx, h, func() (application.MeetingDetail, error) {
		return h.service.SaveMeeting(ctx, in.ID, next, in.New != "")
	}, nobody, unnamed(meetingBody))
}

func counsellors(f application.File) []value.ID {
	return each(f.Notes, func(n domain.Note) value.ID { return n.Counsellor })
}

func (h Handler) listCounselled(ctx context.Context, _ *struct{}) (*app.PrivateBody[CounselledPupils], error) {
	return private(ctx, h, func() ([]application.Talk, error) { return h.service.Counselled(ctx) }, nobody, unnamed(counselledBody))
}

func (h Handler) addNote(ctx context.Context, in *addNoteInput) (*app.CreatedBody[CounsellingFile], error) {
	next := note(in.Body.CounsellingText)
	next.Student = in.Body.StudentID
	return created(ctx, h, in.Key, in.Body, func(once value.Submission) (application.File, bool, error) { return h.service.AddNote(ctx, once, next) }, counsellors, fileBody)
}

func (h Handler) getCounselling(ctx context.Context, in *NotePath) (*app.PrivateBody[CounsellingFile], error) {
	return private(ctx, h, func() (application.File, error) { return h.service.Counselling(ctx, in.ID) }, counsellors, fileBody)
}

func (h Handler) saveNote(ctx context.Context, in *saveNoteInput) (*app.PrivateBody[CounsellingFile], error) {
	next := note(in.Body)
	next.ID = in.ID
	return private(ctx, h, func() (application.File, error) { return h.service.SaveNote(ctx, in.Version(), next) }, counsellors, fileBody)
}
