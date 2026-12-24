package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// FamilyAnnouncement is a published text as families read it.
type FamilyAnnouncement struct {
	ID             value.ID  `json:"id" format:"uuid" maxLength:"36"`
	Title          string    `json:"title" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Body           string    `json:"body" maxLength:"4000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"Plain text with line breaks."`
	ClassGroupName *string   `json:"classGroupName,omitempty" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$" doc:"Present when it is for one class only."`
	PublishedAt    time.Time `json:"publishedAt" maxLength:"40"`
	Opened         bool      `json:"opened" doc:"The guardian has opened it before."`
}

func (FamilyAnnouncement) SchemaDescription() string {
	return "A published announcement. It names no author."
}

// FamilyAnnouncementPage is one page of them.
type FamilyAnnouncementPage struct {
	Items      []FamilyAnnouncement `json:"items" maxItems:"50" nullable:"false"`
	NextCursor *string              `json:"nextCursor,omitempty" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" nullable:"false"`
}

func (FamilyAnnouncementPage) SchemaDescription() string {
	return "What the school published for the child's family, newest first."
}

type familyListInput struct {
	Limit  int    `query:"limit" minimum:"1" maximum:"50" default:"20" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[A-Za-z0-9_-]*$" doc:"Opaque token from the previous page."`
}

func (h Handler) familyContracts(c app.Contracts) {
	app.Handle[familyListInput, result[FamilyAnnouncementPage]](c, app.ChildScope, "communication.announcement.read", huma.Operation{
		OperationID: "listChildAnnouncements", Method: "GET", Path: "/family/announcements", Summary: "Read the announcements for one's own child",
		Description: "Published for the school or the class the child is in today, newest first. Problems: child-not-found, announcements-off, invalid-cursor.",
	}, h.childAnnouncements)
	app.Handle[AnnouncementPath, struct{}](c, app.ChildScope, "communication.announcement.read", huma.Operation{
		OperationID: "openChildAnnouncement", Method: "POST", Path: "/family/announcements/{announcementId}/open", Summary: "Record that a guardian opened an announcement", DefaultStatus: 204,
		Description: "Only the first time counts. The school sees a number and no names. Problems: child-not-found, announcements-off, not-found.", Errors: []int{404},
	}, h.openChildAnnouncement)
}

func (h Handler) childAnnouncements(ctx context.Context, in *familyListInput) (*result[FamilyAnnouncementPage], error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	after, err := readCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	rows, next, err := h.family.Announcements(ctx, after, in.Limit)
	if err != nil {
		return nil, problem(err)
	}
	page := FamilyAnnouncementPage{Items: make([]FamilyAnnouncement, len(rows))}
	for i, a := range rows {
		page.Items[i] = FamilyAnnouncement{ID: a.ID, Title: a.Title, Body: a.Body, ClassGroupName: a.ClassName, PublishedAt: *a.PublishedAt, Opened: a.Opened}
	}
	if next != nil {
		cursor := writeCursor(*next)
		page.NextCursor = &cursor
	}
	return private(page), nil
}

func (h Handler) openChildAnnouncement(ctx context.Context, in *AnnouncementPath) (*struct{}, error) {
	if h.family == nil {
		return nil, errNoDatabase
	}
	if err := h.family.Opened(ctx, in.ID); err != nil {
		return nil, problem(err)
	}
	return &struct{}{}, nil
}
