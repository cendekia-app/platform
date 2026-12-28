package app

import (
	"fmt"
	"strings"

	"github.com/danielgtaylor/huma/v2"
)

// OnceKey makes a retry return what the first request created.
type OnceKey struct {
	Key string `header:"Idempotency-Key" required:"true" minLength:"1" maxLength:"64" pattern:"^[A-Za-z0-9_-]+$" doc:"One key per submission, reused for retries."`
}

// ReadVersion carries the version the caller read.
type ReadVersion struct {
	Match string `header:"If-Match" pattern:"^\"[1-9][0-9]{0,9}\"$" minLength:"3" maxLength:"12" doc:"Quoted record version. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *ReadVersion) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

// Version is the number in the header, or -1, which no record has.
func (in *ReadVersion) Version() int32 { return quotedVersion(in.Match) }

// StartVersion accepts "0" for a record nobody has written yet.
type StartVersion struct {
	Match string `header:"If-Match" pattern:"^\"(0|[1-9][0-9]{0,9})\"$" minLength:"3" maxLength:"12" doc:"Quoted record version, \"0\" for the first write. Missing values return 428."`
}

// Resolve distinguishes an absent version from an invalid one.
func (in *StartVersion) Resolve(_ huma.Context) []error {
	if in.Match == "" {
		return []error{huma.Error428PreconditionRequired("Versi data diperlukan")}
	}
	return nil
}

// Version is the number in the header, or -1, which no record has.
func (in *StartVersion) Version() int32 { return quotedVersion(in.Match) }

func quotedVersion(match string) int32 {
	var v int32
	if _, err := fmt.Sscanf(strings.Trim(match, `"`), "%d", &v); err != nil {
		return -1
	}
	return v
}

// PrivateBody answers with personal data, which no cache may keep.
type PrivateBody[T any] struct {
	Cache string `header:"Cache-Control" enum:"private, no-store" doc:"Personal data cannot be cached."`
	Body  T
}

// Private wraps a body that no cache may keep.
func Private[T any](body T) *PrivateBody[T] {
	return &PrivateBody[T]{Cache: "private, no-store", Body: body}
}

// CreatedBody answers a creation and tells an accepted retry from a first request.
type CreatedBody[T any] struct {
	Replay string `header:"Idempotent-Replayed" enum:"true" doc:"True for an accepted retry."`
	Cache  string `header:"Cache-Control" enum:"private, no-store" doc:"Personal data cannot be cached."`
	Body   T
}

// Created wraps what a creation returns.
func Created[T any](body T, replay bool) *CreatedBody[T] {
	out := &CreatedBody[T]{Cache: "private, no-store", Body: body}
	if replay {
		out.Replay = "true"
	}
	return out
}

// Refusal is a problem a person can read. kind is the last part of its type URI.
func Refusal(status int, kind, title string) *ProblemDetails {
	return &ProblemDetails{Type: "https://cendekia.app/problems/" + kind, Status: status, Title: title}
}

// FieldProblem points at the one field a person has to change.
func FieldProblem(field, message string) *ProblemDetails {
	p := Refusal(422, "validation-failed", message)
	p.Errors = []ProblemDetail{{Location: field, Message: message}}
	return p
}

// StaleVersion refuses a write from an old version and tells the current one.
func StaleVersion(current int32) *VersionConflict {
	return &VersionConflict{ProblemDetails: *Refusal(412, "version-conflict", "Data ini baru saja diubah orang lain"), CurrentVersion: current}
}
