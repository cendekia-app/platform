package server

import (
	"net/url"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
)

// PageParams describes cursor pagination for list operations.
type PageParams struct {
	Limit  int32  `query:"limit" minimum:"1" maximum:"200" default:"50" doc:"Maximum records per page."`
	Cursor string `query:"cursor" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"Opaque token returned by the previous page."`
}

// ResolveSearch checks the URL because Huma skips ?q=, reads bare ?q as "true" and
// drops a malformed pair such as ?q=%ZZ.
func ResolveSearch(ctx huma.Context) []error {
	u := ctx.URL()
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "Kata kunci pencarian tidak valid"}}
	}
	if query.Has("q") && query.Get("q") == "" {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "Masukkan minimal dua karakter"}}
	}
	if !utf8.ValidString(query.Get("q")) {
		return []error{&huma.ErrorDetail{Location: "query.q", Message: "Kata kunci pencarian tidak valid"}}
	}
	return nil
}
