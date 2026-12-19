package http

import (
	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

type VersionHeaders struct {
	IfMatch string `header:"If-Match" required:"true" maxLength:"12" pattern:"^\"([1-9][0-9]{0,8}|1[0-9]{9}|20[0-9]{8}|21[0-3][0-9]{7}|214[0-6][0-9]{6}|2147[0-3][0-9]{5}|21474[0-7][0-9]{4}|214748[0-2][0-9]{3}|2147483[0-5][0-9]{2}|21474836[0-3][0-9]|214748364[0-7])\"$" doc:"Quoted record version, 1 to 2147483647."`
}

// Resolve distinguishes an absent version from an invalid version.
func (v *VersionHeaders) Resolve(_ huma.Context) []error {
	if v.IfMatch == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

type CreationHeaders struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One unique key per submission. Reuse it for retries."`
}

type result[T any] struct{ Body T }

type StudentPath struct {
	StudentID value.ID `path:"studentId" format:"uuid" maxLength:"36" doc:"Student ID."`
}

// atLeastOne marks a PATCH body that must change something.
func atLeastOne(s *huma.Schema) *huma.Schema {
	s.MinProperties = new(1)
	return s
}
