package http

import (
	"context"

	a "github.com/cendekia-app/platform/apps/backend/modules/search/internal/application"
)

func choices(rows []a.Choice, err error) (*result[TimelineChoices], error) {
	items := make([]TimelineChoice, len(rows))
	for i, c := range rows {
		items[i] = TimelineChoice{ID: c.ID, Name: c.Name}
	}
	return respond(TimelineChoices{Items: items}, err)
}

func (h handler) listTimelineClasses(ctx context.Context, _ *struct{}) (*result[TimelineChoices], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	return choices(h.service.Classes(ctx))
}

func (h handler) listTimelinePupils(ctx context.Context, in *classPath) (*result[TimelineChoices], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	return choices(h.service.Pupils(ctx, in.ID))
}

func (h handler) getStudentTimeline(ctx context.Context, in *studentPath) (*result[StudentTimeline], error) {
	if h.service == nil {
		return nil, noDatabase
	}
	rows, err := h.service.Timeline(ctx, in.ID)
	items := make([]TimelineEntry, len(rows))
	for i, v := range rows {
		items[i] = TimelineEntry{Kind: v.Kind, Day: v.Day, Detail: v.Detail, Balance: v.Balance}
	}
	return respond(StudentTimeline{Items: items}, err)
}
