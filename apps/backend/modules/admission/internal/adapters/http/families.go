package http

import (
	"context"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// OpenWave is a wave a family can apply for.
type OpenWave struct {
	ID             value.ID   `json:"id" format:"uuid" maxLength:"36"`
	Name           string     `json:"name" maxLength:"80" pattern:"^[^\\x00-\\x1f]*$"`
	SchoolYear     string     `json:"schoolYear" maxLength:"9" pattern:"^[0-9]{4}/[0-9]{4}$"`
	GradeLevel     string     `json:"gradeLevel" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	EndsOn         value.Date `json:"endsOn" format:"date" maxLength:"10"`
	Track          string     `json:"track,omitempty" maxLength:"60" pattern:"^[^\\x00-\\x1f]*$"`
	Language       string     `json:"language" enum:"id,en" maxLength:"2" doc:"Of the questions."`
	Information    string     `json:"information,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"What the school tells families."`
	OwnPapers      []string   `json:"ownPapers" maxItems:"5" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Names of own_a, own_b and so on."`
	Documents      []string   `json:"documents" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Documents the school asks for."`
	LaterDocuments []string   `json:"laterDocuments" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Documents the school asks for once the child has the seat."`
	Steps          []string   `json:"steps" maxItems:"7" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16" doc:"What a child goes through before the decision."`
}

type AdmissionPage struct {
	SchoolName string     `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Waves      []OpenWave `json:"waves" maxItems:"200"`
}

type OwnDetails struct {
	Child    ApplicantChild    `json:"child"`
	Guardian ApplicantGuardian `json:"guardian"`
}

type NewSubmission struct {
	OwnDetails
	IntakeID value.ID `json:"intakeId" format:"uuid" maxLength:"36"`
	Consent  bool     `json:"consent" doc:"The guardian agrees that the school uses these details for admission."`
}

type ApplicationReceipt struct {
	Code string `json:"code" maxLength:"19" pattern:"^[0-9A-Z]{4}(-[0-9A-Z]{4}){3}$" doc:"The only key to this application. Shown once."`
}

// OwnApplication is what the holder of a code sees.
type OwnApplication struct {
	SchoolName   string            `json:"schoolName" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
	Wave         OpenWave          `json:"wave"`
	State        string            `json:"state" maxLength:"10" enum:"draft,waiting,returned,refused,registered,offered,reserve,accepted,enrolled,declined,withdrawn,expired" doc:"draft: the family has not sent the form yet. waiting: the office has not looked yet. returned: the family has to correct the form. From registered on it is the state of the application."`
	Reason       string            `json:"reason,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"What the school wrote."`
	OfferUntil   *value.Date       `json:"offerUntil,omitempty" format:"date" maxLength:"10" doc:"Last day to take the seat."`
	ReservePlace *int32            `json:"reservePlace,omitempty" minimum:"1" maximum:"100000"`
	SentAt       time.Time         `json:"sentAt" format:"date-time"`
	DecidedOn    *value.Date       `json:"decidedOn,omitempty" format:"date" maxLength:"10" doc:"The day of the letter."`
	Later        *OwnLaterPart     `json:"later,omitempty" doc:"What is asked once the child has the seat, until the school makes the child a pupil."`
	Number       *int32            `json:"number,omitempty" minimum:"1" maximum:"2147483647" doc:"The registration number, once the office took the form in."`
	Steps        []OwnStep         `json:"steps" maxItems:"7" doc:"What the child goes through before the decision."`
	Child        ApplicantChild    `json:"child"`
	Guardian     ApplicantGuardian `json:"guardian"`
	Sections     []FormSection     `json:"sections" maxItems:"20" doc:"What the school asks beside the child and the guardian, with what the family wrote."`
	Missing      []string          `json:"missing" maxItems:"400" maxLength:"80" pattern:"^[a-z_]+\\.[a-z0-9_]+$" doc:"Required questions without an answer, as part.field."`
	Photos       []string          `json:"photos" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"Documents with a photo. The photos themselves are not sent back."`
}

type PhotoUpload struct {
	Data []byte `json:"data" minLength:"4" maxLength:"2796204" format:"byte" contentEncoding:"base64" doc:"A JPEG or PNG of at most 2 MB, in base64."`
}

type OwnAnswer struct {
	Answer string `json:"answer" enum:"accept,withdraw" maxLength:"8" doc:"accept takes the offered seat. withdraw ends the application."`
}

func (OpenWave) SchemaDescription() string           { return "A wave as families see it." }
func (AdmissionPage) SchemaDescription() string      { return "A school's public page with its open waves." }
func (OwnDetails) SchemaDescription() string         { return "The form as the family fills it in." }
func (NewSubmission) SchemaDescription() string      { return "The form of a family for one wave." }
func (ApplicationReceipt) SchemaDescription() string { return "The code to follow the application." }
func (OwnApplication) SchemaDescription() string     { return "The family's own application." }
func (PhotoUpload) SchemaDescription() string        { return "One photo." }
func (OwnAnswer) SchemaDescription() string          { return "The family's answer." }

type (
	PageAddress struct {
		Address string `path:"address" minLength:"1" maxLength:"40" pattern:"^[a-z0-9-]+$" doc:"The last part of the page's web address."`
	}
	Code struct {
		Code string `header:"X-Application-Code" required:"true" minLength:"1" maxLength:"40" pattern:"^[0-9A-Za-z -]+$" doc:"The code of the application. A wrong code answers 404."`
	}
	OwnDocument struct {
		Document string `path:"document" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20" doc:"The document on the photo."`
	}
	sendInput struct {
		PageAddress
		Key
		Body NewSubmission
	}
	correctInput struct {
		Code
		Body OwnDetails
	}
	putPhotoInput struct {
		Code
		OwnDocument
		Body PhotoUpload
	}
	removePhotoInput struct {
		Code
		OwnDocument
	}
	ownAnswersInput struct {
		Code
		PartPath
		Body PartAnswers
	}
	answerInput struct {
		Code
		Body OwnAnswer
	}
)

// limits slow down guessing and floods (0039/BR-003). Families on one mobile network share an address, so there is room
// for several of them.
type limits struct{ forms, codes *server.RollingLimit }

func newLimits() limits {
	return limits{forms: server.NewRollingLimit(10, 10*time.Minute), codes: server.NewRollingLimit(60, time.Minute)}
}

const (
	maxPhotoBody = 3 << 20
	tooMany      = "Terlalu banyak permintaan. Coba lagi sebentar."
	family       = " Public. Problems: rate-limited, admission-unavailable, "
)

// applicationCode is the security scheme of the operations that need no account, only the code of one application.
const applicationCode = "applicationCode"

func declareApplicationCode(api huma.API) {
	components := api.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes[applicationCode] = &huma.SecurityScheme{
		Type: "apiKey", In: "header", Name: "X-Application-Code",
		Description: "The code a family got after sending its form. It opens that one application.",
	}
}

var (
	withCode   = []map[string][]string{{applicationCode: {}}}
	withNobody = []map[string][]string{{}} // OpenAPI's way to say that anybody may call it
)

// public registers an operation for people without an account. It runs only while the caller's address is under limit.
func public[I, O any](c app.Contracts, h Handler, permission string, limit *server.RollingLimit, op huma.Operation, fn func(context.Context, *I) (O, error)) {
	op.Metadata = map[string]any{app.Public: true}
	app.Handle(c, "global", permission, op, func(ctx context.Context, in *I) (*result[O], error) {
		if h.families == nil {
			return nil, errNoDatabase
		}
		wait := limit.Take(h.service.Clock.Now(), server.PeerKey(server.ClientIP(ctx).String()))
		if retry := server.RetryAfter(wait); retry != "" {
			return nil, huma.ErrorWithHeaders(fault(429, "rate-limited", tooMany), map[string][]string{"Retry-After": {retry}})
		}
		out, err := fn(ctx, in)
		if err != nil {
			return nil, problem(err)
		}
		return private(out), nil
	})
}

func (h Handler) familyContracts(c app.Contracts) {
	declareApplicationCode(c.Global)
	public(c, h, "admission.portal.read", h.limits.codes, huma.Operation{
		OperationID: "getAdmissionPage", Security: withNobody, Method: "GET", Path: "/pages/{address}", Summary: "Read a school's public page", Description: "The open waves of a school." + family + "page-not-found.",
	}, h.page)
	public(c, h, "admission.own_application.create", h.limits.forms, huma.Operation{
		OperationID: "submitApplication", Security: withNobody, Method: "POST", Path: "/pages/{address}/submissions", Summary: "Start a family's form", DefaultStatus: 201, RequestBody: body("The wave, the child, the guardian and their consent."),
		Description: "Saves the first step as a draft and returns the code to go on with it. The school sees the form once it is sent. The answer never says whether the child is known. The same request again returns a new code for the same form." + family + "page-not-found, online-closed.", Errors: []int{409},
	}, h.send)
	public(c, h, "admission.own_application.read", h.limits.codes, huma.Operation{
		OperationID: "getOwnApplication", Security: withCode, Method: "GET", Path: "/own-application", Summary: "Follow an application", Description: "Where the application of a code stands." + family + "own-application-not-found.",
	}, func(ctx context.Context, in *Code) (OwnApplication, error) {
		return h.own(h.families.Read(ctx, in.Code))
	})
	public(c, h, "admission.own_application.update", h.limits.codes, huma.Operation{
		OperationID: "updateOwnApplication", Security: withCode, Method: "PUT", Path: "/own-application", Summary: "Correct a form", RequestBody: body("The whole form."),
		Description: "Until the office decides." + family + "own-application-not-found, submission-state.", Errors: []int{409},
	}, func(ctx context.Context, in *correctInput) (OwnApplication, error) {
		return h.own(h.families.Correct(ctx, in.Code.Code, application.OwnForm{Child: in.Body.Child.domain(), Guardian: in.Body.Guardian.domain()}))
	})
	public(c, h, "admission.own_application.update", h.limits.codes, huma.Operation{
		OperationID: "saveOwnAnswers", Security: withCode, Method: "PUT", Path: "/own-application/answers/{part}", Summary: "Save one step of the form", RequestBody: body("The answers of the part."),
		Description: "Until the office decides, and the later part once the child has the seat. A step may stay incomplete until the form is sent. A part about health or income needs the guardian's agreement." + family + "own-application-not-found, submission-state, answers-missing.", Errors: []int{409},
	}, func(ctx context.Context, in *ownAnswersInput) (OwnApplication, error) {
		return h.own(h.families.SaveAnswers(ctx, in.Code.Code, in.Body.domain(in.Part)))
	})
	public(c, h, "admission.own_application.update", h.limits.codes, huma.Operation{
		OperationID: "sendOwnApplication", Security: withCode, Method: "POST", Path: "/own-application/send", Summary: "Send the form to the school",
		Description: "The first time while the wave takes applications, and again after the school sent it back." + family + "own-application-not-found, submission-state, online-closed, answers-missing.", Errors: []int{409},
	}, func(ctx context.Context, in *Code) (OwnApplication, error) {
		return h.own(h.families.Hand(ctx, in.Code))
	})
	public(c, h, "admission.evidence.create", h.limits.codes, huma.Operation{
		OperationID: "putOwnDocument", Security: withCode, Method: "PUT", Path: "/own-application/documents/{document}", Summary: "Add or replace a photo", RequestBody: body("The photo."), MaxBodyBytes: maxPhotoBody,
		Description: "One photo per document the wave asks for now." + family + "own-application-not-found, submission-state, photo-invalid.", Errors: []int{409, 413},
	}, func(ctx context.Context, in *putPhotoInput) (OwnApplication, error) {
		return h.own(h.families.PutPhoto(ctx, in.Code.Code, in.Document, in.Body.Data))
	})
	public(c, h, "admission.evidence.create", h.limits.codes, huma.Operation{
		OperationID: "removeOwnDocument", Security: withCode, Method: "DELETE", Path: "/own-application/documents/{document}", Summary: "Remove a photo", DefaultStatus: 200,
		Description: "Until the office decides." + family + "own-application-not-found, submission-state.", Errors: []int{409},
	}, func(ctx context.Context, in *removePhotoInput) (OwnApplication, error) {
		return h.own(h.families.RemovePhoto(ctx, in.Code.Code, in.Document))
	})
	public(c, h, "admission.own_application.respond", h.limits.codes, huma.Operation{
		OperationID: "answerOwnOffer", Security: withCode, Method: "POST", Path: "/own-application/answer", Summary: "Take the seat or withdraw", RequestBody: body("The answer."),
		Description: "The seat can be taken until the last day of the offer." + family + "own-application-not-found, submission-state, application-state, offer-expired.", Errors: []int{409},
	}, func(ctx context.Context, in *answerInput) (OwnApplication, error) {
		return h.own(h.families.Answer(ctx, in.Code.Code, in.Body.Answer == "accept"))
	})
}

func openWave(i domain.Intake) OpenWave {
	return OpenWave{ID: i.ID, Name: i.Name, SchoolYear: i.Year.Name, GradeLevel: i.Year.GradeName, EndsOn: i.EndsOn, Documents: i.Documents,
		Track: i.Track, Language: i.Language, Information: i.Information, OwnPapers: ownPapers(i), LaterDocuments: domain.Unique(i.LaterDocuments), Steps: stepNames(i.Steps)}
}

func (h Handler) page(ctx context.Context, in *PageAddress) (AdmissionPage, error) {
	portal, waves, err := h.families.Page(ctx, in.Address)
	out := AdmissionPage{SchoolName: portal.UnitName, Waves: make([]OpenWave, len(waves))}
	for n, i := range waves {
		out.Waves[n] = openWave(i)
	}
	return out, err //nolint:wrapcheck // public turns it into a problem
}

func (h Handler) send(ctx context.Context, in *sendInput) (ApplicationReceipt, error) {
	form := application.OwnForm{Child: in.Body.Child.domain(), Guardian: in.Body.Guardian.domain(), Consent: in.Body.Consent}
	code, _, err := h.families.Send(ctx, in.Address, in.Body.IntakeID, form, in.Key.Key)
	return ApplicationReceipt{Code: code}, err //nolint:wrapcheck // public turns it into a problem
}

func (h Handler) own(o application.Own, err error) (OwnApplication, error) {
	if err != nil {
		return OwnApplication{}, err
	}
	s := o.Submission
	out := OwnApplication{
		SchoolName: o.Portal.UnitName, Wave: openWave(o.Intake), State: string(s.State), Reason: s.Reason, SentAt: s.SentAt,
		Child: *childBody(s.Child), Guardian: *guardianBody(s.Guardian), Photos: s.Photos,
	}
	asked := h.families.Asked(o)
	out.Sections, out.Missing = sectionBodies(asked, o.Answers, nil), domain.Missing(asked, o.Answers)
	out.Steps = ownSteps(o, h.service.Clock.Now())
	if a := o.Application; a != nil {
		out.State, out.OfferUntil, out.ReservePlace = string(a.StatusOn(h.today())), a.OfferUntil, a.ReservePlace
		out.Number, out.DecidedOn = &a.Number, a.DecidedOn
		if a.ReRegisters() == nil { // it has the seat
			out.Later = h.laterPart(o)
		}
	}
	return out, nil
}
