package http

import (
	"context"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/people/internal/application"
)

// CustomQuestion is one field the school added to its records.
type CustomQuestion struct {
	BiodataField
	Hint     *string `json:"hint,omitempty" nullable:"false" maxLength:"300" pattern:"^[^\\x00-\\x1f]*$" doc:"What the school wrote below the field."`
	Required bool    `json:"required" doc:"Saving needs an answer."`
}

// CustomAnswers is what a record holds in the fields the school added.
type CustomAnswers struct {
	Fields  []CustomQuestion `json:"fields" maxItems:"30" nullable:"false" doc:"Fields in use, in the order of the form. Empty when the school added none."`
	Answers []BiodataAnswer  `json:"answers" maxItems:"30" nullable:"false" doc:"What was filled in."`
	Version int32            `json:"version" format:"int32" minimum:"1" maximum:"2147483647" doc:"Version to send in If-Match. 1 while nothing was saved."`
}

// SaveCustomAnswersRequest replaces the answers of a record.
type SaveCustomAnswersRequest struct {
	CustomFields []BiodataAnswer `json:"customFields" maxItems:"30" nullable:"false" doc:"All answers. A field left out becomes empty."`
}

type (
	saveStudentCustomInput struct {
		StudentPath
		VersionHeaders
		Body SaveCustomAnswersRequest
	}
	saveGuardianCustomInput struct {
		GuardianPath
		VersionHeaders
		Body SaveCustomAnswersRequest
	}
	saveStaffCustomInput struct {
		StaffPath
		VersionHeaders
		Body SaveCustomAnswersRequest
	}
)

func (h *Students) registerCustomFields(c app.Contracts) {
	read := "Fields the school added, with the answers of one person. The read is audited. Problems: audit-unavailable."
	saved := &huma.RequestBody{Description: "The answers."}
	app.Handle[StudentPath, result[CustomAnswers]](c, "unit", "people.student.read", huma.Operation{
		OperationID: "getStudentCustomFields", Method: "GET", Path: "/students/{studentId}/custom-fields", Summary: "Read the added fields of a student", Description: read,
	}, h.getStudentCustom)
	app.Handle[saveStudentCustomInput, result[CustomAnswers]](c, "unit", "people.student.update", huma.Operation{
		OperationID: "saveStudentCustomFields", Method: "PUT", Path: "/students/{studentId}/custom-fields", Summary: "Save the added fields of a student",
		Description: "Replaces the answers. Problems: student-read-only.", Errors: versioned(), RequestBody: saved,
	}, h.saveStudentCustom)
	app.Handle[GuardianPath, result[CustomAnswers]](c, "unit", "people.guardian.read", huma.Operation{
		OperationID: "getGuardianCustomFields", Method: "GET", Path: "/guardians/{guardianId}/custom-fields", Summary: "Read the added fields of a guardian", Description: read,
	}, h.getGuardianCustom)
	app.Handle[saveGuardianCustomInput, result[CustomAnswers]](c, "unit", "people.guardian.update", huma.Operation{
		OperationID: "saveGuardianCustomFields", Method: "PUT", Path: "/guardians/{guardianId}/custom-fields", Summary: "Save the added fields of a guardian",
		Description: "Replaces the answers for this unit only.", Errors: versioned(), RequestBody: saved,
	}, h.saveGuardianCustom)
	app.Handle[StaffPath, result[CustomAnswers]](c, "unit", "people.staff.read", huma.Operation{
		OperationID: "getStaffCustomFields", Method: "GET", Path: "/staff/{staffId}/custom-fields", Summary: "Read the added fields of a staff member", Description: read,
	}, h.getStaffCustom)
	app.Handle[saveStaffCustomInput, result[CustomAnswers]](c, "unit", "people.staff.update", huma.Operation{
		OperationID: "saveStaffCustomFields", Method: "PUT", Path: "/staff/{staffId}/custom-fields", Summary: "Save the added fields of a staff member",
		Description: "Replaces the answers for this unit only.", Errors: versioned(), RequestBody: saved,
	}, h.saveStaffCustom)
}

func customBody(fields []form.Field, a application.CustomAnswers, err error) (*result[CustomAnswers], error) {
	if err != nil {
		return nil, studentError(err)
	}
	part := biodataPart(form.Part{Fields: fields}, application.BiodataAnswers{Answers: a.Answers, Version: a.Version})
	out := CustomAnswers{Fields: make([]CustomQuestion, len(fields)), Answers: part.Answers, Version: a.Version}
	for i, f := range part.Fields {
		out.Fields[i] = CustomQuestion{BiodataField: f, Hint: optional(fields[i].Hint), Required: fields[i].Required}
	}
	return &result[CustomAnswers]{out}, nil
}

func (h *Students) readCustom(ctx context.Context, entity string, id value.ID) (*result[CustomAnswers], error) {
	if h.Custom == nil {
		return nil, studentError(application.ErrUnavailable)
	}
	return customBody(h.Custom.Read(ctx, application.CustomRecord{Entity: entity, ID: id}))
}

func (h *Students) saveCustom(ctx context.Context, entity string, id value.ID, match string, body SaveCustomAnswersRequest) (*result[CustomAnswers], error) {
	if h.Custom == nil {
		return nil, studentError(application.ErrUnavailable)
	}
	answers := make(map[string]string, len(body.CustomFields))
	for _, a := range body.CustomFields {
		answers[a.Key] = a.Value
	}
	return customBody(h.Custom.Save(ctx, application.CustomRecord{Entity: entity, ID: id}, version(match), answers))
}

func (h *Students) getStudentCustom(ctx context.Context, in *StudentPath) (*result[CustomAnswers], error) {
	if err := h.allow(ctx, "read", &in.StudentID, false); err != nil {
		return nil, err
	}
	out, err := h.readCustom(ctx, "student", in.StudentID)
	if err != nil {
		return nil, err
	}
	return out, h.recordRead(ctx, "getStudentCustomFields", in.StudentID)
}

func (h *Students) saveStudentCustom(ctx context.Context, in *saveStudentCustomInput) (*result[CustomAnswers], error) {
	if err := h.allow(ctx, "update", &in.StudentID, true); err != nil {
		return nil, err
	}
	return h.saveCustom(ctx, "student", in.StudentID, in.IfMatch, in.Body)
}

func (h *Students) getGuardianCustom(ctx context.Context, in *GuardianPath) (*result[CustomAnswers], error) {
	if err := h.guardianAccess(ctx, "", nil, false); err != nil {
		return nil, err
	}
	g, err := h.Guardians.FindGuardian(ctx, in.GuardianID, h.Clock.Now())
	if err != nil {
		return nil, studentError(err)
	}
	// A homeroom teacher sees a guardian only through a pupil of their own; this also records the read.
	if _, err := h.guardianDetail(ctx, g, "getGuardianCustomFields"); err != nil {
		return nil, err
	}
	return h.readCustom(ctx, "guardian", in.GuardianID)
}

func (h *Students) saveGuardianCustom(ctx context.Context, in *saveGuardianCustomInput) (*result[CustomAnswers], error) {
	if err := h.guardianAccess(ctx, ".update", nil, true); err != nil {
		return nil, err
	}
	return h.saveCustom(ctx, "guardian", in.GuardianID, in.IfMatch, in.Body)
}

func (h *Students) getStaffCustom(ctx context.Context, in *StaffPath) (*result[CustomAnswers], error) {
	if err := h.allowUnit(ctx, "people.staff.read", false); err != nil {
		return nil, err
	}
	out, err := h.readCustom(ctx, "staff", in.StaffID)
	if err != nil {
		return nil, err
	}
	return out, h.recordStaffRead(ctx, "getStaffCustomFields", in.StaffID)
}

func (h *Students) saveStaffCustom(ctx context.Context, in *saveStaffCustomInput) (*result[CustomAnswers], error) {
	if err := h.allowUnit(ctx, "people.staff.update", true); err != nil {
		return nil, err
	}
	return h.saveCustom(ctx, "staff", in.StaffID, in.IfMatch, in.Body)
}
