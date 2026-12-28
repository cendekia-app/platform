package application

import (
	"context"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/setting/internal/domain"
)

// FieldFilter picks fields of one kind of record. Active nil means both.
type FieldFilter struct {
	Entity        string
	Active        *bool
	AfterPosition int32
	AfterID       value.ID
	Limit         int
}

// FieldStore keeps the custom fields of the caller's unit.
type FieldStore interface {
	List(ctx context.Context, f FieldFilter) ([]domain.CustomField, error)
	Create(ctx context.Context, f domain.CustomField, s Submission) (field domain.CustomField, replayed bool, err error)
	Change(ctx context.Context, id value.ID, version *int32, change func(domain.CustomField) (domain.CustomField, error)) (domain.CustomField, error)
}

// CustomFields defines the fields a unit adds to its records (FR-012 to FR-015).
type CustomFields struct{ Store FieldStore }

// Create checks and adds a field.
func (u *CustomFields) Create(ctx context.Context, f domain.CustomField, s Submission) (domain.CustomField, bool, error) {
	f, err := f.Checked()
	if err != nil {
		return f, false, err
	}
	f.ID, f.Active, f.Version = value.NewID(), true, 1
	return u.Store.Create(ctx, f, s)
}

// Update edits what stored values do not depend on.
func (u *CustomFields) Update(ctx context.Context, id value.ID, version int32, c domain.FieldChange) (domain.CustomField, error) {
	return u.Store.Change(ctx, id, &version, func(f domain.CustomField) (domain.CustomField, error) { return f.Changed(c) })
}

// Archive takes a field out of the forms and keeps its values.
func (u *CustomFields) Archive(ctx context.Context, id value.ID) (domain.CustomField, error) {
	return u.Store.Change(ctx, id, nil, func(f domain.CustomField) (domain.CustomField, error) {
		if !f.Active {
			return f, domain.ErrFieldArchived
		}
		f.Active = false
		f.Version++
		return f, nil
	})
}
