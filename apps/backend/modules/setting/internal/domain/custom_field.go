package domain

import (
	"errors"
	"slices"

	"github.com/cendekia-app/platform/apps/backend/engines/form"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// MaxActiveFields is how many fields one kind of record may have in use (FR-012).
const MaxActiveFields = 30

var (
	ErrFieldKeyTaken      = errors.New("setting: field key taken")
	ErrFieldLimit         = errors.New("setting: too many active fields")
	ErrFieldChange        = errors.New("setting: field change not allowed")
	ErrFieldNotFound      = errors.New("setting: field not found")
	ErrFieldArchived      = errors.New("setting: field already archived")
	ErrFieldText          = errors.New("setting: field text is empty or unreadable")
	ErrFieldOptions       = errors.New("setting: field options do not fit its type")
	ErrFieldLengthForType = errors.New("setting: only a text field has a length")
)

// FieldOption is one choice of a choice field. Value never changes meaning.
type FieldOption struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// CustomField is one field a unit added to its students, guardians or staff.
type CustomField struct {
	ID          value.ID      `json:"id"`
	Entity      string        `json:"entity"`
	Key         string        `json:"key"`
	Label       string        `json:"label"`
	Description string        `json:"description"`
	Type        string        `json:"type"`
	Required    bool          `json:"required"`
	MaxLength   *int32        `json:"maxLength"`
	Options     []FieldOption `json:"options"`
	Position    int32         `json:"position"`
	Active      bool          `json:"active"`
	Version     int32         `json:"version"`
}

// FieldChange holds the parts of a field an operator may edit; nil keeps a part (FR-014).
type FieldChange struct {
	Label, Description *string
	Required           *bool
	Options            []FieldOption
	Position           *int32
}

// Checked returns a new field as it is kept.
func (f CustomField) Checked() (CustomField, error) {
	if f.Type == "text" && f.MaxLength == nil {
		f.MaxLength = new(int32(100))
	}
	if f.Type != "text" && f.MaxLength != nil {
		return f, ErrFieldLengthForType
	}
	return f.cleaned()
}

func (f CustomField) cleaned() (CustomField, error) {
	var ok, described bool
	f.Label, ok = form.CleanText(f.Label, false)
	f.Description, described = form.CleanText(f.Description, false)
	if !ok || !described || f.Label == "" {
		return f, ErrFieldText
	}
	if (f.Type == "choice") != (len(f.Options) > 0) {
		return f, ErrFieldOptions
	}
	seen := map[string]bool{}
	options := make([]FieldOption, len(f.Options))
	for i, o := range f.Options {
		if o.Label, ok = form.CleanText(o.Label, false); !ok || o.Label == "" || seen[o.Value] {
			return f, ErrFieldOptions
		}
		seen[o.Value], options[i] = true, o
	}
	f.Options = options
	return f, nil
}

// Changed applies an edit. An option that records may already hold stays, so no stored value loses its meaning.
func (f CustomField) Changed(c FieldChange) (CustomField, error) {
	if !f.Active {
		return f, ErrFieldArchived
	}
	if c.Options != nil {
		for _, old := range f.Options {
			if !slices.ContainsFunc(c.Options, func(o FieldOption) bool { return o.Value == old.Value }) {
				return f, ErrFieldChange
			}
		}
		f.Options = c.Options
	}
	if c.Label != nil {
		f.Label = *c.Label
	}
	if c.Description != nil {
		f.Description = *c.Description
	}
	if c.Required != nil {
		f.Required = *c.Required
	}
	if c.Position != nil {
		f.Position = *c.Position
	}
	f.Version++
	return f.cleaned()
}

// Question is the field as a form asks it.
func (f CustomField) Question() form.Field {
	q := form.Field{Key: f.Key, Label: f.Label, LabelEN: f.Label, Hint: f.Description, Required: f.Required}
	switch f.Type {
	case "integer":
		q.Kind, q.Max = form.Number, 999_999_999
	case "date":
		q.Kind = form.Date
	case "boolean":
		q.Kind, q.Choices = form.Pick, form.YesNoField("", "", "").Choices
	case "choice":
		q.Kind = form.Pick
		for _, o := range f.Options {
			q.Choices = append(q.Choices, form.Option(o.Value, o.Label, o.Label))
		}
	default:
		q.Kind = form.Line
		if f.MaxLength != nil {
			q.Max = int(*f.MaxLength)
		}
	}
	return q
}
