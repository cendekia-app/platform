package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// CentralPage is the public page of a foundation as its office keeps it.
type CentralPage struct {
	Address   string `json:"address" maxLength:"40" pattern:"^[a-z0-9-]*$" doc:"The last part of the page's web address. Empty until somebody chose one."`
	Name      string `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The name families read."`
	Published bool   `json:"published" doc:"Families can open the page."`
}

type SchoolOnPage struct {
	Name    string     `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Address string     `json:"address" maxLength:"40" pattern:"^[a-z0-9-]+$" doc:"Address of the school's own page."`
	Waves   []OpenWave `json:"waves" maxItems:"200"`
}

type PublicCentralPage struct {
	Name    string         `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Schools []SchoolOnPage `json:"schools" maxItems:"200"`
}

// OnwardWave is a wave of another school of the foundation.
type OnwardWave struct {
	OpenWave
	SchoolID   value.ID `json:"schoolId" format:"uuid" maxLength:"36"`
	SchoolName string   `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	OwnPupils  bool     `json:"ownPupils" doc:"Only for pupils of the foundation."`
}

type OnwardWaves struct {
	Items []OnwardWave `json:"items" maxItems:"500"`
}

// OnwardTrip is where a pupil went and how it stands there.
type OnwardTrip struct {
	ID           value.ID    `json:"id" format:"uuid" maxLength:"36"`
	SchoolName   string      `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	IntakeID     value.ID    `json:"intakeId" format:"uuid" maxLength:"36"`
	WaveName     string      `json:"waveName" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYear   string      `json:"schoolYear" maxLength:"9" pattern:"^([0-9]{4}/[0-9]{4})?$"`
	GradeLevel   string      `json:"gradeLevel" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	State        string      `json:"state" maxLength:"10" enum:"waiting,returned,refused,registered,offered,reserve,accepted,enrolled,declined,withdrawn,expired" doc:"The state of the form, and of the application once the other office took it in."`
	Reason       string      `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What the other school wrote about the form."`
	OfferUntil   *value.Date `json:"offerUntil,omitempty" format:"date" maxLength:"10" doc:"Last day to take the seat."`
	ReservePlace *int32      `json:"reservePlace,omitempty" minimum:"1" maximum:"100000"`
	ByFamily     bool        `json:"byFamily" doc:"The guardian sent the child, not the office."`
	SentAt       time.Time   `json:"sentAt" format:"date-time"`
}

type OnwardPupil struct {
	OnwardTrip
	StudentID   value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	StudentName string   `json:"studentName" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
}

type OnwardPupils struct {
	Items []OnwardPupil `json:"items" maxItems:"1000"`
}

type OnwardTarget struct {
	SchoolID value.ID `json:"schoolId" format:"uuid" maxLength:"36"`
	IntakeID value.ID `json:"intakeId" format:"uuid" maxLength:"36"`
	Consent  bool     `json:"consent" doc:"The guardian of each pupil agrees that the other school gets the details for this wave."`
}

type OnwardClass struct {
	OnwardTarget
	StudentIDs []value.ID `json:"studentIds" minItems:"1" maxItems:"60" format:"uuid" maxLength:"36"`
}

type OnwardResult struct {
	StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
	Code      string   `json:"code,omitempty" maxLength:"19" pattern:"^([0-9A-Z]{4}(-[0-9A-Z]{4}){3})?$" doc:"For the guardian. Shown once."`
	Gap       string   `json:"gap,omitempty" maxLength:"12" enum:"inactive,no_guardian,no_phone,details,already_sent" doc:"Why the pupil was not sent."`
}

type OnwardResults struct {
	Items []OnwardResult `json:"items" maxItems:"60"`
}

type OnwardChild struct {
	Waves        []OnwardWave `json:"waves" maxItems:"500"`
	Applications []OnwardTrip `json:"applications" maxItems:"1000"`
	Code         string       `json:"code,omitempty" maxLength:"19" pattern:"^([0-9A-Z]{4}(-[0-9A-Z]{4}){3})?$" doc:"Only after sending: opens the application to add photos of documents."`
}

type FoundationWave struct {
	ID             value.ID     `json:"id" format:"uuid" maxLength:"36"`
	Name           string       `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYear     string       `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	GradeLevel     string       `json:"gradeLevel" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	OwnPupils      bool         `json:"ownPupils" doc:"Only for pupils of the foundation."`
	Status         string       `json:"status" enum:"open,closed" maxLength:"6"`
	OpensOn        value.Date   `json:"opensOn" format:"date" maxLength:"10"`
	EndsOn         value.Date   `json:"endsOn" format:"date" maxLength:"10"`
	Seats          int32        `json:"seats" minimum:"1" maximum:"2000"`
	Counts         IntakeCounts `json:"counts"`
	WaitingOnline  int32        `json:"waitingOnline" minimum:"0" maximum:"100000" doc:"Forms the office has not looked at."`
	FromFoundation int32        `json:"fromFoundation" minimum:"0" maximum:"100000" doc:"Pupils another school of the foundation or their guardian sent from there."`
}

type FoundationSchool struct {
	UnitID value.ID         `json:"unitId" format:"uuid" maxLength:"36"`
	Name   string           `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Waves  []FoundationWave `json:"waves" maxItems:"200"`
}

type FoundationAdmissions struct {
	Schools []FoundationSchool `json:"schools" maxItems:"200"`
}

func (CentralPage) SchemaDescription() string { return "The foundation's page for families." }
func (SchoolOnPage) SchemaDescription() string {
	return "A school on the foundation's page with its open waves."
}
func (PublicCentralPage) SchemaDescription() string {
	return "The schools of a foundation that take applications."
}
func (OnwardWave) SchemaDescription() string {
	return "A wave of another school that takes pupils today."
}
func (OnwardWaves) SchemaDescription() string { return "Waves by last day." }
func (OnwardTrip) SchemaDescription() string {
	return "An application of a pupil at another school of the foundation."
}
func (OnwardPupil) SchemaDescription() string    { return "A pupil who was sent, with where it stands." }
func (OnwardPupils) SchemaDescription() string   { return "Pupils who were sent, newest first." }
func (OnwardTarget) SchemaDescription() string   { return "The wave, and the consent to share." }
func (OnwardClass) SchemaDescription() string    { return "Pupils for one wave of another school." }
func (OnwardResult) SchemaDescription() string   { return "What became of one pupil." }
func (OnwardResults) SchemaDescription() string  { return "What became of the pupils." }
func (OnwardChild) SchemaDescription() string    { return "The waves for a child and its applications." }
func (FoundationWave) SchemaDescription() string { return "A wave in numbers." }
func (FoundationSchool) SchemaDescription() string {
	return "A school with its waves of the last year."
}
func (FoundationAdmissions) SchemaDescription() string {
	return "Admissions of a foundation, by school."
}

type (
	saveCentralPageInput struct{ Body CentralPage }
	sendOnwardInput      struct {
		Key
		Body OnwardClass
	}
	sendChildInput struct {
		Key
		Body OnwardTarget
	}
	checkOnwardInput struct {
		SchoolID   value.ID   `query:"schoolId" required:"true" format:"uuid" maxLength:"36" doc:"The other school."`
		IntakeID   value.ID   `query:"intakeId" required:"true" format:"uuid" maxLength:"36" doc:"Its wave."`
		StudentIDs []value.ID `query:"studentId,explode" required:"true" format:"uuid" maxLength:"36" minItems:"1" maxItems:"60" doc:"Pupils of the school."`
	}
	answerChildInput struct {
		ID value.ID `path:"onwardId" format:"uuid" maxLength:"36" doc:"Application ID at the school of origin."`
		Key
		Body OwnAnswer
	}
)

const (
	offProblem = " Problems: central-off, admission-unavailable"
	child      = "/family/onward-applications"
)

func (h Handler) centralContracts(c app.Contracts) {
	public(c, h, "admission.portal.read", h.limits.codes, huma.Operation{
		OperationID: "showCentralPage", Security: withNobody, Method: "GET", Path: "/central-pages/{address}", Summary: "Read a foundation's public page", Description: "Its schools with their open waves." + family + "page-not-found.",
	}, h.showCentralPage)
	app.Handle[struct{}, result[CentralPage]](c, "unit", "admission.central_page.read", huma.Operation{
		OperationID: "getCentralPage", Method: "GET", Path: "/central-page", Summary: "Read the foundation's page settings", Description: "Only in the office of a foundation." + offProblem + ", not-the-office.", Errors: []int{409},
	}, h.getCentralPage)
	app.Handle[saveCentralPageInput, result[CentralPage]](c, "unit", "admission.central_page.update", huma.Operation{
		OperationID: "saveCentralPage", Method: "PUT", Path: "/central-page", Summary: "Open or close the foundation's page", RequestBody: body("The address, the name, and whether families can open it."),
		Description: "The page shows each school whose own page is open." + offProblem + ", not-the-office, address-taken.", Errors: []int{409},
	}, h.saveCentralPage)
	app.Handle[struct{}, result[OnwardWaves]](c, "unit", "admission.onward.read", huma.Operation{
		OperationID: "listOnwardWaves", Method: "GET", Path: "/onward-waves", Summary: "List the waves pupils can go on to", Description: "Of the other schools of the foundation that take applications today." + always + ", central-off.", Errors: []int{409},
	}, h.listOnwardWaves)
	app.Handle[struct{}, result[OnwardPupils]](c, "unit", "admission.onward.read", huma.Operation{
		OperationID: "listOnwardApplications", Method: "GET", Path: "/onward-applications", Summary: "List the pupils who were sent onward", Description: "With where each application stands. The read is audited." + always + ", central-off.", Errors: []int{409},
	}, h.listOnward)
	app.Handle[checkOnwardInput, result[OnwardResults]](c, "unit", "admission.onward.read", huma.Operation{
		OperationID: "checkOnwardPupils", Method: "GET", Path: "/onward-checks", Summary: "Check who can go on to a wave", Description: "Sends nobody. A pupil without a gap can go now; the result never has a code." + always + ", central-off, online-closed.", Errors: []int{409},
	}, h.checkOnward)
	app.Handle[sendOnwardInput, app.CreatedBody[OnwardResults]](c, "unit", "admission.onward.create", huma.Operation{
		OperationID: "sendOnwardApplications", Method: "POST", Path: "/onward-applications", Summary: "Send pupils to a wave of another school", DefaultStatus: 201, RequestBody: body("The wave, the pupils and the consent."),
		Description: "Each pupil stands on their own: one who cannot go is left out with the reason. The same request again returns new codes for the same applications." + always + ", central-off, online-closed.", Errors: []int{409},
	}, h.sendOnward)
	app.Handle[struct{}, result[OnwardChild]](c, app.ChildScope, "admission.onward.read", huma.Operation{
		OperationID: "getChildOnward", Method: "GET", Path: child, Summary: "Read where a child can go on to", Description: "The waves for the child and the applications that were sent. Problems: child-not-found, central-off.", Errors: []int{409},
	}, h.getChildOnward)
	app.Handle[sendChildInput, app.CreatedBody[OnwardChild]](c, app.ChildScope, "admission.onward.create", huma.Operation{
		OperationID: "sendChildOnward", Method: "POST", Path: child, Summary: "Send one's child to a wave", DefaultStatus: 201, RequestBody: body("The wave and the consent."),
		Description: "With the details the school has of the child and the caller. Problems: child-not-found, central-off, online-closed, onward-refused.", Errors: []int{409},
	}, h.sendChildOnward)
	app.Handle[answerChildInput, result[OnwardChild]](c, app.ChildScope, "admission.onward.respond", huma.Operation{
		OperationID: "answerChildOnward", Method: "POST", Path: child + "/{onwardId}/answer", Summary: "Take the seat for one's child or withdraw", DefaultStatus: 200, RequestBody: body("The answer."),
		Description: "The seat can be taken until the last day of the offer. Problems: child-not-found, central-off, submission-state, application-state, offer-expired.", Errors: []int{409},
	}, h.answerChildOnward)
	app.Handle[struct{}, result[FoundationAdmissions]](c, "foundation", "admission.central.read", huma.Operation{
		OperationID: "getFoundationAdmissions", Method: "GET", Path: "/foundation/admissions", Summary: "Read admissions of every school", Description: "Waves of the last year in numbers, without names. A school that takes no part is left out.",
	}, h.foundationAdmissions)
}

func pageBody(p domain.FoundationPage) CentralPage {
	return CentralPage{Address: p.Address, Name: p.Name, Published: p.Published}
}

// answer runs one use case of central admissions and turns its result into a body.
func answer[T, B any](h Handler, run func(*application.Central) (T, error), to func(T) B) (B, error) {
	var none B
	if h.central == nil {
		return none, errNoDatabase
	}
	out, err := run(h.central)
	if err != nil {
		return none, problem(err)
	}
	return to(out), nil
}

func privately[B any](b B, err error) (*result[B], error) {
	if err != nil {
		return nil, err
	}
	return private(b), nil
}

func created[B any](b B, err error) (*app.CreatedBody[B], error) {
	if err != nil {
		return nil, err
	}
	return app.Created(b, false), nil
}

func (h Handler) showCentralPage(ctx context.Context, in *PageAddress) (PublicCentralPage, error) {
	page, schools, err := h.central.Show(ctx, in.Address)
	out := PublicCentralPage{Name: page.Name, Schools: make([]SchoolOnPage, len(schools))}
	for n, s := range schools {
		out.Schools[n] = SchoolOnPage{Name: s.Portal.UnitName, Address: s.Portal.Address, Waves: make([]OpenWave, len(s.Waves))}
		for k, i := range s.Waves {
			out.Schools[n].Waves[k] = openWave(i)
		}
	}
	return out, err //nolint:wrapcheck // public turns it into a problem
}

func (h Handler) getCentralPage(ctx context.Context, _ *struct{}) (*result[CentralPage], error) {
	return privately(answer(h, func(c *application.Central) (domain.FoundationPage, error) { return c.Page(ctx) }, pageBody))
}

func (h Handler) saveCentralPage(ctx context.Context, in *saveCentralPageInput) (*result[CentralPage], error) {
	p := domain.FoundationPage{Address: in.Body.Address, Name: in.Body.Name, Published: in.Body.Published}
	return privately(answer(h, func(c *application.Central) (domain.FoundationPage, error) { return c.SavePage(ctx, p) }, pageBody))
}

func onwardWaves(waves []application.NextWave) []OnwardWave {
	out := make([]OnwardWave, len(waves))
	for n, w := range waves {
		out[n] = OnwardWave{OpenWave: openWave(w.Intake), SchoolID: w.School.ID, SchoolName: w.School.Name, OwnPupils: w.Intake.Audience == domain.OwnPupils}
	}
	return out
}

func (h Handler) listOnwardWaves(ctx context.Context, _ *struct{}) (*result[OnwardWaves], error) {
	return privately(answer(h, func(c *application.Central) ([]application.NextWave, error) { return c.Waves(ctx) },
		func(waves []application.NextWave) OnwardWaves { return OnwardWaves{Items: onwardWaves(waves)} }))
}

func (h Handler) trip(t application.Trip) OnwardTrip {
	out := OnwardTrip{
		ID: t.ID, SchoolName: t.Wave.School.Name, IntakeID: t.Intake, WaveName: t.Wave.Intake.Name, SchoolYear: t.Wave.Intake.Year.Name, GradeLevel: t.Wave.Intake.Year.GradeName,
		State: t.Standing.State(h.today()), Reason: t.Standing.Reason, ByFamily: t.Guardian != nil, SentAt: t.SentAt,
	}
	if a := t.Standing.Application; a != nil {
		out.OfferUntil, out.ReservePlace = a.OfferUntil, a.ReservePlace
	}
	return out
}

func (h Handler) listOnward(ctx context.Context, _ *struct{}) (*result[OnwardPupils], error) {
	return privately(answer(h, func(c *application.Central) ([]application.Trip, error) { return c.Sent(ctx) }, func(trips []application.Trip) OnwardPupils {
		out := OnwardPupils{Items: make([]OnwardPupil, len(trips))}
		for n, t := range trips {
			out.Items[n] = OnwardPupil{OnwardTrip: h.trip(t), StudentID: t.Student, StudentName: t.Name}
		}
		return out
	}))
}

func (h Handler) sendOnward(ctx context.Context, in *sendOnwardInput) (*app.CreatedBody[OnwardResults], error) {
	b := in.Body
	return created(answer(h, func(c *application.Central) ([]application.Departure, error) {
		return c.Send(ctx, b.SchoolID, b.IntakeID, b.StudentIDs, b.Consent, in.Key.Key)
	}, onwardResults))
}

func (h Handler) checkOnward(ctx context.Context, in *checkOnwardInput) (*result[OnwardResults], error) {
	return privately(answer(h, func(c *application.Central) ([]application.Departure, error) {
		return c.Check(ctx, in.SchoolID, in.IntakeID, in.StudentIDs)
	}, onwardResults))
}

func onwardResults(rows []application.Departure) OnwardResults {
	out := OnwardResults{Items: make([]OnwardResult, len(rows))}
	for n, r := range rows {
		out.Items[n] = OnwardResult{StudentID: r.Student, Code: r.Code, Gap: string(r.Gap)}
	}
	return out
}

func (h Handler) childBody(c application.ChildOnward) OnwardChild {
	out := OnwardChild{Waves: onwardWaves(c.Waves), Applications: make([]OnwardTrip, len(c.Trips)), Code: c.Code}
	for n, t := range c.Trips {
		out.Applications[n] = h.trip(t)
	}
	return out
}

func (h Handler) getChildOnward(ctx context.Context, _ *struct{}) (*result[OnwardChild], error) {
	return privately(answer(h, func(c *application.Central) (application.ChildOnward, error) { return c.Child(ctx) }, h.childBody))
}

func (h Handler) sendChildOnward(ctx context.Context, in *sendChildInput) (*app.CreatedBody[OnwardChild], error) {
	return created(answer(h, func(c *application.Central) (application.ChildOnward, error) {
		return c.SendChild(ctx, in.Body.SchoolID, in.Body.IntakeID, in.Body.Consent, in.Key.Key)
	}, h.childBody))
}

func (h Handler) answerChildOnward(ctx context.Context, in *answerChildInput) (*result[OnwardChild], error) {
	return privately(answer(h, func(c *application.Central) (application.ChildOnward, error) {
		return c.AnswerChild(ctx, in.ID, in.Body.Answer == "accept")
	}, h.childBody))
}

func (h Handler) foundationAdmissions(ctx context.Context, _ *struct{}) (*result[FoundationAdmissions], error) {
	return privately(answer(h, func(c *application.Central) ([]application.SchoolIntakes, error) { return c.Overview(ctx) }, func(schools []application.SchoolIntakes) FoundationAdmissions {
		out := FoundationAdmissions{Schools: make([]FoundationSchool, len(schools))}
		for n, s := range schools {
			out.Schools[n] = FoundationSchool{UnitID: s.School.ID, Name: s.School.Name, Waves: make([]FoundationWave, len(s.Waves))}
			for k, i := range s.Waves {
				out.Schools[n].Waves[k] = FoundationWave{
					ID: i.ID, Name: i.Name, SchoolYear: i.Year.Name, GradeLevel: i.Year.GradeName, OwnPupils: i.Audience == domain.OwnPupils, Status: string(i.Status), OpensOn: i.OpensOn, EndsOn: i.EndsOn,
					Seats: i.Seats, Counts: IntakeCounts(i.Counts), WaitingOnline: s.Inflow[i.ID].Waiting, FromFoundation: s.Inflow[i.ID].Own,
				}
			}
		}
		return out
	}))
}
