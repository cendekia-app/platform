package http

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// CustomFields serves the fields a unit adds to its records.
type CustomFields struct{ fields *application.CustomFields }

// NewCustomFields returns the custom field operations backed by the use cases.
func NewCustomFields(u *application.CustomFields) *CustomFields { return &CustomFields{fields: u} }

func fieldProblem(err error) error {
	invalid := func(location, message string) error {
		return &app.ProblemDetails{Type: problemBase + "validation-failed", Title: message, Status: nethttp.StatusUnprocessableEntity,
			Errors: []app.ProblemDetail{{Location: location, Message: message}}}
	}
	switch {
	case errors.Is(err, domain.ErrFieldKeyTaken):
		return problem(nethttp.StatusConflict, "field-key-taken", "Kode kolom ini sudah pernah dipakai")
	case errors.Is(err, domain.ErrFieldLimit):
		return problem(nethttp.StatusUnprocessableEntity, "field-limit-reached", "Paling banyak 30 kolom tambahan. Arsipkan yang tidak dipakai.")
	case errors.Is(err, domain.ErrFieldChange):
		return problem(nethttp.StatusUnprocessableEntity, "field-change-not-allowed", "Kode, jenis, atau pilihan yang sudah dipakai tidak bisa diubah")
	case errors.Is(err, domain.ErrFieldArchived):
		return problem(nethttp.StatusConflict, "already-archived", "Kolom ini sudah diarsipkan")
	case errors.Is(err, domain.ErrFieldNotFound):
		return problem(nethttp.StatusNotFound, "not-found", "Kolom tambahan tidak ditemukan")
	case errors.Is(err, domain.ErrStaleVersion):
		return problem(nethttp.StatusPreconditionFailed, "version-mismatch", "Kolom sudah berubah. Muat ulang halaman, lalu coba lagi.")
	case errors.Is(err, domain.ErrFieldText):
		return invalid("body.label", "Isi nama kolom dengan huruf yang bisa dibaca")
	case errors.Is(err, domain.ErrFieldOptions):
		return invalid("body.options", "Isi pilihan yang berbeda untuk jenis pilihan, dan kosongkan untuk jenis lain")
	case errors.Is(err, domain.ErrFieldLengthForType):
		return invalid("body.maxLength", "Panjang hanya berlaku untuk jenis teks")
	default:
		return policyProblem(err)
	}
}

func toField(f domain.CustomField) CustomField {
	out := CustomField{ID: f.ID, Entity: f.Entity, Key: f.Key, Label: f.Label, Type: f.Type, Required: f.Required, MaxLength: f.MaxLength,
		Position: f.Position, Active: f.Active, Version: f.Version}
	if f.Description != "" {
		out.Description = &f.Description
	}
	for _, o := range f.Options {
		out.Options = append(out.Options, CustomFieldOption(o))
	}
	return out
}

func fromOptions(in *[]CustomFieldOption) []domain.FieldOption {
	if in == nil {
		return nil
	}
	out := make([]domain.FieldOption, len(*in))
	for i, o := range *in {
		out[i] = domain.FieldOption(o)
	}
	return out
}

func fieldResult(f domain.CustomField, err error) (*result[CustomField], error) {
	if err != nil {
		return nil, fieldProblem(err)
	}
	return &result[CustomField]{Body: toField(f)}, nil
}

func (h *CustomFields) list(ctx context.Context, in *listFieldsInput) (*result[CustomFieldList], error) {
	raw, err := decodeCursor(in.Cursor)
	if err != nil {
		return nil, err
	}
	f := application.FieldFilter{Entity: in.Entity, AfterPosition: -1, Limit: int(in.Limit) + 1}
	if in.Active.IsSet {
		f.Active = &in.Active.Value
	}
	if raw != "" {
		position, id, _ := strings.Cut(raw, "|")
		n, numErr := strconv.ParseInt(position, 10, 32)
		if f.AfterID, err = value.ParseID(id); err != nil || numErr != nil {
			return nil, problem(nethttp.StatusUnprocessableEntity, "invalid-cursor", "Muat ulang daftar, lalu coba lagi")
		}
		f.AfterPosition = int32(n)
	}
	rows, err := h.fields.Store.List(ctx, f)
	if err != nil {
		return nil, fieldProblem(err)
	}
	out := CustomFieldList{Items: []CustomField{}}
	if len(rows) > int(in.Limit) {
		rows = rows[:in.Limit]
		last := rows[len(rows)-1]
		out.NextCursor = encodeCursor(strconv.Itoa(int(last.Position)) + "|" + last.ID.String())
	}
	for _, f := range rows {
		out.Items = append(out.Items, toField(f))
	}
	return &result[CustomFieldList]{Body: out}, nil
}

func (h *CustomFields) create(ctx context.Context, in *createFieldInput) (*result[CustomField], error) {
	b := in.Body
	f := domain.CustomField{Entity: b.Entity, Key: b.Key, Label: b.Label, Type: b.Type, MaxLength: b.MaxLength.Value, Options: fromOptions(b.Options.Value)}
	if v := b.Description.Value; v != nil {
		f.Description = *v
	}
	if v := b.Required.Value; v != nil {
		f.Required = *v
	}
	if v := b.Position.Value; v != nil {
		f.Position = *v
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, fmt.Errorf("encode custom field: %w", err)
	}
	scope, _ := tenancy.From(ctx)
	digest := sha256.Sum256([]byte("createCustomField|" + scope.Subject + "|" + string(raw)))
	f, replayed, err := h.fields.Create(ctx, f, application.Submission{Key: in.Key, Digest: digest})
	if replayed {
		in.response.SetHeader("Idempotent-Replayed", "true")
	}
	return fieldResult(f, err)
}

func (h *CustomFields) update(ctx context.Context, in *updateFieldInput) (*result[CustomField], error) {
	version, err := versionOf(in.IfMatch)
	if err != nil {
		return nil, err
	}
	b := in.Body
	return fieldResult(h.fields.Update(ctx, in.FieldID, version, domain.FieldChange{
		Label: b.Label.Value, Description: b.Description.Value, Required: b.Required.Value, Options: fromOptions(b.Options.Value), Position: b.Position.Value,
	}))
}

func (h *CustomFields) archive(ctx context.Context, in *FieldPath) (*result[CustomField], error) {
	return fieldResult(h.fields.Archive(ctx, in.FieldID))
}

// Register serves the custom field operations (ST-09.6).
func (h *CustomFields) Register(c app.Contracts) {
	app.Handle(c, "unit", "setting.custom_field.read", huma.Operation{
		OperationID: "listCustomFields", Method: "GET", Path: "/custom-fields",
		Summary: "Daftar kolom tambahan", Description: "Ordered by position, then ID.",
	}, h.list)
	app.Handle(c, "unit", "setting.custom_field.create", huma.Operation{
		OperationID: "createCustomField", Method: "POST", Path: "/custom-fields",
		Summary: "Buat kolom tambahan", Description: "Problems: field-key-taken, field-limit-reached.",
		DefaultStatus: 201, Errors: []int{409},
		RequestBody: &huma.RequestBody{Description: "The new field."},
	}, h.create)
	app.Handle(c, "unit", "setting.custom_field.update", huma.Operation{
		OperationID: "updateCustomField", Method: "PATCH", Path: "/custom-fields/{fieldId}",
		Summary: "Ubah kolom tambahan", Description: "Problems: field-change-not-allowed, already-archived.", Errors: []int{409, 412, 428},
		RequestBody: &huma.RequestBody{Description: "The changed fields."},
	}, h.update)
	app.Handle(c, "unit", "setting.custom_field.update", huma.Operation{
		OperationID: "archiveCustomField", Method: "POST", Path: "/custom-fields/{fieldId}/archive",
		Summary: "Arsipkan kolom tambahan", Description: "Stored values stay. Problems: already-archived.", Errors: []int{409},
	}, h.archive)
}
