package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/obs"
)

// ProblemDetails is the RFC 9457 body of every error response. Its title is
// shown to users, so it is plain Indonesian; detail carries the technical
// reason. Every field is bounded so the contract passes the OWASP rules.
type ProblemDetails struct {
	Type   string          `json:"type" format:"uri-reference" maxLength:"200" example:"about:blank"`
	Title  string          `json:"title" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" example:"Data tidak ditemukan" doc:"Shown to the user."`
	Status int             `json:"status" minimum:"400" maximum:"599" example:"404"`
	Detail string          `json:"detail,omitempty" maxLength:"2000" pattern:"^[^\\x00-\\x08\\x0e-\\x1f]*$" example:"finance: account not found"`
	Errors []ProblemDetail `json:"errors,omitempty" maxItems:"100" doc:"One entry per invalid field."`

	cause error // why an operation failed; only the log sees its kind
}

// ProblemDetail is one invalid field of a request.
type ProblemDetail struct {
	Message  string `json:"message" maxLength:"500" pattern:"^[^\\x00-\\x1f]*$" example:"expected number >= 1"`
	Location string `json:"location,omitempty" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" example:"body.lines[0].amount"`
}

// SchemaDescription describes the problem schema in the OpenAPI document.
func (ProblemDetails) SchemaDescription() string {
	return "An RFC 9457 problem: what went wrong, for the user (title) and for the developer (detail)."
}

// SchemaDescription describes the field error schema in the OpenAPI document.
func (ProblemDetail) SchemaDescription() string {
	return "Why one request field was rejected, and where it is."
}

func (p *ProblemDetails) Error() string { return p.Title + ": " + p.Detail }

// GetStatus implements huma.StatusError.
func (p *ProblemDetails) GetStatus() int { return p.Status }

// ContentType makes Huma send problems as application/problem+json.
func (*ProblemDetails) ContentType(ct string) string {
	if ct == "application/json" {
		return "application/problem+json"
	}
	return ct
}

// Problem returns an RFC 9457 problem with a user-facing title. Operations
// return it for domain errors.
func Problem(status int, title string, err error) huma.StatusError {
	p := &ProblemDetails{Type: "about:blank", Status: status, Title: title}
	if err != nil {
		p.Detail = err.Error()
	}
	return p
}

// Failure is a problem for an error the operation did not expect. The caller gets the title only; the log gets the
// error's type and SQLSTATE when the response is written (logFailure).
func Failure(status int, title string, err error) huma.StatusError {
	return &ProblemDetails{Type: "about:blank", Status: status, Title: title, cause: err}
}

// logFailure is the Huma transformer that logs the cause of a Failure on its way out.
func logFailure(ctx huma.Context, _ string, v any) (any, error) {
	if p, ok := v.(*ProblemDetails); ok && p.cause != nil {
		logUnexpected(ctx, []error{p.cause})
	}
	return v, nil
}

// titles are the user-facing titles of the errors Huma raises itself
// (validation, malformed requests); Huma's English message goes in detail.
var titles = map[int]string{
	http.StatusBadRequest:            "Permintaan tidak valid",
	http.StatusUnauthorized:          "Silakan masuk terlebih dahulu",
	http.StatusForbidden:             "Anda tidak punya akses",
	http.StatusNotFound:              "Data tidak ditemukan",
	http.StatusPreconditionRequired:  "Versi data diperlukan",
	http.StatusConflict:              "Data sudah berubah, muat ulang halaman",
	http.StatusRequestEntityTooLarge: "Data terlalu besar",
	http.StatusUnprocessableEntity:   "Data belum sesuai",
	http.StatusInternalServerError:   "Terjadi kesalahan di server",
}

func init() {
	// A JSON array in the contract is never null: an empty list is []. Without
	// this Huma documents every Go slice as nullable.
	huma.DefaultArrayNullable = false
	// Every error Huma raises itself uses ProblemDetails too, so clients see
	// one error shape. Set once for the process: huma.NewError is global.
	huma.NewError = func(status int, msg string, errs ...error) huma.StatusError {
		// A resolver that returns one complete problem with the response's
		// status (428 precondition-required) is sent as it is.
		if len(errs) == 1 {
			var p *ProblemDetails
			if errors.As(errs[0], &p) && p.Status == status {
				return p
			}
		}
		title, ok := titles[status]
		if !ok {
			title = http.StatusText(status)
		}
		p := &ProblemDetails{Type: "about:blank", Status: status, Title: title, Detail: msg}
		named := namedProblem(status, errs)
		switch {
		case named != nil:
			p.Type, p.Title, p.Detail = named.Type, named.Title, named.Detail
		case status == http.StatusPreconditionRequired:
			p.Type = "https://cendekia.app/problems/precondition-required"
		case status == http.StatusUnprocessableEntity:
			p.Type = "https://cendekia.app/problems/validation-failed"
		}
		for _, err := range errs {
			var d huma.ErrorDetailer
			switch {
			case err == nil, named != nil && isProblem(err, named):
			case errors.As(err, &d):
				e := d.ErrorDetail()
				p.Errors = append(p.Errors, ProblemDetail{Message: e.Message, Location: e.Location})
			default:
				p.Errors = append(p.Errors, ProblemDetail{Message: err.Error()})
			}
		}
		return p
	}
	// An error no operation expected: the caller gets the title only, and the log gets the cause.
	plain := huma.NewErrorWithContext
	huma.NewErrorWithContext = func(ctx huma.Context, status int, msg string, errs ...error) huma.StatusError {
		if status != http.StatusInternalServerError {
			return plain(ctx, status, msg, errs...)
		}
		logUnexpected(ctx, errs)
		return Problem(status, titles[status], nil)
	}
}

// left reports whether the caller went away before the request finished, as a browser does when a person opens
// another page. Such a request did not fail, so nobody has to be told about it.
func left(ctx huma.Context, err error) bool {
	return errors.Is(ctx.Context().Err(), context.Canceled) && errors.Is(err, context.Canceled)
}

// writeUnavailable answers 503 when a check that guards the request could not be made, and records which one.
func writeUnavailable(api huma.API, ctx huma.Context, log *slog.Logger, check string, err error, attrs ...any) {
	if !left(ctx, err) {
		log.ErrorContext(ctx.Context(), check, append(attrs, "error_type", fmt.Sprintf("%T", err))...)
	}
	_ = huma.WriteErr(api, ctx, http.StatusServiceUnavailable, "Layanan sedang sibuk, coba lagi sebentar")
}

// logUnexpected records what kind of failure an operation hit. The error's text
// may quote a row, so only its type and SQLSTATE are kept.
func logUnexpected(ctx huma.Context, errs []error) {
	if left(ctx, errors.Join(errs...)) {
		return
	}
	attrs := []any{}
	if op := ctx.Operation(); op != nil {
		attrs = append(attrs, "operation", op.OperationID)
	}
	for _, err := range errs {
		cause := err
		for next := errors.Unwrap(cause); next != nil; next = errors.Unwrap(cause) {
			cause = next
		}
		attrs = append(attrs, "error_type", fmt.Sprintf("%T", cause))
		var pg *pgconn.PgError
		if errors.As(err, &pg) {
			attrs = append(attrs, "sqlstate", pg.Code)
		}
	}
	obs.ContextLogger(ctx.Context(), slog.Default()).ErrorContext(ctx.Context(), "request failed", attrs...)
}

// namedProblem returns the problem among errs that names the response: one
// with the response's status and a type other than about:blank. A resolver
// returns one so that, for example, a missing If-Match is
// precondition-required rather than a generic validation failure.
func namedProblem(status int, errs []error) *ProblemDetails {
	for _, err := range errs {
		var p *ProblemDetails
		if errors.As(err, &p) && p.Status == status && p.Type != "about:blank" {
			return p
		}
	}
	return nil
}

func isProblem(err error, p *ProblemDetails) bool {
	var q *ProblemDetails
	return errors.As(err, &q) && q == p
}
