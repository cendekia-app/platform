package http

import (
	"context"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/admission/internal/domain"
)

// AskedField is one question of the catalogue in a wave.
type AskedField struct {
	Part     string `json:"part" maxLength:"30" pattern:"^[a-z_]+$"`
	Field    string `json:"field" maxLength:"40" pattern:"^[a-z0-9_]+$"`
	Later    bool   `json:"later,omitempty" doc:"Asked once the family has a seat instead of at registration."`
	Required bool   `json:"required,omitempty"`
}

// SchoolQuestion is one the school wrote itself.
type SchoolQuestion struct {
	Kind     string   `json:"kind" enum:"line,text,number,date,choice" maxLength:"6"`
	Label    string   `json:"label" minLength:"1" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$"`
	Choices  []string `json:"choices,omitempty" maxItems:"30" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"At least two for a choice."`
	Later    bool     `json:"later,omitempty"`
	Required bool     `json:"required,omitempty"`
}

type FormPlan struct {
	Asks       []AskedField     `json:"asks" maxItems:"200"`
	Questions  []SchoolQuestion `json:"questions" maxItems:"20"`
	OwnPapers  []string         `json:"ownPapers" maxItems:"5" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Papers the school names itself. A wave asks for them as own_a, own_b and so on."`
	Statements []FormStatement  `json:"statements,omitempty" maxItems:"8" doc:"What the guardian agrees to when the child takes the seat. The first one is statement 1."`
}

type FormOption struct {
	Key     string `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$" doc:"What to send."`
	Label   string `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN string `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
}

type FormField struct {
	Key      string       `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$"`
	Kind     string       `json:"kind" enum:"line,text,number,date,choice,digits,phone" maxLength:"6"`
	Label    string       `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN  string       `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
	Choices  []FormOption `json:"choices" maxItems:"40" doc:"Empty for other kinds."`
	Min      int32        `json:"min" minimum:"0" maximum:"100000" doc:"Lowest number, or fewest digits."`
	Max      int32        `json:"max" minimum:"0" maximum:"100000" doc:"Highest number, or the longest text or digits. 0 where it does not apply."`
	Later    bool         `json:"later" doc:"Asked once the family has a seat."`
	Required bool         `json:"required"`
}

type FormAnswer struct {
	Key   string `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$"`
	Value string `json:"value" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"A choice by its key, a date as YYYY-MM-DD."`
}

type FormSection struct {
	Key            string       `json:"key" maxLength:"30" pattern:"^[a-z_]+$"`
	Label          string       `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN        string       `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
	Sensitive      bool         `json:"sensitive" doc:"Health, income, document numbers or arrival. The office opens it with a permission of its own."`
	NeedsAgreement bool         `json:"needsAgreement" doc:"The guardian agrees to the use of this part before it is kept."`
	Agreed         bool         `json:"agreed"`
	Hidden         bool         `json:"hidden" doc:"The answers were left out of this response."`
	Fields         []FormField  `json:"fields" maxItems:"60"`
	Answers        []FormAnswer `json:"answers" maxItems:"60"`
}

// FormAnswers is the whole form of one child.
type FormAnswers struct {
	Sections []FormSection `json:"sections" maxItems:"20"`
	Missing  []string      `json:"missing" maxItems:"400" maxLength:"80" pattern:"^[a-z_]+\\.[a-z0-9_]+$" doc:"Required questions without an answer, of those asked now, as part.field."`
	Version  int32         `json:"version" minimum:"1" maximum:"2147483647" doc:"Of the application or the online form."`
}

type PartAnswers struct {
	Answers []FormAnswer `json:"answers" maxItems:"60" doc:"Every answer of the part. A question left out becomes empty."`
	Agreed  bool         `json:"agreed,omitempty" doc:"The guardian agrees to the use of a part about health or income."`
}

type FormPreset struct {
	Key            string   `json:"key" enum:"preschool,primary,lower_secondary,upper_secondary,vocational,boarding,diniyah,non_formal,inclusive,international" maxLength:"15"`
	Suggested      bool     `json:"suggested" doc:"The usual form for the level of this school."`
	Form           FormPlan `json:"form"`
	Documents      []string `json:"documents" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	LaterDocuments []string `json:"laterDocuments" maxItems:"22" enum:"birth_certificate,family_card,guardian_identity,report_card,graduation_letter,photo,diploma,transfer_letter,achievement,aid_card,immunisation,health_letter,expert_letter,conduct_letter,baptism,passport,stay_permit,own_a,own_b,own_c,own_d,own_e" maxLength:"20"`
	Steps          []string `json:"steps" maxItems:"7" enum:"observation,written_test,child_interview,parent_interview,quran,health,placement" maxLength:"16"`
	Language       string   `json:"language" enum:"id,en" maxLength:"2" doc:"Of the pages and sheets for families."`
}

type FormCatalogue struct {
	Parts   []FormSection `json:"parts" maxItems:"20" doc:"Every question a wave may ask, in the order of the form."`
	Presets []FormPreset  `json:"presets" maxItems:"20" doc:"The usual forms per kind of school."`
	// Untested tells the form which grade levels take no test and no mark (FR-015).
	Untested string `json:"untested" enum:"none,first,all" maxLength:"5" doc:"Grade levels without a test or marks: none, the first one, or all."`
}

func (AskedField) SchemaDescription() string     { return "A question of the catalogue in a wave." }
func (SchoolQuestion) SchemaDescription() string { return "A question the school wrote itself." }
func (FormPlan) SchemaDescription() string {
	return "What a wave asks beside the child and the guardian."
}
func (FormOption) SchemaDescription() string    { return "One answer to pick." }
func (FormField) SchemaDescription() string     { return "One question." }
func (FormAnswer) SchemaDescription() string    { return "What was filled in for one question." }
func (FormSection) SchemaDescription() string   { return "One part of a form with its answers." }
func (FormAnswers) SchemaDescription() string   { return "What a family wrote." }
func (PartAnswers) SchemaDescription() string   { return "The answers of one part." }
func (FormPreset) SchemaDescription() string    { return "The usual form of a kind of school." }
func (FormCatalogue) SchemaDescription() string { return "What a wave may ask." }

type (
	catalogueInput struct{}
	// PartPath names one part of a form.
	PartPath struct {
		Part string `path:"part" minLength:"1" maxLength:"30" pattern:"^[a-z_]+$" doc:"Part of the form."`
	}
	// AnswersOf is exported because Huma skips the fields of an embedded type that is not.
	AnswersOf struct {
		Sensitive bool `query:"sensitive" doc:"Also the parts about health, income, document numbers and arrival. Needs people.sensitive_biodata.read and is audited apart."`
	}
	applicationAnswersInput struct {
		ApplicationPath
		AnswersOf
	}
	submissionAnswersInput struct {
		SubmissionPath
		AnswersOf
	}
	saveAnswersInput struct {
		ApplicationPath
		PartPath
		IfMatch
		Body PartAnswers
	}
)

func (h Handler) answerContracts(c app.Contracts) {
	app.Handle[catalogueInput, result[FormCatalogue]](c, "unit", "admission.intake.read", huma.Operation{
		OperationID: "getFormCatalogue", Method: "GET", Path: "/form-catalogue", Summary: "Read what a wave may ask", Description: "Every question, and the usual forms per kind of school." + always + ".", Errors: []int{409},
	}, h.formCatalogue)
	app.Handle[applicationAnswersInput, result[FormAnswers]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "getApplicationAnswers", Method: "GET", Path: "/applications/{applicationId}/answers", Summary: "Read the form of an application", Description: "What the family wrote and what is missing. The read is audited." + always + ", sensitive-answers.", Errors: []int{409},
	}, func(ctx context.Context, in *applicationAnswersInput) (*result[FormAnswers], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		return givenBody(h.service.ApplicationAnswers(ctx, in.ID, in.Sensitive))
	})
	app.Handle[submissionAnswersInput, result[FormAnswers]](c, "unit", "admission.application.read", huma.Operation{
		OperationID: "getSubmissionAnswers", Method: "GET", Path: "/submissions/{submissionId}/answers", Summary: "Read the answers of an online form", Description: "Before the office takes it in. The read is audited." + always + ", sensitive-answers.", Errors: []int{409},
	}, func(ctx context.Context, in *submissionAnswersInput) (*result[FormAnswers], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		return givenBody(h.service.SubmissionAnswers(ctx, in.ID, in.Sensitive))
	})
	app.Handle[saveAnswersInput, result[FormAnswers]](c, "unit", "admission.application.review", huma.Operation{
		OperationID: "saveApplicationAnswers", Method: "PUT", Path: "/applications/{applicationId}/answers/{part}", Summary: "Write one part of a form at the counter", RequestBody: body("The answers of the part."),
		Description: "The part may stay incomplete. If-Match is the version of the application." + always + changed + ", application-state, sensitive-answers.", Errors: []int{409, 412, 428},
	}, func(ctx context.Context, in *saveAnswersInput) (*result[FormAnswers], error) {
		if h.service == nil {
			return nil, errNoDatabase
		}
		return givenBody(h.service.SaveApplicationAnswers(ctx, in.ID, version(in.Match), in.Body.domain(in.Part)))
	})
}

func (p PartAnswers) domain(part string) application.PartAnswers {
	out := application.PartAnswers{Part: part, Agreed: p.Agreed, Values: make(map[string]string, len(p.Answers))}
	for _, a := range p.Answers {
		out.Values[a.Key] = a.Value
	}
	return out
}

func (p *FormPlan) domain() domain.Form {
	if p == nil {
		return domain.Form{}
	}
	out := domain.Form{OwnPapers: p.OwnPapers, Asks: make([]domain.Ask, len(p.Asks)), Questions: make([]domain.Question, len(p.Questions))}
	for _, s := range p.Statements {
		out.Statements = append(out.Statements, domain.Statement(s))
	}
	for n, a := range p.Asks {
		out.Asks[n] = domain.Ask(a)
	}
	for n, q := range p.Questions {
		out.Questions[n] = domain.Question{Kind: form.Kind(q.Kind), Label: q.Label, Choices: q.Choices, Later: q.Later, Required: q.Required}
	}
	return out
}

func formBody(f domain.Form) FormPlan {
	out := FormPlan{OwnPapers: append([]string{}, f.OwnPapers...), Asks: make([]AskedField, len(f.Asks)), Questions: make([]SchoolQuestion, len(f.Questions))}
	for n, a := range f.Asks {
		out.Asks[n] = AskedField(a)
	}
	for _, s := range f.Statements {
		out.Statements = append(out.Statements, FormStatement(s))
	}
	for n, q := range f.Questions {
		out.Questions[n] = SchoolQuestion{Kind: string(q.Kind), Label: q.Label, Choices: q.Choices, Later: q.Later, Required: q.Required}
	}
	return out
}

func waveForm(i domain.Intake) WaveForm {
	plan := formBody(i.Form)
	return WaveForm{Track: i.Track, Form: &plan, LaterDocuments: i.LaterDocuments, Language: i.Language, Information: i.Information, Steps: stepBodies(i.Steps)}
}

func ownPapers(i domain.Intake) []string { return append([]string{}, i.Form.OwnPapers...) }

// sectionBodies writes the sections with their answers and names the hidden ones.
func sectionBodies(sections []domain.Section, answers []domain.Answers, hidden []string) []FormSection {
	given := make(map[string]domain.Answers, len(answers))
	for _, a := range answers {
		given[a.Part] = a
	}
	out := make([]FormSection, len(sections))
	for n, s := range sections {
		a := given[s.Key]
		b := FormSection{Key: s.Key, Label: s.Label, LabelEN: s.LabelEN, Sensitive: s.Sensitive, NeedsAgreement: s.NeedsAgreement(), Agreed: a.Agreed != nil, Hidden: slices.Contains(hidden, s.Key),
			Fields: make([]FormField, len(s.Fields)), Answers: []FormAnswer{}}
		for i, f := range s.Fields {
			//nolint:gosec // The catalogue is code and its bounds are small.
			b.Fields[i] = FormField{Key: f.Key, Kind: string(f.Kind), Label: f.Label, LabelEN: f.LabelEN, Choices: make([]FormOption, len(f.Choices)), Min: int32(f.Min), Max: int32(f.Max), Later: s.Later[f.Key], Required: s.Required[f.Key]}
			for k, c := range f.Choices {
				b.Fields[i].Choices[k] = FormOption(c)
			}
			if v := a.Values[f.Key]; v != "" && !b.Hidden {
				b.Answers = append(b.Answers, FormAnswer{Key: f.Key, Value: v})
			}
		}
		out[n] = b
	}
	return out
}

func givenBody(g application.Given, err error) (*result[FormAnswers], error) {
	if err != nil {
		return nil, problem(err)
	}
	return private(FormAnswers{Sections: sectionBodies(g.Sections, g.Answers, g.Hidden), Missing: g.Missing, Version: g.Version}), nil
}

func (h Handler) formCatalogue(ctx context.Context, _ *catalogueInput) (*result[FormCatalogue], error) {
	if h.service == nil {
		return nil, errNoDatabase
	}
	x, err := h.service.Choices(ctx)
	if err != nil {
		return nil, problem(err)
	}
	sections := make([]domain.Section, len(x.Parts))
	for n, p := range x.Parts {
		sections[n] = domain.Section{Part: p}
	}
	out := FormCatalogue{Parts: sectionBodies(sections, nil, nil), Presets: make([]FormPreset, len(x.Presets)), Untested: x.Untested}
	for n, p := range x.Presets {
		out.Presets[n] = FormPreset{Key: p.Key, Suggested: p.Key == x.Preset, Form: formBody(p.Form), Documents: p.Papers, LaterDocuments: p.Later, Steps: kindNames(p.Steps), Language: p.Language}
	}
	return private(out), nil
}

func kindNames(kinds []domain.StepKind) []string {
	out := make([]string, len(kinds))
	for n, k := range kinds {
		out[n] = string(k)
	}
	return out
}
