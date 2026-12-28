package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/transport/internal/domain"
)

func (s Service) ListShuttles(ctx context.Context) (d.ShuttleList, error) {
	out := d.ShuttleList{Staff: []d.ShuttlePerson{}, Pupils: []d.ShuttlePerson{}}
	by, err := s.School.Caller(ctx, ListShuttles)
	if err != nil {
		return out, err
	}
	var owner *value.ID
	if !by.All {
		owner = &by.Staff
	}
	out.Day = by.Day
	out.Items, err = s.Store.Routes(ctx, owner)
	if err != nil {
		return out, err
	}
	ids := []value.ID{}
	staff := map[value.ID]bool{}
	onTrip := map[value.ID]bool{}
	for _, r := range out.Items {
		ids = append(ids, r.Plan.Students()...)
		staff[r.Plan.DriverID], staff[r.Plan.AttendantID] = true, true
		// Crew still have to account for every rider if enrolment changes on the road.
		if r.Open() && (r.Plan.AttendantID == by.Staff || r.Plan.DriverID == by.Staff) {
			for _, rider := range r.Trip.Roll {
				onTrip[rider.StudentID] = true
			}
		}
	}
	names, err := s.School.Pupils(ctx, ids, onTrip)
	if err != nil {
		return out, err
	}
	for id, name := range names {
		out.Pupils = append(out.Pupils, d.ShuttlePerson{ID: id, Name: name})
	}
	crew, err := s.School.Crew(ctx, by.Day, nil)
	if err != nil {
		return out, err
	}
	for _, person := range crew {
		if by.All || staff[person.ID] {
			out.Staff = append(out.Staff, person)
		}
	}
	return out, s.School.Seen(ctx, "listShuttles", ids)
}

func (s Service) ListRiders(ctx context.Context) (d.RiderList, error) {
	out := d.RiderList{Items: []d.RiderGroup{}}
	if _, err := s.School.Caller(ctx, ListRiders); err != nil {
		return out, err
	}
	routes, err := s.Store.Routes(ctx, nil)
	if err != nil {
		return out, err
	}
	var ids []value.ID
	for _, r := range routes {
		if !r.Plan.Archived {
			ids = append(ids, r.Plan.Students()...)
		}
	}
	names, err := s.School.Pupils(ctx, ids, nil)
	if err != nil {
		return out, err
	}
	for _, r := range routes {
		if r.Plan.Archived {
			continue
		}
		group := d.RiderGroup{Pupils: []d.ShuttlePerson{}, ShuttleSaved: r.ShuttleSaved, Label: r.Plan.Label}
		for _, id := range r.Plan.Students() {
			if name := names[id]; name != "" {
				group.Pupils = append(group.Pupils, d.ShuttlePerson{ID: id, Name: name})
			}
		}
		out.Items = append(out.Items, group)
	}
	return out, s.School.Seen(ctx, "listRiders", ids)
}

func (s Service) ChildRides(ctx context.Context) (d.ChildJourneys, error) {
	var out d.ChildJourneys
	if _, err := s.School.Caller(ctx, ChildRides); err != nil {
		return out, err
	}
	items, err := s.Store.Family(ctx)
	if err != nil {
		return out, err
	}
	out.Items = items
	return out, s.School.Seen(ctx, "childRides", nil)
}
