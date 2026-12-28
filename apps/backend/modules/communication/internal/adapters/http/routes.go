// Package http binds announcements to unit-scoped requests.
package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/communication/internal/domain"
)

// Handler serves announcements and messages. It has no services until the module has a database.
type Handler struct {
	service  *application.Service
	family   *application.Family
	teacher  *application.TeacherMessages
	guardian *application.GuardianMessages
	sites    *application.Sites
	visits   *server.RollingLimit
}

// NewHandler returns the module's handler.
func NewHandler(s *application.Service, f *application.Family, t *application.TeacherMessages, g *application.GuardianMessages, w *application.Sites) Handler {
	return Handler{service: s, family: f, teacher: t, guardian: g, sites: w, visits: newVisits()}
}

// AnnouncementKey makes a retry return what the first attempt wrote.
type AnnouncementKey struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per submission, reused for retries."`
}

// AnnouncementMatch carries the version the caller read.
type AnnouncementMatch struct {
	Match string `header:"If-Match" pattern:"^\"[1-9][0-9]{0,9}\"$" minLength:"3" maxLength:"12" doc:"Quoted record version. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *AnnouncementMatch) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type AnnouncementForm struct {
	Title        string    `json:"title" minLength:"3" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Body         string    `json:"body" minLength:"1" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text with line breaks."`
	Audience     string    `json:"audience" enum:"staff,school,class" maxLength:"6" doc:"The staff, the staff and every family, or the families of one class."`
	ClassGroupID *value.ID `json:"classGroupId,omitempty" format:"uuid" maxLength:"36" doc:"Required for the audience class, and only then."`
}

type Announcement struct {
	ID value.ID `json:"id" format:"uuid" maxLength:"36"`
	AnnouncementForm
	ClassGroupName *string    `json:"classGroupName,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"The class's name when the announcement was written."`
	Status         string     `json:"status" enum:"draft,published,withdrawn" maxLength:"9"`
	AuthorName     *string    `json:"authorName,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	PublishedAt    *time.Time `json:"publishedAt,omitempty" maxLength:"40"`
	WithdrawnAt    *time.Time `json:"withdrawnAt,omitempty" maxLength:"40"`
	Reason         *string    `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Why it was withdrawn."`
	Editable       bool       `json:"editable" doc:"The caller may write to this audience."`
	OpenedBy       *int32     `json:"openedBy,omitempty" minimum:"0" maximum:"2147483647" doc:"How many guardians opened it. Present in getAnnouncement, for whoever may change an announcement that families read."`
	CreatedAt      time.Time  `json:"createdAt" maxLength:"40"`
	Version        int32      `json:"version" minimum:"1" maximum:"2147483647"`
}

type AnnouncementPage struct {
	Items      []Announcement `json:"items" maxItems:"50"`
	NextCursor *string        `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" nullable:"false"`
}

type AnnouncementWithdrawal struct {
	Reason *string `json:"reason,omitempty" minLength:"5" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Required for a published announcement."`
}

type (
	listInput struct {
		Status string `query:"status" enum:"draft,published,withdrawn" maxLength:"9" doc:"Only this state."`
		Limit  int    `query:"limit" minimum:"1" maximum:"50" default:"20" doc:"Maximum records per page."`
		Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" doc:"Opaque token from the previous page."`
	}
	AnnouncementPath struct {
		ID value.ID `path:"announcementId" format:"uuid" maxLength:"36" doc:"Announcement ID."`
	}
	createInput struct {
		AnnouncementKey
		Body AnnouncementForm
	}
	updateInput struct {
		AnnouncementPath
		AnnouncementMatch
		Body AnnouncementForm
	}
	publishInput struct {
		AnnouncementPath
		AnnouncementMatch
	}
	withdrawInput struct {
		AnnouncementPath
		AnnouncementMatch
		Body AnnouncementWithdrawal
	}
)

type result[T any] struct {
	Cache string `header:"Cache-Control" enum:"private, no-store" doc:"Staff names cannot be cached."`
	Body  T
}

type created struct {
	Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
	Cache  string `header:"Cache-Control" enum:"private, no-store" doc:"Staff names cannot be cached."`
	Body   Announcement
}

func private[T any](body T) *result[T] { return &result[T]{Cache: "private, no-store", Body: body} }

// Routes describes the module's operations.
func (h Handler) Routes() app.Routes {
	return app.Routes{Module: "communication", Title: "Cendekia Communication API", Description: "What the school tells its staff and families.", WriteConventions: true,
		Tags: []*huma.Tag{{Name: "communication", Description: "Announcements and messages."}}, Contracts: h.contracts}
}

const always = " Problems: announcements-off, communication-unavailable"

func body(what string) *huma.RequestBody { return &huma.RequestBody{Description: what} }

func (h Handler) contracts(c app.Contracts) {
	h.familyContracts(c)
	h.messageContracts(c)
	h.siteContracts(c)
	const one = "/announcements/{announcementId}"
	app.Handle[listInput, result[AnnouncementPage]](c, "unit", "communication.announcement.read", huma.Operation{
		OperationID: "listAnnouncements", Method: "GET", Path: "/announcements", Summary: "List the announcements the caller reads",
		Description: "Newest first. Everybody on the staff reads what is published for the staff or the school; whoever may write to an audience also reads its drafts and withdrawn ones." + always + ".",
	}, h.list)
	app.Handle[createInput, created](c, "unit", "communication.announcement.create", huma.Operation{
		OperationID: "createAnnouncement", Method: "POST", Path: "/announcements", Summary: "Write a draft", DefaultStatus: 201, RequestBody: body("The text and who it is for."),
		Description: "A homeroom teacher writes to their own class only." + always + ", audience-forbidden, idempotency-key-reused.",
	}, h.create)
	app.Handle[AnnouncementPath, result[Announcement]](c, "unit", "communication.announcement.read", huma.Operation{
		OperationID: "getAnnouncement", Method: "GET", Path: one, Summary: "Read one announcement", Description: always[1:] + ".", Errors: []int{404},
	}, h.get)
	app.Handle[updateInput, result[Announcement]](c, "unit", "communication.announcement.update", huma.Operation{
		OperationID: "updateAnnouncement", Method: "PATCH", Path: one, Summary: "Change a draft", RequestBody: body("The whole draft."),
		Description: "A published announcement keeps its text." + always + ", audience-forbidden, announcement-state, version-conflict.", Errors: []int{404, 409, 412, 428},
	}, h.update)
	app.Handle[publishInput, result[Announcement]](c, "unit", "communication.announcement.publish", huma.Operation{
		OperationID: "publishAnnouncement", Method: "POST", Path: one + "/publish", Summary: "Publish a draft", DefaultStatus: 200,
		Description: "Its readers see it at once." + always + ", audience-forbidden, announcement-state, version-conflict.", Errors: []int{404, 409, 412, 428},
	}, h.publish)
	app.Handle[withdrawInput, result[Announcement]](c, "unit", "communication.announcement.withdraw", huma.Operation{
		OperationID: "withdrawAnnouncement", Method: "POST", Path: one + "/withdraw", Summary: "Withdraw an announcement or throw a draft out", DefaultStatus: 200, RequestBody: body("Why."),
		Description: "Its readers no longer see it; whoever may write to the audience still does." + always + ", audience-forbidden, announcement-state, version-conflict.", Errors: []int{404, 409, 412, 428},
	}, h.withdraw)
}

const problemType = "https://cendekia.app/problems/"

func fault(status int, kind, title string) *app.ProblemDetails {
	return &app.ProblemDetails{Type: problemType + kind, Status: status, Title: title}
}

var errNoDatabase = fault(501, "not-implemented", "Fitur ini belum tersedia")

func problem(err error) error {
	var version *domain.VersionError
	var field *domain.FieldError
	switch {
	case errors.As(err, &version):
		return &app.VersionConflict{ProblemDetails: *fault(412, "version-conflict", "Pengumuman ini baru saja diubah orang lain"), CurrentVersion: version.Current}
	case errors.As(err, &field):
		p := fault(422, "validation-failed", field.Message)
		p.Errors = []app.ProblemDetail{{Location: field.Field, Message: field.Message}}
		return p
	case errors.Is(err, domain.ErrOff):
		return fault(403, "announcements-off", "Pengumuman belum dibuka untuk sekolah ini")
	case errors.Is(err, domain.ErrForbidden):
		return fault(403, "audience-forbidden", "Anda hanya bisa menulis untuk kelas Anda sendiri")
	case errors.Is(err, domain.ErrNoStaff):
		return fault(403, "staff-required", "Akun ini belum terhubung dengan data guru atau staf")
	case errors.Is(err, domain.ErrNotFound):
		return fault(404, "not-found", "Pengumuman tidak ditemukan")
	case errors.Is(err, domain.ErrState):
		return fault(409, "announcement-state", "Pengumuman ini sudah terbit atau ditarik")
	case errors.Is(err, domain.ErrKeyReused):
		return fault(422, "idempotency-key-reused", "Kunci ini sudah dipakai untuk pengumuman lain")
	case errors.Is(err, domain.ErrUnavailable):
		return fault(503, "communication-unavailable", "Pengumuman belum bisa dibuka")
	}
	return app.Failure(503, "Pengumuman belum bisa diproses", err)
}

func version(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return -1
	}
	return v
}

func writeCursor(p application.Position) string {
	raw, _ := json.Marshal(p) //nolint:errchkjson // a time and a UUID always encode
	return base64.RawURLEncoding.EncodeToString(raw)
}

func readCursor(s string) (*application.Position, error) {
	if s == "" {
		return nil, nil //nolint:nilnil // no cursor is the first page
	}
	raw, err := base64.RawURLEncoding.DecodeString(s)
	var p application.Position
	if err != nil || json.Unmarshal(raw, &p) != nil || p.ID == (value.ID{}) {
		return nil, fault(422, "invalid-cursor", "Muat ulang daftar pengumuman")
	}
	return &p, nil
}

func (h Handler) bodies(ctx context.Context, rows ...application.Sheet) ([]Announcement, error) {
	authors := make([]value.ID, len(rows))
	for i, a := range rows {
		authors[i] = a.Author
	}
	names, err := h.service.Desk.StaffNames(ctx, authors)
	if err != nil {
		return nil, problem(err)
	}
	out := make([]Announcement, len(rows))
	for i, a := range rows {
		out[i] = Announcement{ID: a.ID, AnnouncementForm: AnnouncementForm{Title: a.Title, Body: a.Body, Audience: a.Audience, ClassGroupID: a.Class},
			ClassGroupName: a.ClassName, Status: a.Status, PublishedAt: a.PublishedAt, WithdrawnAt: a.WithdrawnAt, Reason: a.Note, Editable: a.Editable, OpenedBy: a.OpenedBy, CreatedAt: a.CreatedAt, Version: a.Version}
		if name, ok := names[a.Author]; ok {
			out[i].AuthorName = &name
		}
	}
	return out, nil
}

func (h Handler) answer(ctx context.Context, a application.Sheet, err error) (*result[Announcement], error) {
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.bodies(ctx, a)
	if err != nil {
		return nil, err
	}
	return private(items[0]), nil
}

func (h Handler) list(ctx context.Context, in *listInput) (*result[AnnouncementPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	after, err := readCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, next, err := h.service.List(ctx, in.Status, after, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.bodies(ctx, rows...)
	if err != nil {
		return nil, err
	}
	page := AnnouncementPage{Items: items}
	if next != nil {
		cursor := writeCursor(*next)
		page.NextCursor = &cursor
	}
	return private(page), nil
}

func (h Handler) get(ctx context.Context, in *AnnouncementPath) (*result[Announcement], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, err := h.service.Get(ctx, in.ID)
	return h.answer(ctx, a, err)
}

func written(f AnnouncementForm) domain.Announcement {
	return domain.Announcement{Title: f.Title, Body: f.Body, Audience: f.Audience, Class: f.ClassGroupID}
}

func (h Handler) create(ctx context.Context, in *createInput) (*created, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, again, err := h.service.Create(ctx, in.Key, written(in.Body))
	out, err := h.answer(ctx, a, err)
	if err != nil {
		return nil, err
	}
	saved := &created{Cache: out.Cache, Body: out.Body}
	if again {
		saved.Replay = "true"
	}
	return saved, nil
}

func (h Handler) update(ctx context.Context, in *updateInput) (*result[Announcement], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, err := h.service.Edit(ctx, in.ID, version(in.Match), written(in.Body))
	return h.answer(ctx, a, err)
}

func (h Handler) publish(ctx context.Context, in *publishInput) (*result[Announcement], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, err := h.service.Publish(ctx, in.ID, version(in.Match))
	return h.answer(ctx, a, err)
}

func (h Handler) withdraw(ctx context.Context, in *withdrawInput) (*result[Announcement], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, err := h.service.Withdraw(ctx, in.ID, version(in.Match), in.Body.Reason)
	return h.answer(ctx, a, err)
}
