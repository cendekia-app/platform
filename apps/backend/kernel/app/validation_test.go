package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/validation"
)

// TestFormatErrorsNeverQuoteTheValue checks that a refused value never comes
// back inside the message, whatever the parser said about it.
func TestFormatErrorsNeverQuoteTheValue(t *testing.T) {
	t.Parallel()
	const value = "private@example.test"
	for _, format := range []string{"email", "uri", "uuid", "regex", "duration"} {
		s := &huma.Schema{Type: huma.TypeString, Format: format}
		res := &huma.ValidateResult{}
		huma.Validate(huma.NewMapRegistry("#/components/schemas/", huma.DefaultSchemaNamer), s,
			huma.NewPathBuffer([]byte{}, 0), huma.ModeWriteToServer, "ok@example.test,"+value+" ::%zz(", res)
		if len(res.Errors) == 0 {
			t.Fatalf("format %s accepted a malformed value", format)
		}
		// A problem carries each error's message and location, never its
		// value (problem.go), so the message is what must not repeat it.
		for _, err := range res.Errors {
			var d huma.ErrorDetailer
			if !errors.As(err, &d) {
				t.Fatalf("format %s: %T is not an error detail", format, err)
			}
			if msg := d.ErrorDetail().Message; strings.Contains(msg, value) {
				t.Errorf("format %s: %q repeats the value", format, msg)
			}
		}
	}
}

// TestOtherMessagesStillFormat checks that every other message keeps its
// arguments, such as the bound of a length check.
func TestOtherMessagesStillFormat(t *testing.T) {
	t.Parallel()
	if got := huma.ErrorFormatter(validation.MsgExpectedMinLength, 3); got != "expected length >= 3" {
		t.Fatalf("got %q", got)
	}
}
