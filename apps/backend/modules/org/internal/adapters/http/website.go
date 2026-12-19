package http

import (
	"github.com/danielgtaylor/huma/v2"
)

// The URI format alone permits an empty authority. Require a host before
// the optional port, path, query or fragment, including bracketed IPv6.
type website string

func (website) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: "string", Format: "uri", MaxLength: new(200),
		Pattern: `^https://([^/?#@\s]+@)?(\[[0-9A-Fa-f:.]+\]|[^/?#@:\s\[\]\\]+)(:[0-9]+)?([/?#]|$)`}
}
