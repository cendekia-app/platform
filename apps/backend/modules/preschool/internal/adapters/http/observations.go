package http

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/preschool/internal/domain"
)

func (h Handler) classObservations(ctx context.Context, in *classObservationsInput) (*app.PrivateBody[ClassObservations], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	c, err := h.service.ClassObservations(ctx, in.ID, in.Semester.Semester)
	out := ClassObservations{ClassID: c.Class.ID, ClassName: c.Class.Name, CanWrite: c.Mine, Pupils: make([]ObservedPupil, len(c.Pupils))}
	for i, p := range c.Pupils {
		n := p.Counts
		out.Pupils[i] = ObservedPupil{StudentID: p.ID, StudentName: p.Name, LastObserved: p.Last, Counts: AspectCounts{
			Religion: n["religion"], Pancasila: n["pancasila"], Motor: n["motor"], Cognitive: n["cognitive"], Language: n["language"], Social: n["social"],
		}}
	}
	return answer(out, err)
}

func (h Handler) studentObservations(ctx context.Context, in *studentObservationsInput) (*app.PrivateBody[StudentObservations], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	me, rows, err := h.service.Observations(ctx, in.ID, in.Semester.Semester)
	if err != nil {
		return nil, problem(err)
	}
	items, err := h.observations(ctx, me.Staff, rows)
	return answer(StudentObservations{Items: items}, err)
}

func (h Handler) observations(ctx context.Context, me value.ID, rows []domain.Observation) ([]Observation, error) {
	authors := make([]value.ID, len(rows))
	for i, o := range rows {
		authors[i] = o.Author
	}
	names, err := h.service.School.StaffNames(ctx, authors)
	if err != nil {
		return nil, err //nolint:wrapcheck // the port says what failed
	}
	out := make([]Observation, len(rows))
	for i, o := range rows {
		out[i] = Observation{ID: o.ID, ObservationForm: ObservationForm{o.Student, ObservationText{ObservedOn: o.On, Aspects: o.Aspects, Text: o.Text}}, Mine: o.Author == me, Version: o.Version}
		if name, ok := names[o.Author]; ok {
			out[i].AuthorName = &name
		}
	}
	return out, nil
}

// observation answers with one observation the caller wrote.
func (h Handler) observation(ctx context.Context, o domain.Observation, err error) (Observation, error) {
	if err != nil {
		return Observation{}, problem(err)
	}
	rows, err := h.observations(ctx, o.Author, []domain.Observation{o})
	if err != nil {
		return Observation{}, problem(err)
	}
	return rows[0], nil
}

func seen(in ObservationText) domain.Observation {
	return domain.Observation{On: in.ObservedOn, Aspects: in.Aspects, Text: in.Text}
}

func (h Handler) observe(ctx context.Context, in *observeInput) (*app.CreatedBody[Observation], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	o := seen(in.Body.ObservationText)
	o.Student = in.Body.StudentID
	o, replay, err := h.service.Observe(ctx, o, in.Key)
	out, err := h.observation(ctx, o, err)
	if err != nil {
		return nil, err
	}
	return app.Created(out, replay), nil
}

func (h Handler) revise(ctx context.Context, in *reviseInput) (*app.PrivateBody[Observation], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	o, err := h.service.Revise(ctx, in.ID, in.Version(), seen(in.Body))
	out, err := h.observation(ctx, o, err)
	if err != nil {
		return nil, err
	}
	return app.Private(out), nil
}

func (h Handler) discard(ctx context.Context, in *discardInput) (*noContent, error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	return done(h.service.Discard(ctx, in.ID, in.Version()))
}
