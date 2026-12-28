package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type SchoolEventDetails struct {
	Title    string     `json:"title" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f\\x7f]+$"`
	Kind     string     `json:"kind" enum:"activity,exam,meeting"`
	StartsOn value.Date `json:"startsOn" format:"date" maxLength:"10"`
	EndsOn   value.Date `json:"endsOn" format:"date" maxLength:"10" doc:"Last day, the same as startsOn for one day."`
	Note     string     `json:"note" maxLength:"300" pattern:"^[^\\x00-\\x1f\\x7f]*$" doc:"Free text such as the hour and the place. Empty when there is none."`
}

func (SchoolEventDetails) SchemaDescription() string {
	return "What the calendar shows about one school event. Every member of the unit reads it."
}

func (d SchoolEventDetails) details() domain.EventDetails {
	return domain.EventDetails{
		Title: d.Title, Kind: domain.EventKind(d.Kind), Note: d.Note, Period: domain.Period{Start: d.StartsOn, End: d.EndsOn},
	}
}

type SchoolEvent struct {
	SchoolEventDetails
	ID      value.ID `json:"id" format:"uuid" maxLength:"36"`
	Version int32    `json:"version" format:"int32" minimum:"1" maximum:"2147483647"`
}

func (SchoolEvent) SchemaDescription() string { return "An entry on the school calendar." }

type SchoolEventPage struct {
	Items      []SchoolEvent `json:"items" maxItems:"200"`
	NextCursor *string       `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[^\\x00-\\x1f]*$"`
}

func (SchoolEventPage) SchemaDescription() string {
	return "School events ordered by start date and ID."
}

type SchoolEventPath struct {
	SchoolEventID value.ID `path:"schoolEventId" format:"uuid" maxLength:"36" doc:"School event ID."`
}

type listSchoolEventsInput struct {
	server.PageParams
	From value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"First day to show."`
	To   value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Last day to show, at most 400 days in all."`
}

type updateSchoolEventInput struct {
	SchoolEventPath
	VersionHeaders
	Body SchoolEventDetails
}

type removeSchoolEventInput struct {
	SchoolEventPath
	VersionHeaders
}

func (h *Groups) registerSchoolEvents(c app.Contracts) {
	app.Handle[listSchoolEventsInput, result[SchoolEventPage]](c, "unit", "roster.school_event.read", huma.Operation{
		OperationID: "listSchoolEvents", Method: "GET", Path: "/school-events",
		Summary: "List school events", Description: "The events that touch the asked days, ordered by start date and ID.",
	}, setupHandler(h, false, h.listSchoolEvents))
	app.Handle[created[SchoolEventDetails], result[SchoolEvent]](c, "unit", "roster.school_event.create", huma.Operation{
		OperationID: "createSchoolEvent", Method: "POST", Path: "/school-events",
		Summary: "Create school event", Description: "Puts one event on the calendar.",
		DefaultStatus: 201, RequestBody: &huma.RequestBody{Description: "The event."},
	}, setupHandler(h, true, h.createSchoolEvent))
	app.Handle[updateSchoolEventInput, result[SchoolEvent]](c, "unit", "roster.school_event.update", huma.Operation{
		OperationID: "updateSchoolEvent", Method: "PUT", Path: "/school-events/{schoolEventId}",
		Summary: "Update school event", Description: "Replaces every detail of the event.",
		Errors: versioned(), RequestBody: &huma.RequestBody{Description: "The event as it should read now."},
	}, setupHandler(h, true, h.updateSchoolEvent))
	app.Handle[removeSchoolEventInput, result[SchoolEvent]](c, "unit", "roster.school_event.remove", huma.Operation{
		OperationID: "removeSchoolEvent", Method: "POST", Path: "/school-events/{schoolEventId}/remove",
		Summary: "Remove school event", Description: "Takes the event off the calendar and answers with it as it last read.",
		Errors: versioned(),
	}, setupHandler(h, true, h.removeSchoolEvent))
}

func schoolEventView(e domain.SchoolEvent) SchoolEvent {
	return SchoolEvent{ID: e.ID, Version: e.Version, SchoolEventDetails: SchoolEventDetails{
		Title: e.Title, Kind: string(e.Kind), Note: e.Note, StartsOn: e.Period.Start, EndsOn: e.Period.End,
	}}
}

func schoolEventResult(e domain.SchoolEvent, err error) (*result[SchoolEvent], error) {
	if err != nil {
		return nil, groupProblem(err)
	}
	return &result[SchoolEvent]{schoolEventView(e)}, nil
}

func (h *Groups) listSchoolEvents(ctx context.Context, in *listSchoolEventsInput) (*result[SchoolEventPage], error) {
	events, err := h.Events.List(ctx, domain.Period{Start: in.From, End: in.To})
	if err != nil {
		return nil, groupProblem(err)
	}
	rows, next, err := page(events, in.PageParams, func(e domain.SchoolEvent) value.ID { return e.ID })
	if err != nil {
		return nil, err
	}
	out := SchoolEventPage{Items: make([]SchoolEvent, 0, len(rows)), NextCursor: next}
	for _, e := range rows {
		out.Items = append(out.Items, schoolEventView(e))
	}
	return &result[SchoolEventPage]{out}, nil
}

func (h *Groups) createSchoolEvent(ctx context.Context, in *created[SchoolEventDetails]) (*result[SchoolEvent], error) {
	return schoolEventResult(h.Events.Create(ctx, in.Key, in.Body.details()))
}

func (h *Groups) updateSchoolEvent(ctx context.Context, in *updateSchoolEventInput) (*result[SchoolEvent], error) {
	return schoolEventResult(h.Events.Change(ctx, in.SchoolEventID, version(in.IfMatch), in.Body.details()))
}

func (h *Groups) removeSchoolEvent(ctx context.Context, in *removeSchoolEventInput) (*result[SchoolEvent], error) {
	return schoolEventResult(h.Events.Remove(ctx, in.SchoolEventID, version(in.IfMatch)))
}
