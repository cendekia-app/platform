package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/domain"
)

// BiodataChoice is one answer to pick.
type BiodataChoice struct {
	Key     string `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$" doc:"What to send."`
	Label   string `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN string `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
}

// BiodataField is one question of a part.
type BiodataField struct {
	Key     string          `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$" doc:"Name of the field inside its part."`
	Kind    string          `json:"kind" enum:"line,text,number,date,choice,digits,phone" doc:"How the answer is written."`
	Label   string          `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN string          `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
	Choices []BiodataChoice `json:"choices" maxItems:"40" nullable:"false" doc:"Answers to pick. Empty for other kinds."`
	Min     int32           `json:"min" format:"int32" minimum:"0" maximum:"999999999" doc:"Lowest number, or fewest digits."`
	Max     int32           `json:"max" format:"int32" minimum:"0" maximum:"999999999" doc:"Highest number, or the longest text or digits. 0 where it does not apply."`
}

// BiodataAnswer is what was filled in for one field.
type BiodataAnswer struct {
	Key   string `json:"key" maxLength:"40" pattern:"^[a-z0-9_]+$" doc:"Field."`
	Value string `json:"value" maxLength:"1000" pattern:"^[^\\x00-\\x08\\x0b-\\x1f]*$" doc:"The answer as text: a choice by its key, a date as YYYY-MM-DD."`
}

// BiodataPart is a group of fields with the answers of one student.
type BiodataPart struct {
	Key       string          `json:"key" maxLength:"30" pattern:"^[a-z_]+$" doc:"Name of the part."`
	Label     string          `json:"label" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"Indonesian text."`
	LabelEN   string          `json:"labelEn" maxLength:"120" pattern:"^[^\\x00-\\x1f]*$" doc:"English text."`
	Sensitive bool            `json:"sensitive" doc:"The part opens with an operation of its own, and every read of it is audited."`
	Fields    []BiodataField  `json:"fields" maxItems:"60" nullable:"false" doc:"Questions in the order of the form."`
	Answers   []BiodataAnswer `json:"answers" maxItems:"60" nullable:"false" doc:"What was filled in. Always empty for a sensitive part in the list of parts."`
	Version   int32           `json:"version" format:"int32" minimum:"1" maximum:"2147483647" doc:"Version to send in If-Match. 1 while nothing was saved."`
}

// StudentBiodata is the biodata of one student.
type StudentBiodata struct {
	Parts []BiodataPart `json:"parts" maxItems:"20" nullable:"false" doc:"Every part, in the order of the form."`
}

// SaveBiodataRequest replaces the answers of one part.
type SaveBiodataRequest struct {
	Answers []BiodataAnswer `json:"answers" maxItems:"60" nullable:"false" doc:"All answers of the part. A field left out becomes empty."`
}

type (
	biodataPartInput struct {
		StudentPath
		VersionHeaders
		Part string `path:"part" enum:"child,address,father,mother,guardian,previous_school" doc:"Part of the biodata."`
		Body SaveBiodataRequest
	}
	// SensitivePartPath names a part that needs the permission for sensitive biodata.
	SensitivePartPath struct {
		StudentPath
		Part string `path:"part" enum:"identity,health,support,arrival" doc:"Sensitive part of the biodata."`
	}
	sensitivePartInput struct {
		SensitivePartPath
		VersionHeaders
		Body SaveBiodataRequest
	}
)

func (h *Students) registerBiodata(c app.Contracts) {
	saved := &huma.RequestBody{Description: "The answers of the part."}
	app.Handle[StudentPath, result[StudentBiodata]](c, "unit", "people.biodata.read", huma.Operation{
		OperationID: "getStudentBiodata", Method: "GET", Path: "/students/{studentId}/biodata", Summary: "Read the biodata of a student",
		Description: "Lists every part with its questions. Sensitive parts come without answers. The read is audited. Problems: biodata-off, audit-unavailable.",
	}, h.getBiodata)
	app.Handle[biodataPartInput, result[BiodataPart]](c, "unit", "people.biodata.update", huma.Operation{
		OperationID: "saveStudentBiodataPart", Method: "PUT", Path: "/students/{studentId}/biodata/{part}", Summary: "Save one part of the biodata",
		Description: "Replaces the part. Problems: biodata-off, student-read-only.", Errors: versioned(), RequestBody: saved,
	}, h.saveBiodata)
	app.Handle[SensitivePartPath, result[BiodataPart]](c, "unit", "people.sensitive_biodata.read", huma.Operation{
		OperationID: "getSensitiveBiodataPart", Method: "GET", Path: "/students/{studentId}/sensitive-biodata/{part}", Summary: "Read a sensitive part of the biodata",
		Description: "A sensitive read, audited before it returns. Problems: biodata-off, audit-unavailable.",
	}, h.getSensitiveBiodata)
	app.Handle[sensitivePartInput, result[BiodataPart]](c, "unit", "people.sensitive_biodata.update", huma.Operation{
		OperationID: "saveSensitiveBiodataPart", Method: "PUT", Path: "/students/{studentId}/sensitive-biodata/{part}", Summary: "Save a sensitive part of the biodata",
		Description: "Replaces the part. Problems: biodata-off, student-read-only.", Errors: versioned(), RequestBody: saved,
	}, h.saveSensitiveBiodata)
}

func biodataPart(p form.Part, b application.BiodataAnswers) BiodataPart {
	out := BiodataPart{Key: p.Key, Label: p.Label, LabelEN: p.LabelEN, Sensitive: p.Sensitive, Version: b.Version, Fields: make([]BiodataField, len(p.Fields)), Answers: []BiodataAnswer{}}
	for i, f := range p.Fields {
		//nolint:gosec // The catalogue is code and its bounds are small.
		field := BiodataField{Key: f.Key, Kind: string(f.Kind), Label: f.Label, LabelEN: f.LabelEN, Choices: make([]BiodataChoice, len(f.Choices)), Min: int32(f.Min), Max: int32(f.Max)}
		for n, c := range f.Choices {
			field.Choices[n] = BiodataChoice(c)
		}
		out.Fields[i] = field
		if answer := b.Answers[f.Key]; answer != "" {
			out.Answers = append(out.Answers, BiodataAnswer{Key: f.Key, Value: answer})
		}
	}
	return out
}

func (h *Students) allowBiodata(ctx context.Context, permission string, student value.ID, write bool) error {
	if h.Access == nil || h.Core == nil || h.Biodata == nil {
		return studentError(application.ErrUnavailable)
	}
	if err := h.Access.Can(ctx, permission, access.Target{StudentID: &student}); err != nil {
		return studentError(err)
	}
	if err := h.Core.Check(ctx, "core", write); err != nil {
		return studentError(err)
	}
	if write && h.Audit == nil {
		return studentError(application.ErrAudit)
	}
	return nil
}

func (h *Students) getBiodata(ctx context.Context, in *StudentPath) (*result[StudentBiodata], error) {
	if err := h.allowBiodata(ctx, "people.biodata.read", in.StudentID, false); err != nil {
		return nil, err
	}
	all := domain.BiodataParts()
	var open []string
	for _, p := range all {
		if !p.Sensitive {
			open = append(open, p.Key)
		}
	}
	saved, err := h.Biodata.Read(ctx, in.StudentID, open...)
	if err != nil {
		return nil, studentError(err)
	}
	found := map[string]application.BiodataAnswers{}
	for _, b := range saved {
		found[b.Part] = b
	}
	out := &result[StudentBiodata]{Body: StudentBiodata{Parts: make([]BiodataPart, len(all))}}
	for i, p := range all {
		b, ok := found[p.Key]
		if !ok {
			b.Version = 1
		}
		out.Body.Parts[i] = biodataPart(p, b)
	}
	return out, h.recordRead(ctx, "getStudentBiodata", in.StudentID)
}

func (h *Students) getSensitiveBiodata(ctx context.Context, in *SensitivePartPath) (*result[BiodataPart], error) {
	if err := h.allowBiodata(ctx, "people.sensitive_biodata.read", in.StudentID, false); err != nil {
		return nil, err
	}
	saved, err := h.Biodata.Read(ctx, in.StudentID, in.Part)
	if err != nil {
		return nil, studentError(err)
	}
	return h.onePart(saved[0]), h.recordRead(ctx, "getSensitiveBiodataPart", in.StudentID)
}

func (h *Students) onePart(b application.BiodataAnswers) *result[BiodataPart] {
	part, _ := domain.FindBiodataPart(b.Part)
	return &result[BiodataPart]{Body: biodataPart(part, b)}
}

func (h *Students) saveBiodata(ctx context.Context, in *biodataPartInput) (*result[BiodataPart], error) {
	return h.savePart(ctx, "people.biodata.update", in.StudentID, in.Part, in.IfMatch, in.Body)
}

func (h *Students) saveSensitiveBiodata(ctx context.Context, in *sensitivePartInput) (*result[BiodataPart], error) {
	return h.savePart(ctx, "people.sensitive_biodata.update", in.StudentID, in.Part, in.IfMatch, in.Body)
}

func (h *Students) savePart(ctx context.Context, permission string, student value.ID, part, match string, body SaveBiodataRequest) (*result[BiodataPart], error) {
	if err := h.allowBiodata(ctx, permission, student, true); err != nil {
		return nil, err
	}
	b := application.BiodataAnswers{Part: part, Version: version(match), Answers: make(map[string]string, len(body.Answers))}
	for _, a := range body.Answers {
		b.Answers[a.Key] = a.Value
	}
	saved, err := h.Biodata.Save(ctx, student, b)
	if err != nil {
		return nil, studentError(err)
	}
	return h.onePart(saved), nil
}
