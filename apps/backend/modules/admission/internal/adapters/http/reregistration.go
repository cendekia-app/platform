package http

import (
	"context"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

type FormStatement struct {
	Title string `json:"title" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Text  string `json:"text" minLength:"1" maxLength:"3000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$"`
}

// GivenAgreement is one statement a guardian agreed to.
type GivenAgreement struct {
	Statement int32   `json:"statement" minimum:"1" maximum:"8" doc:"Its place in the form of the wave."`
	Name      string  `json:"name" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"The guardian who agreed."`
	By        Handled `json:"by" doc:"Who noted it. family is true when the guardian agreed online."`
}

type OwnStatement struct {
	Number int32 `json:"number" minimum:"1" maximum:"8"`
	FormStatement
	AgreedAt *time.Time `json:"agreedAt,omitempty" format:"date-time"`
}

// OwnLaterPart is what the family still does once the child has the seat.
type OwnLaterPart struct {
	Sections   []FormSection  `json:"sections" maxItems:"20"`
	Missing    []string       `json:"missing" maxItems:"400" maxLength:"80" pattern:"^[a-z_]+\\.[a-z0-9_]+$" doc:"Required questions without an answer, as part.field."`
	Statements []OwnStatement `json:"statements" maxItems:"8"`
}

type StatementChoice struct {
	Statements []int32 `json:"statements" minItems:"1" maxItems:"8" minimum:"1" maximum:"8" doc:"The statements the guardian agrees to."`
}

type DeskReRegistration struct {
	DocumentsSeen []string `json:"documentsSeen" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Of the papers asked once the child has the seat, those the office saw."`
	Statements    []int32  `json:"statements" maxItems:"8" minimum:"1" maximum:"8" doc:"The statements the guardian agreed to now. An agreement stays."`
	AgreedBy      string   `json:"agreedBy,omitempty" maxLength:"150" pattern:"^[^\\x00-\\x1f]*$" doc:"The guardian who agreed. Needed with statements."`
}

func (FormStatement) SchemaDescription() string   { return "A text a guardian agrees to." }
func (GivenAgreement) SchemaDescription() string  { return "One statement a guardian agreed to." }
func (OwnStatement) SchemaDescription() string    { return "One statement as the family sees it." }
func (OwnLaterPart) SchemaDescription() string    { return "What a family with a seat still does." }
func (StatementChoice) SchemaDescription() string { return "Statements to agree to." }
func (DeskReRegistration) SchemaDescription() string {
	return "What the office notes when a family with a seat comes to the counter."
}

type (
	reRegisterInput struct {
		ApplicationPath
		IfMatch
		Body DeskReRegistration
	}
	agreeInput struct {
		Code
		Body StatementChoice
	}
)

func (h Handler) reRegistrationContracts(c app.Contracts) {
	app.Handle[reRegisterInput, result[Application]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "recordReRegistration", Method: "PUT", Path: "/applications/{applicationId}/re-registration", Summary: "Note the later papers and statements at the counter", RequestBody: body("The papers seen, and what the guardian agreed to."),
		Description: "For a child that has the seat and is not a pupil yet." + always + changed + ", application-state.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *reRegisterInput) (*result[Application], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		a, i, err := h.service.ReRegister(ctx, in.ID, version(in.Match), application.Desk{Papers: in.Body.DocumentsSeen, Statements: in.Body.Statements, AgreedBy: in.Body.AgreedBy})
		return h.application(ctx, a, i, err)
	})
	public(c, h, "admission.own_application.respond", h.limits.codes, huma.Operation{
		OperationID: "agreeOwnStatements", Security: withCode, Method: "PUT", Path: "/own-application/statements", Summary: "Agree to statements of the school", RequestBody: body("The statements."),
		Description: "Once the child has the seat. An agreement stays, with the text and the time." + family + "own-application-not-found, application-state.", Errors: []int{409},
	}, func(ctx context.Context, in *agreeInput) (OwnApplication, error) {
		return h.own(h.families.AgreeTo(ctx, in.Code.Code, in.Body.Statements))
	})
}

func agreementBodies(rows []domain.Agreement, s staff) []GivenAgreement {
	out := make([]GivenAgreement, len(rows))
	for n, x := range rows {
		out[n] = GivenAgreement{Statement: x.Statement, Name: x.Name, By: s.did(x.By)}
	}
	return out
}

func (h Handler) laterPart(o application.Own) *OwnLaterPart {
	asked := h.families.AskedLater(o)
	out := OwnLaterPart{Sections: sectionBodies(asked, o.Answers, nil), Missing: domain.Missing(asked, o.Answers), Statements: make([]OwnStatement, len(o.Intake.Form.Statements))}
	for n, s := range o.Intake.Form.Statements {
		out.Statements[n] = OwnStatement{Number: int32(n) + 1, FormStatement: FormStatement(s)} //nolint:gosec // at most eight
		if i := slices.IndexFunc(o.Application.Agreed, func(x domain.Agreement) bool { return x.Statement == out.Statements[n].Number }); i >= 0 {
			out.Statements[n].AgreedAt = &o.Application.Agreed[i].By.At
		}
	}
	return &out
}
