package app

import (
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
)

// parserMessages are Huma's format messages that append a Go parser's error.
// Those errors quote the request value (mail: expected single address, got
// ",private@example.test"), and a request value such as an email address must
// never come back in an error, so each keeps only its fixed text.
var parserMessages = map[string]string{}

func init() {
	for _, msg := range []string{
		validation.MsgExpectedRFC5322Email,
		validation.MsgExpectedRFC3986URI,
		validation.MsgExpectedRFC4122UUID,
		validation.MsgExpectedRegexp,
		validation.MsgExpectedDuration,
	} {
		parserMessages[msg] = strings.TrimSuffix(msg, ": %v")
	}
	format := huma.ErrorFormatter
	huma.ErrorFormatter = func(msg string, args ...any) string {
		if fixed, ok := parserMessages[msg]; ok {
			return fixed
		}
		return format(msg, args...)
	}
}
