package http

import (
	"context"
	"strconv"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

func (h Handler) intake(ctx context.Context, i domain.Intake, err error) (*result[Intake], error) {
	if err != nil {
		return nil, problem(err)
	}
	people := []*domain.Person{&i.Made, i.Opened, i.Closed}
	for n := range i.Moves {
		people = append(people, &i.Moves[n].By)
	}
	s, err := h.staff(ctx, people...)
	if err != nil {
		return nil, problem(err)
	}
	return private(intakeBody(i, h.today(), s)), nil
}

func (h Handler) application(ctx context.Context, a domain.Application, i domain.Intake, err error) (*result[Application], error) {
	if err != nil {
		return nil, problem(err)
	}
	people := []*domain.Person{&a.Made}
	for n := range a.History {
		people = append(people, &a.History[n].By)
	}
	for n := range a.Results {
		people = append(people, &a.Results[n].By)
	}
	for n := range a.Agreed {
		people = append(people, &a.Agreed[n].By)
	}
	s, err := h.staff(ctx, people...)
	if err != nil {
		return nil, problem(err)
	}
	return private(applicationBody(a, i, h.today(), s)), nil
}

func (h Handler) listIntakes(ctx context.Context, _ *listIntakesInput) (*result[Intakes], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	rows, err := h.service.Intakes(ctx, value.ID{})
	if err != nil {
		return nil, problem(err)
	}
	people := make([]*domain.Person, 0, 3*len(rows))
	for n := range rows {
		people = append(people, &rows[n].Made, rows[n].Opened, rows[n].Closed)
	}
	s, err := h.staff(ctx, people...)
	if err != nil {
		return nil, problem(err)
	}
	out := Intakes{Items: make([]Intake, len(rows))}
	for n, i := range rows {
		out.Items[n] = intakeBody(i, h.today(), s)
	}
	return private(out), nil
}

func (h Handler) getIntake(ctx context.Context, in *WavePath) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	if in.ID == (value.ID{}) {
		return nil, problem(domain.ErrNotFound)
	}
	rows, err := h.service.Intakes(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	return h.intake(ctx, rows[0], nil)
}

func plan(p IntakePlan) application.Plan {
	audience := domain.Everyone
	if p.OwnPupils {
		audience = domain.OwnPupils
	}
	return application.Plan{Audience: audience, Name: p.Name, Year: p.SchoolYearID, Grade: p.GradeLevelID, OpensOn: p.OpensOn, EndsOn: p.EndsOn, Seats: p.Seats, Order: domain.Order(p.Order), Documents: p.Documents,
		Later: p.LaterDocuments, Track: p.Track, Form: p.Form.domain(), Language: p.Language, Information: p.Information, Steps: stepsOf(p.Steps)}
}

func (h Handler) createIntake(ctx context.Context, in *createIntakeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, replayed, err := h.service.CreateIntake(ctx, plan(in.Body), in.Key.Key)
	out, err := h.intake(ctx, i, err)
	return replay(out, replayed), err
}

func replay[T any](out *result[T], replayed bool) *result[T] {
	if out != nil && replayed {
		out.Replay = "true"
	}
	return out
}

func (h Handler) updateIntake(ctx context.Context, in *updateIntakeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.UpdateIntake(ctx, in.ID, version(in.Match), plan(in.Body))
	return h.intake(ctx, i, err)
}

func (h Handler) openIntake(ctx context.Context, in *moveIntakeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.OpenIntake(ctx, in.ID, version(in.Match))
	return h.intake(ctx, i, err)
}

func (h Handler) closeIntake(ctx context.Context, in *moveIntakeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.CloseIntake(ctx, in.ID, version(in.Match))
	return h.intake(ctx, i, err)
}

func (h Handler) moveSeats(ctx context.Context, in *moveSeatsInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.MoveSeats(ctx, in.ID, version(in.Match), in.Body.ToIntakeID, in.Body.Seats, in.Body.Reason)
	return h.intake(ctx, i, err)
}

func (h Handler) listApplications(ctx context.Context, in *listApplicationsInput) (*result[ApplicationPage], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f := application.Filter{Intake: in.ID, Query: in.Q, Limit: in.Limit + 1, Status: make([]domain.Status, len(in.Status))}
	for n, s := range in.Status {
		f.Status[n] = domain.Status(s)
	}
	if in.Cursor != "" {
		after, err := strconv.ParseInt(in.Cursor, 10, 32)
		if err != nil {
			return nil, fault(422, "invalid-cursor", "Halaman tidak valid")
		}
		f.After = int32(after)
	}
	rows, i, err := h.service.Applications(ctx, f)
	if err != nil {
		return nil, problem(err)
	}
	page := ApplicationPage{}
	if limit := int(in.Limit); len(rows) > limit {
		next := strconv.Itoa(int(rows[limit-1].Number))
		page.NextCursor, rows = &next, rows[:limit]
	}
	page.Items = make([]ApplicationRow, len(rows))
	for n, a := range rows {
		page.Items[n] = rowBody(a, i, h.today())
	}
	return private(page), nil
}

func registration(f ApplicationForm, consent bool) (application.Form, error) {
	score, err := hundredths(f.Score)
	return application.Form{
		Child: f.Child.domain(), Guardian: f.Guardian.domain(), Consent: consent, Seen: f.DocumentsSeen, Score: score,
	}, err
}

func (h Handler) createApplication(ctx context.Context, in *createApplicationInput) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f, err := registration(in.Body.ApplicationForm, in.Body.Consent)
	if err != nil {
		return nil, err
	}
	a, i, replayed, err := h.service.Register(ctx, in.ID, f, in.Key.Key)
	out, err := h.application(ctx, a, i, err)
	return replay(out, replayed), err
}

func (h Handler) getApplication(ctx context.Context, in *ApplicationPath) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, i, err := h.service.Application(ctx, in.ID)
	return h.application(ctx, a, i, err)
}

func (h Handler) updateApplication(ctx context.Context, in *updateApplicationInput) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	f, err := registration(in.Body, true)
	if err != nil {
		return nil, err
	}
	a, i, err := h.service.UpdateApplication(ctx, in.ID, version(in.Match), f)
	return h.application(ctx, a, i, err)
}

func (h Handler) acceptApplication(ctx context.Context, in *moveApplicationInput) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, i, err := h.service.Accept(ctx, in.ID, version(in.Match))
	return h.application(ctx, a, i, err)
}

func (h Handler) withdrawApplication(ctx context.Context, in *endApplicationInput) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, i, err := h.service.Withdraw(ctx, in.ID, version(in.Match), in.Body.Reason)
	return h.application(ctx, a, i, err)
}

func (h Handler) declineApplication(ctx context.Context, in *endApplicationInput) (*result[Application], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	a, i, err := h.service.Decline(ctx, in.ID, version(in.Match), in.Body.Reason)
	return h.application(ctx, a, i, err)
}

func (h Handler) getSelection(ctx context.Context, in *WavePath) (*result[Selection], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	x, i, ranked, err := h.service.Selection(ctx, in.ID)
	if err != nil {
		return nil, problem(err)
	}
	s, err := h.staff(ctx, &x.Proposed, x.Decided)
	if err != nil {
		return nil, problem(err)
	}
	out := Selection{ID: x.ID, Status: string(x.Status), OfferUntil: x.OfferUntil, Reserves: x.Reserves, Stale: x.Stale, TieReason: x.TieReason, Reason: x.Reason,
		Proposed: s.did(x.Proposed), Decided: s.maybe(x.Decided), Rows: make([]SelectionRow, len(x.Rows)), Version: x.Version}
	for n, r := range x.Rows {
		out.Rows[n] = SelectionRow{ApplicationRow: rowBody(ranked[n], i, h.today()), Place: r.Place, Result: string(r.Result)}
	}
	return private(out), nil
}

func (h Handler) proposeSelection(ctx context.Context, in *proposeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.Propose(ctx, in.ID, version(in.Match), application.Proposal{OfferUntil: in.Body.OfferUntil, TieOrder: in.Body.TieOrder, TieReason: in.Body.TieReason})
	return h.intake(ctx, i, err)
}

func (h Handler) approveSelection(ctx context.Context, in *moveIntakeInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.Decide(ctx, in.ID, version(in.Match), true, "")
	return h.intake(ctx, i, err)
}

func (h Handler) rejectSelection(ctx context.Context, in *rejectInput) (*result[Intake], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, err := h.service.Decide(ctx, in.ID, version(in.Match), false, in.Body.Reason)
	return h.intake(ctx, i, err)
}

func (h Handler) offerNextReserve(ctx context.Context, in *offerInput) (*result[OfferResult], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, a, err := h.service.OfferNext(ctx, in.ID, version(in.Match), in.Body.OfferUntil)
	w, err := h.intake(ctx, i, err)
	if err != nil {
		return nil, err
	}
	return private(OfferResult{Intake: w.Body, Application: rowBody(a, i, h.today())}), nil
}

func (h Handler) enrolApplications(ctx context.Context, in *enrolInput) (*result[AdmittedResult], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	i, rows, err := h.service.Enrol(ctx, in.ID, version(in.Match), in.Body.ApplicationIDs, in.Body.Confirmed)
	w, err := h.intake(ctx, i, err)
	if err != nil {
		return nil, err
	}
	out := AdmittedResult{Intake: w.Body, Rows: make([]AdmittedRow, len(rows))}
	for n, r := range rows {
		out.Rows[n] = AdmittedRow{ApplicationID: r.Application, Number: r.Number, StudentID: r.Student}
		if r.Refusal != nil {
			out.Rows[n].Problem, out.Rows[n].Message = r.Refusal.Code, r.Refusal.Message
		}
	}
	return private(out), nil
}
