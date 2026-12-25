// Package http binds the front office intake to unit-scoped requests.
package http

import (
	"context"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// Handled is who did something and when.
type Handled struct {
	Name *string `json:"name,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Absent when the staff record is gone."`
	You  bool    `json:"you" doc:"True when it was the caller."`
	// Family is false for everything staff did.
	Family bool      `json:"family,omitempty" doc:"True when the family did it online."`
	At     time.Time `json:"at" format:"date-time"`
}

type IntakeCounts struct {
	Registered int32 `json:"registered" minimum:"0" maximum:"100000"`
	Ready      int32 `json:"ready" minimum:"0" maximum:"100000" doc:"Registered with every document seen, every step over and, where the wave ranks by score, a score."`
	Offered    int32 `json:"offered" minimum:"0" maximum:"100000"`
	Reserve    int32 `json:"reserve" minimum:"0" maximum:"100000"`
	Accepted   int32 `json:"accepted" minimum:"0" maximum:"100000"`
	Enrolled   int32 `json:"enrolled" minimum:"0" maximum:"100000"`
	Expired    int32 `json:"expired" minimum:"0" maximum:"100000"`
	Withdrawn  int32 `json:"withdrawn" minimum:"0" maximum:"100000"`
	Declined   int32 `json:"declined" minimum:"0" maximum:"100000"`
}

type Intake struct {
	ID             value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name           string     `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYearID   value.ID   `json:"schoolYearId" format:"uuid" maxLength:"36"`
	SchoolYearName string     `json:"schoolYearName" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	GradeLevelID   value.ID   `json:"gradeLevelId" format:"uuid" maxLength:"36"`
	GradeLevelName string     `json:"gradeLevelName" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	OpensOn        value.Date `json:"opensOn" format:"date" maxLength:"10"`
	EndsOn         value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Seats          int32      `json:"seats" minimum:"1" maximum:"2000"`
	FreeSeats      int32      `json:"freeSeats" minimum:"0" maximum:"2000" doc:"Seats nobody was offered, accepted or enrolled in."`
	OwnPupils      bool       `json:"ownPupils" doc:"Only for pupils of the foundation (0057)."`
	Order          string     `json:"order" enum:"registered,age,score" maxLength:"10"`
	Documents      []string   `json:"documents" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	WaveForm
	Status           string       `json:"status" enum:"draft,open,closed" maxLength:"6"`
	TakesApplicants  bool         `json:"takesApplicants" doc:"The wave is open and today is one of its days."`
	WaitingSelection bool         `json:"waitingSelection" doc:"A proposal waits for the principal."`
	Counts           IntakeCounts `json:"counts"`
	Made             Handled      `json:"made"`
	Opened           *Handled     `json:"opened,omitempty"`
	Closed           *Handled     `json:"closed,omitempty"`
	SeatMoves        []SeatMove   `json:"seatMoves,omitempty" maxItems:"100" doc:"Seats that came from or went to another track, newest first. Only when one wave is read."`
	Version          int32        `json:"version" minimum:"1" maximum:"2147483647"`
}

// SeatMove is free seats that changed track.
type SeatMove struct {
	Seats  int32   `json:"seats" minimum:"-2000" maximum:"2000" doc:"Below zero when they left this track."`
	Track  string  `json:"track" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"The other track."`
	Reason string  `json:"reason" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	By     Handled `json:"by"`
}

type SeatMoveRequest struct {
	ToIntakeID value.ID `json:"toIntakeId" format:"uuid" maxLength:"36" doc:"Another track of the same wave."`
	Seats      int32    `json:"seats" minimum:"1" maximum:"2000"`
	Reason     string   `json:"reason" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type Intakes struct {
	Items []Intake `json:"items" maxItems:"200"`
}

type IntakePlan struct {
	Name         string     `json:"name" minLength:"1" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYearID value.ID   `json:"schoolYearId" format:"uuid" maxLength:"36"`
	GradeLevelID value.ID   `json:"gradeLevelId" format:"uuid" maxLength:"36"`
	OpensOn      value.Date `json:"opensOn" format:"date" maxLength:"10"`
	EndsOn       value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Seats        int32      `json:"seats" minimum:"1" maximum:"2000"`
	OwnPupils    bool       `json:"ownPupils,omitempty" doc:"Only for pupils of the foundation. Such a wave stands on no public page."`
	Order        string     `json:"order" enum:"registered,age,score" maxLength:"10"`
	WaveForm
	Documents []string `json:"documents" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Originals the office must see before an application is ready."`
}

// WaveForm is what a wave asks beside the child and the guardian, and what it tells families.
type WaveForm struct {
	Track          string          `json:"track,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$" doc:"Name of the track. Waves with one name, year and grade level stand together."`
	Form           *FormPlan       `json:"form,omitempty" doc:"Empty means only the child and the guardian."`
	LaterDocuments []string        `json:"laterDocuments,omitempty" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Papers asked once the family has a seat."`
	Language       string          `json:"language,omitempty" enum:"id,en" maxLength:"2" doc:"Of the questions."`
	Information    string          `json:"information,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"What families read about the wave, such as costs and contact."`
	Steps          []SelectionStep `json:"steps,omitempty" maxItems:"7" doc:"What a child goes through before the decision, in this order."`
}

type ApplicantChild struct {
	Name           string     `json:"name" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Gender         string     `json:"gender" enum:"male,female" maxLength:"6"`
	BirthDate      value.Date `json:"birthDate" format:"date" maxLength:"10"`
	BirthPlace     string     `json:"birthPlace,omitempty" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	NISN           string     `json:"nisn,omitempty" maxLength:"10" pattern:"^([0-9]{10})?$"`
	PreviousSchool string     `json:"previousSchool,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type ApplicantGuardian struct {
	Name         string `json:"name" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Relationship string `json:"relationship" enum:"father,mother,guardian,other" maxLength:"8"`
	Phone        string `json:"phone" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
}

type ApplicationForm struct {
	Child         ApplicantChild    `json:"child"`
	Guardian      ApplicantGuardian `json:"guardian"`
	DocumentsSeen []string          `json:"documentsSeen" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	Score         *float64          `json:"score,omitempty" minimum:"0" maximum:"100" doc:"At most two decimals. Only where the wave ranks by score and no step counts; marks of steps make the score themselves."`
}

type NewApplication struct {
	ApplicationForm
	Consent bool `json:"consent" doc:"The guardian agreed that the school uses these details for admission."`
}

// ApplicationRow is one line of a wave. An erased application has no details.
type ApplicationRow struct {
	ID            value.ID    `json:"id" format:"uuid" maxLength:"36"`
	Number        int32       `json:"number" minimum:"1" maximum:"2147483647"`
	Name          string      `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	BirthDate     *value.Date `json:"birthDate,omitempty" format:"date" maxLength:"10"`
	Status        string      `json:"status" enum:"registered,offered,reserve,accepted,enrolled,declined,withdrawn,expired" maxLength:"10"`
	Ready         bool        `json:"ready"`
	DocumentsSeen int         `json:"documentsSeen" minimum:"0" maximum:"22" doc:"Of the papers asked at registration."`
	Score         *float64    `json:"score,omitempty" minimum:"0" maximum:"100"`
	ReservePlace  *int32      `json:"reservePlace,omitempty" minimum:"1" maximum:"100000"`
	OfferUntil    *value.Date `json:"offerUntil,omitempty" format:"date" maxLength:"10"`
	RegisteredAt  time.Time   `json:"registeredAt" format:"date-time"`
	Online        bool        `json:"online" doc:"The family applied online."`
	StudentID     *value.ID   `json:"studentId,omitempty" format:"uuid" maxLength:"36"`
	Unfinished    *int        `json:"unfinished,omitempty" minimum:"0" maximum:"400" doc:"Answers, papers and statements that a child with a seat still owes. Only for accepted."`
	Erased        bool        `json:"erased"`
	Version       int32       `json:"version" minimum:"1" maximum:"2147483647"`
}

type ApplicationPage struct {
	Items      []ApplicationRow `json:"items" maxItems:"200"`
	NextCursor *string          `json:"nextCursor,omitempty" maxLength:"10" pattern:"^[0-9]+$"`
}

type ApplicationEvent struct {
	From   string  `json:"from" maxLength:"10" enum:"registered,offered,reserve,accepted,enrolled,declined,withdrawn"`
	To     string  `json:"to" maxLength:"10" enum:"registered,offered,reserve,accepted,enrolled,declined,withdrawn"`
	By     Handled `json:"by"`
	Reason string  `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type Application struct {
	ApplicationRow
	IntakeID   value.ID           `json:"intakeId" format:"uuid" maxLength:"36"`
	Child      *ApplicantChild    `json:"child,omitempty"`
	Guardian   *ApplicantGuardian `json:"guardian,omitempty"`
	Seen       []string           `json:"seen" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	ConsentAt  time.Time          `json:"consentAt" format:"date-time"`
	Registered Handled            `json:"registered"`
	History    []ApplicationEvent `json:"history" maxItems:"50"`
	Steps      []StepProgress     `json:"steps" maxItems:"7"`
	DecidedOn  *value.Date        `json:"decidedOn,omitempty" format:"date" maxLength:"10" doc:"The day of the letter."`
	Agreements []GivenAgreement   `json:"agreements" maxItems:"8" doc:"The statements a guardian agreed to. Only for accepted."`
}

type SelectionRow struct {
	ApplicationRow
	Place  int32  `json:"place" minimum:"1" maximum:"100000"`
	Result string `json:"result" enum:"offered,reserve" maxLength:"7"`
}

type Selection struct {
	ID         value.ID       `json:"id" format:"uuid" maxLength:"36"`
	Status     string         `json:"status" enum:"waiting,approved,rejected" maxLength:"8"`
	OfferUntil value.Date     `json:"offerUntil" format:"date" maxLength:"10" doc:"Last day to re-register."`
	Reserves   int32          `json:"reserves" minimum:"0" maximum:"100000" doc:"Reserves of earlier decisions, who stay ahead of these."`
	Stale      bool           `json:"stale" doc:"An application changed since; the operator proposes again."`
	TieReason  string         `json:"tieReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Reason     string         `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Proposed   Handled        `json:"proposed"`
	Decided    *Handled       `json:"decided,omitempty"`
	Rows       []SelectionRow `json:"rows" maxItems:"10000"`
	Version    int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

type SelectionPlan struct {
	OfferUntil value.Date `json:"offerUntil" format:"date" maxLength:"10" doc:"Last day to re-register."`
	TieOrder   []value.ID `json:"tieOrder,omitempty" maxItems:"200" format:"uuid" maxLength:"36" doc:"The applications that rank equally across the last seat, in the order the operator decided."`
	TieReason  string     `json:"tieReason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type AdmissionReason struct {
	Reason string `json:"reason" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
}

type Offer struct {
	OfferUntil value.Date `json:"offerUntil" format:"date" maxLength:"10" doc:"Last day to re-register."`
}

type OfferResult struct {
	Intake      Intake         `json:"intake"`
	Application ApplicationRow `json:"application"`
}

type AdmitRequest struct {
	ApplicationIDs []value.ID `json:"applicationIds" minItems:"1" maxItems:"100" format:"uuid" maxLength:"36"`
	Confirmed      []value.ID `json:"confirmedIds,omitempty" maxItems:"100" format:"uuid" maxLength:"36" doc:"Applications the operator checked against the student that looks the same."`
}

type AdmittedRow struct {
	ApplicationID value.ID  `json:"applicationId" format:"uuid" maxLength:"36"`
	Number        int32     `json:"number" minimum:"1" maximum:"2147483647"`
	StudentID     *value.ID `json:"studentId,omitempty" format:"uuid" maxLength:"36"`
	Problem       string    `json:"problem,omitempty" maxLength:"40" pattern:"^[a-z-]*$" doc:"Why no student was made: invalid, possible-duplicate, student-quota-exceeded, nis-taken or guardian."`
	Message       string    `json:"message,omitempty" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$"`
}

type AdmittedResult struct {
	Intake Intake        `json:"intake"`
	Rows   []AdmittedRow `json:"rows" maxItems:"100"`
}

func (Handled) SchemaDescription() string           { return "Who did it and when." }
func (IntakeCounts) SchemaDescription() string      { return "Applications by where they stand today." }
func (Intake) SchemaDescription() string            { return "A wave with its seats and counts." }
func (SeatMove) SchemaDescription() string          { return "Free seats that changed track." }
func (SeatMoveRequest) SchemaDescription() string   { return "Free seats for another track." }
func (WaveForm) SchemaDescription() string          { return "The form of a wave." }
func (Intakes) SchemaDescription() string           { return "The unit's waves, newest first." }
func (IntakePlan) SchemaDescription() string        { return "A wave as the operator prepares it." }
func (ApplicantChild) SchemaDescription() string    { return "The child who registers." }
func (ApplicantGuardian) SchemaDescription() string { return "The guardian who registers the child." }
func (ApplicationForm) SchemaDescription() string   { return "The details of an application." }
func (NewApplication) SchemaDescription() string {
	return "A new application with the guardian's consent."
}
func (ApplicationRow) SchemaDescription() string   { return "One application in a list." }
func (ApplicationPage) SchemaDescription() string  { return "Applications by number." }
func (ApplicationEvent) SchemaDescription() string { return "One change of an application." }
func (Application) SchemaDescription() string      { return "One application with its history." }
func (SelectionRow) SchemaDescription() string     { return "The place of one application in a proposal." }
func (Selection) SchemaDescription() string        { return "A proposal to decide a wave, and its outcome." }
func (SelectionPlan) SchemaDescription() string    { return "What the operator decides before proposing." }
func (AdmissionReason) SchemaDescription() string  { return "Why." }
func (Offer) SchemaDescription() string            { return "The last day to re-register." }
func (OfferResult) SchemaDescription() string      { return "The wave and the reserve who got the seat." }
func (AdmitRequest) SchemaDescription() string     { return "Accepted applications to make students of." }
func (AdmittedRow) SchemaDescription() string      { return "What became of one application." }
func (AdmittedResult) SchemaDescription() string {
	return "What became of the applications, and the wave after it."
}

// people resolves the names and the caller of everyone a response mentions.
type staff struct {
	names map[value.ID]string
	me    value.ID
}

func (h Handler) staff(ctx context.Context, everyone ...*domain.Person) (staff, error) {
	me, err := h.service.School.Caller(ctx)
	if err != nil {
		return staff{}, err
	}
	seen := map[value.ID]bool{}
	ids := []value.ID{}
	for _, p := range everyone {
		if p != nil && p.Staff != (value.ID{}) && !seen[p.Staff] {
			seen[p.Staff] = true
			ids = append(ids, p.Staff)
		}
	}
	names, err := h.service.School.StaffNames(ctx, ids)
	return staff{names: names, me: me.Staff}, err
}

func (s staff) did(p domain.Person) Handled {
	family := p.Staff == (value.ID{})
	out := Handled{You: !family && p.Staff == s.me, Family: family, At: p.At}
	if name, ok := s.names[p.Staff]; ok {
		out.Name = &name
	}
	return out
}

func (s staff) maybe(p *domain.Person) *Handled {
	if p == nil {
		return nil
	}
	out := s.did(*p)
	return &out
}

func intakeBody(i domain.Intake, today value.Date, s staff) Intake {
	c := i.Counts
	moves := make([]SeatMove, len(i.Moves))
	for n, m := range i.Moves {
		moves[n] = SeatMove{Seats: m.Seats, Track: m.Track, Reason: m.Reason, By: s.did(m.By)}
		if m.From == i.ID {
			moves[n].Seats = -m.Seats
		}
	}
	return Intake{
		ID: i.ID, Name: i.Name, SchoolYearID: i.Year.ID, SchoolYearName: i.Year.Name, GradeLevelID: i.Year.Grade, GradeLevelName: i.Year.GradeName,
		OpensOn: i.OpensOn, EndsOn: i.EndsOn, Seats: i.Seats, FreeSeats: i.Free(), OwnPupils: i.Audience == domain.OwnPupils, Order: string(i.Order), Documents: i.Documents, Status: string(i.Status),
		WaveForm: waveForm(i), TakesApplicants: i.Accepts(today) == nil, WaitingSelection: i.WaitingSelection,
		Counts: IntakeCounts(c), Made: s.did(i.Made), Opened: s.maybe(i.Opened), Closed: s.maybe(i.Closed), SeatMoves: moves, Version: i.Version,
	}
}

func points(score *int32) *float64 {
	if score == nil {
		return nil
	}
	v := float64(*score) / 100
	return &v
}

func rowBody(a domain.Application, i domain.Intake, today value.Date) ApplicationRow {
	out := ApplicationRow{
		ID: a.ID, Number: a.Number, Name: a.Child.Name, Status: string(a.StatusOn(today)), Ready: a.Ready(i), DocumentsSeen: a.SeenOf(i.Documents), Score: points(a.Score),
		ReservePlace: a.ReservePlace, OfferUntil: a.OfferUntil, RegisteredAt: a.AppliedAt(), Online: a.Applied != nil, StudentID: a.Student, Unfinished: a.Open, Erased: a.Erased, Version: a.Version,
	}
	if !a.Child.BirthDate.IsZero() {
		out.BirthDate = &a.Child.BirthDate
	}
	return out
}

func childBody(c domain.Child) *ApplicantChild {
	return &ApplicantChild{Name: c.Name, Gender: c.Gender, BirthDate: c.BirthDate, BirthPlace: c.BirthPlace, NISN: c.NISN, PreviousSchool: c.From}
}

func guardianBody(g domain.Guardian) *ApplicantGuardian {
	return &ApplicantGuardian{Name: g.Name, Relationship: g.Relationship, Phone: g.Phone}
}

func (c ApplicantChild) domain() domain.Child {
	return domain.Child{Name: c.Name, Gender: c.Gender, BirthDate: c.BirthDate, BirthPlace: c.BirthPlace, NISN: c.NISN, From: c.PreviousSchool}
}

func (g ApplicantGuardian) domain() domain.Guardian {
	return domain.Guardian{Name: g.Name, Relationship: g.Relationship, Phone: g.Phone}
}

func applicationBody(a domain.Application, i domain.Intake, today value.Date, s staff) Application {
	out := Application{
		ApplicationRow: rowBody(a, i, today), IntakeID: a.Intake, Seen: a.Seen, ConsentAt: a.ConsentAt, Registered: s.did(a.Made), History: make([]ApplicationEvent, len(a.History)), Steps: progressBody(a, i, s),
		DecidedOn: a.DecidedOn, Agreements: agreementBodies(a.Agreed, s),
	}
	if !a.Erased {
		out.Child, out.Guardian = childBody(a.Child), guardianBody(a.Guardian)
	}
	for n, e := range a.History {
		out.History[n] = ApplicationEvent{From: string(e.From), To: string(e.To), By: s.did(e.By), Reason: e.Reason}
	}
	return out
}
