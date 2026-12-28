package http

import (
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/billing/internal/domain"
)

// PublishedPlan is what a school that is not a customer may know of a plan.
type PublishedPlan struct {
	Code                string `json:"code" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40"`
	Name                string `json:"name" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$"`
	Term                string `json:"term" enum:"pilot,semester,one_year,two_years"`
	RatePerStudentMonth int64  `json:"ratePerStudentMonth" minimum:"0" maximum:"100000000" doc:"Rupiah per active student and month."`
	TermMultiplierBP    int32  `json:"termMultiplierBp" minimum:"1" maximum:"100000" doc:"Basis points; 9000 is x0.9."`
	UnitFloorMonth      int64  `json:"unitFloorMonth" minimum:"0" maximum:"1000000000" doc:"Rupiah per unit and month at least."`
	OnboardingFee       int64  `json:"onboardingFee" minimum:"0" maximum:"1000000000" doc:"Rupiah, once."`
}

func (PublishedPlan) SchemaDescription() string { return "A plan with a public price." }

type PublishedPlans struct {
	Items []PublishedPlan `json:"items" maxItems:"50" nullable:"false"`
}

func (PublishedPlans) SchemaDescription() string { return "Plans with a public price, cheapest first." }

// SignupUnit is one school a request is about.
type SignupUnit struct {
	Name     string `json:"name" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Level    string `json:"level" enum:"tk,ra,sd,mi,smp,mts,sma,ma,smk,pesantren,mdt_ula,mdt_wustha,mdt_ulya,pkbm,lkp"`
	NPSN     string `json:"npsn,omitempty" maxLength:"8" pattern:"^([0-9A-Z]{8})?$" doc:"NPSN or NSM is required."`
	NSM      string `json:"nsm,omitempty" maxLength:"12" pattern:"^([0-9]{12})?$" doc:"NPSN or NSM is required."`
	Students int32  `json:"students" minimum:"1" maximum:"100000" doc:"About how many students."`
}

func (SignupUnit) SchemaDescription() string {
	return "A school in a request, as its sender describes it."
}

type SignupContactInput struct {
	Name  string `json:"name" minLength:"1" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$"`
	Role  string `json:"role" minLength:"1" maxLength:"100" pattern:"^[^\\x00-\\x1f]*$" doc:"The sender's position at the school."`
	Phone string `json:"phone" maxLength:"15" pattern:"^\\+62[1-9][0-9]{7,11}$"`
}

func (SignupContactInput) SchemaDescription() string {
	return "Who sends the request. The email address comes from the sign-in."
}

type SignupContact struct {
	SignupContactInput
	Email string `json:"email" format:"email" maxLength:"254"`
}

func (SignupContact) SchemaDescription() string { return "Who sent the request." }

// SignupRequest is the whole form; sending it again replaces it.
type SignupRequest struct {
	SignupID       *value.ID          `json:"signupId,omitempty" format:"uuid" maxLength:"36" doc:"Required with a nonzero version to edit the request read."`
	Version        int32              `json:"version,omitempty" minimum:"0" maximum:"2147483647" doc:"The version being changed; leave out for a new request."`
	FoundationName string             `json:"foundationName" minLength:"1" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	PlanCode       string             `json:"planCode" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40"`
	Modules        []string           `json:"modules" minItems:"1" maxItems:"12" uniqueItems:"true" nullable:"false" enum:"academic,attendance,grading,learning,exam,finance,communication,affairs,administration,library,admission,quality"`
	Note           string             `json:"note,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Contact        SignupContactInput `json:"contact"`
	Units          []SignupUnit       `json:"units" minItems:"1" maxItems:"10" nullable:"false"`
}

func (SignupRequest) SchemaDescription() string { return "A school or foundation that wants to join." }

type Signup struct {
	ID             value.ID       `json:"id" format:"uuid" maxLength:"36"`
	State          string         `json:"state" enum:"submitted,accepted,declined,cancelled"`
	FoundationName string         `json:"foundationName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	PlanCode       string         `json:"planCode" pattern:"^[a-z0-9_]{2,40}$" maxLength:"40"`
	Modules        []string       `json:"modules" maxItems:"12" nullable:"false" enum:"academic,attendance,grading,learning,exam,finance,communication,affairs,administration,library,admission,quality"`
	Note           string         `json:"note,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	Contact        *SignupContact `json:"contact,omitempty" doc:"Gone once the request was declined or cancelled."`
	Units          []SignupUnit   `json:"units" maxItems:"10" nullable:"false"`
	FoundationID   *value.ID      `json:"foundationId,omitempty" format:"uuid" maxLength:"36" nullable:"false" doc:"The foundation it was accepted for."`
	DeclineReason  string         `json:"declineReason,omitempty" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$"`
	DecidedAt      *time.Time     `json:"decidedAt,omitempty" format:"date-time" maxLength:"35" nullable:"false"`
	SubmittedAt    time.Time      `json:"submittedAt" format:"date-time" maxLength:"35"`
	Version        int32          `json:"version" minimum:"1" maximum:"2147483647"`
}

func (Signup) SchemaDescription() string { return "A request to join and what became of it." }

type SignupPage struct {
	Items      []Signup `json:"items" maxItems:"200" nullable:"false"`
	NextCursor *string  `json:"nextCursor,omitempty" maxLength:"200" nullable:"false" pattern:"^[A-Za-z0-9_-]+$"`
}

func (SignupPage) SchemaDescription() string {
	return "Requests to join: those that wait for an answer oldest first, any other list newest first."
}

type AcceptSignup struct {
	FoundationID value.ID `json:"foundationId" format:"uuid" maxLength:"36"`
}

func (AcceptSignup) SchemaDescription() string { return "The foundation the request belongs to." }

type DeclineSignup struct {
	Reason string `json:"reason" minLength:"10" maxLength:"500" pattern:"^[^\\x00-\\x09\\x0b-\\x1f]*$" doc:"The sender reads it."`
}

func (DeclineSignup) SchemaDescription() string { return "Why the request is declined." }

func (r SignupRequest) content() domain.SignupContent {
	c := domain.SignupContent{
		FoundationName: r.FoundationName, PlanCode: r.PlanCode, Modules: r.Modules, Note: r.Note,
		Contact: domain.SignupContact{Name: r.Contact.Name, Role: r.Contact.Role, Phone: r.Contact.Phone},
	}
	for _, u := range r.Units {
		c.Units = append(c.Units, domain.SignupUnit(u))
	}
	return c
}

func signupBody(s domain.Signup) Signup {
	out := Signup{
		ID: s.ID, State: s.State, FoundationName: s.FoundationName, PlanCode: s.PlanCode, Modules: s.Modules, Note: s.Note, Units: []SignupUnit{},
		FoundationID: s.FoundationID, DeclineReason: s.DeclineReason, DecidedAt: s.DecidedAt, SubmittedAt: s.SubmittedAt, Version: s.Version,
	}
	if c := s.Contact; c.Name != "" {
		out.Contact = &SignupContact{SignupContactInput: SignupContactInput{Name: c.Name, Role: c.Role, Phone: c.Phone}, Email: c.Email}
	}
	for _, u := range s.Units {
		out.Units = append(out.Units, SignupUnit(u))
	}
	return out
}
