package http

import (
	"context"
	"errors"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/cendekia-app/platform/apps/backend/kernel/app"
	"github.com/cendekia-app/platform/apps/backend/kernel/server"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/integration/internal/domain"
)

// The schemas of the open API. Within version 1 a field is added, never renamed, removed or given another meaning (BR-006).
type (
	OpenSchool struct {
		ID         value.ID `json:"id" format:"uuid" maxLength:"36"`
		Name       string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
		Level      string   `json:"level" maxLength:"20" pattern:"^[a-z0-9_]*$" doc:"The kind of school, such as sd, mts or pkbm."`
		NPSN       string   `json:"npsn" maxLength:"8" pattern:"^[0-9A-Z]*$" doc:"The national school number, empty when the school has none."`
		TimeZone   string   `json:"timeZone" maxLength:"40" pattern:"^[A-Za-z_/]+$" doc:"IANA name."`
		SchoolYear string   `json:"schoolYear" maxLength:"9" pattern:"^([0-9]{4}/[0-9]{4})?$" doc:"Empty between two school years."`
		Semester   int32    `json:"semester" minimum:"0" maximum:"2" doc:"0 between two semesters."`
	}
	OpenClassGroup struct {
		ID    value.ID `json:"id" format:"uuid" maxLength:"36"`
		Name  string   `json:"name" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
		Grade string   `json:"grade" maxLength:"50" pattern:"^[^\\x00-\\x1f]*$"`
	}
	OpenClassGroupList struct {
		Items []OpenClassGroup `json:"items" maxItems:"500"`
	}
	OpenSchoolDays struct {
		Confirmed bool         `json:"confirmed" doc:"The school has confirmed its calendar. Until then the days are a guess."`
		Days      []value.Date `json:"days" maxItems:"367" format:"date" maxLength:"10"`
	}
	OpenStudent struct {
		ID     value.ID `json:"id" format:"uuid" maxLength:"36"`
		Name   string   `json:"name" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$"`
		NIS    string   `json:"nis" maxLength:"30" pattern:"^[^\\x00-\\x1f]*$" doc:"The school's own number, empty when it gave none."`
		Status string   `json:"status" enum:"active,transferred_out,graduated,withdrawn" maxLength:"15"`
	}
	OpenStudentList struct {
		Items []OpenStudent `json:"items" maxItems:"500"`
	}
	OpenAbsence struct {
		StudentID value.ID `json:"studentId" format:"uuid" maxLength:"36"`
		Sick      int32    `json:"sick" minimum:"0" maximum:"367"`
		Excused   int32    `json:"excused" minimum:"0" maximum:"367"`
		Unexcused int32    `json:"unexcused" minimum:"0" maximum:"367"`
		Complete  bool     `json:"complete" doc:"Every school day of the period so far has a register."`
	}
	OpenAbsenceList struct {
		Items []OpenAbsence `json:"items" maxItems:"500" doc:"Only students with a register in the period."`
	}
)

func (OpenSchool) SchemaDescription() string         { return "The school of a key." }
func (OpenClassGroup) SchemaDescription() string     { return "A class." }
func (OpenClassGroupList) SchemaDescription() string { return "The classes of this school year." }
func (OpenSchoolDays) SchemaDescription() string     { return "The days the school is open." }
func (OpenStudent) SchemaDescription() string        { return "A student." }
func (OpenStudentList) SchemaDescription() string    { return "The students of a class today, by name." }
func (OpenAbsence) SchemaDescription() string        { return "The days away of a student." }
func (OpenAbsenceList) SchemaDescription() string    { return "Days away per student." }

// ApiKeyHeader is not required, so that a request without a key gets the same answer as one with a wrong key (NFR-003).
type ApiKeyHeader struct { //nolint:revive // Huma reads an embedded struct only when it is exported
	Token string `header:"X-API-Key" maxLength:"200" pattern:"^[^\\x00-\\x1f]*$" doc:"The key of a school."`
}

func (h *ApiKeyHeader) token() string { return h.Token }

// OpenClassPath names a class of the key's school.
type OpenClassPath struct {
	Class value.ID `path:"classGroupId" format:"uuid" maxLength:"36" doc:"Class ID. A class of another school is not found."`
}

// OpenPeriod is a span of days, both included.
type OpenPeriod struct {
	From value.Date `query:"from" required:"true" format:"date" maxLength:"10" doc:"First day."`
	To   value.Date `query:"to" required:"true" format:"date" maxLength:"10" doc:"Last day, at most 366 days later."`
}

func (p OpenPeriod) period() domain.Period { return domain.Period{From: p.From, To: p.To} }

type (
	openDaysInput struct {
		ApiKeyHeader
		OpenPeriod
	}
	openStudentsInput struct {
		ApiKeyHeader
		OpenClassPath
	}
	openAbsencesInput struct {
		ApiKeyHeader
		OpenClassPath
		OpenPeriod
	}
)

// limits protect the open API (NFR-002). They live in one process, so several instances together allow more.
type limits struct{ keys, failures *server.RollingLimit }

func newLimits() limits {
	return limits{keys: server.NewRollingLimit(120, time.Minute), failures: server.NewRollingLimit(30, time.Minute)}
}

func tooMany(wait time.Duration) error {
	//nolint:wrapcheck // our own problem, with a header
	return huma.ErrorWithHeaders(app.Refusal(429, "rate-limited", "Terlalu banyak permintaan. Coba lagi sebentar."), map[string][]string{"Retry-After": {server.RetryAfter(wait)}})
}

// bearer is the input of an operation that takes a key.
type bearer[I any] interface {
	*I
	token() string
}

const openKey = "openKey"

func declareOpenKey(api huma.API) {
	components := api.OpenAPI().Components
	if components.SecuritySchemes == nil {
		components.SecuritySchemes = map[string]*huma.SecurityScheme{}
	}
	components.SecuritySchemes[openKey] = &huma.SecurityScheme{Type: "apiKey", In: "header", Name: "X-API-Key", Description: "A key a school made for one receiver. It reads that school only."}
}

// open registers an operation of the open API, which runs with the records of the key's school.
func open[I any, P bearer[I], D, T any](c app.Contracts, h Handler, data domain.Data, op huma.Operation, read func(context.Context, application.Records, P) (D, error), show func(D) T) {
	op.Method, op.Security, op.Metadata = "GET", []map[string][]string{{openKey: {}}}, map[string]any{app.Public: true}
	op.Description += " Problems: key-invalid, key-lacks-data, rate-limited, integration-unavailable."
	app.Handle(c, "global", "integration.open.read", op, func(ctx context.Context, in *I) (*app.PrivateBody[T], error) {
		if h.reader == nil {
			return nil, errNoDatabase
		}
		since := h.reader.Clock.Now()
		key, err := h.admit(ctx, P(in).token(), since)
		if err != nil {
			return nil, err
		}
		out, err := application.Read(ctx, h.reader, key, data, func(ctx context.Context, r application.Records) (D, error) { return read(ctx, r, in) })
		status := 200
		if err != nil {
			err = problem(err)
			status = statusOf(err)
		}
		// Without the line in the log nobody could tell what a key read, so then it reads nothing (FR-006).
		if failure := h.reader.Log(ctx, key, op.OperationID, status, since); failure != nil {
			return nil, problem(failure)
		}
		if err != nil {
			return nil, err
		}
		return app.Private(show(out)), nil
	})
}

// admit finds the key of a request and counts it. Only wrong keys count against an address, so a right one keeps working when
// somebody else behind the same address guesses.
func (h Handler) admit(ctx context.Context, token string, now time.Time) (domain.Key, error) {
	key, err := h.reader.Admit(ctx, token)
	if errors.Is(err, domain.ErrInvalidKey) {
		if wait := h.limits.failures.Take(now, server.PeerKey(server.ClientIP(ctx).String())); wait > 0 {
			return key, tooMany(wait)
		}
	}
	if err != nil {
		return key, problem(err)
	}
	if wait := h.limits.keys.Take(now, key.ID.String()); wait > 0 {
		return key, tooMany(wait)
	}
	return key, nil
}

func statusOf(err error) int {
	if p, ok := errors.AsType[huma.StatusError](err); ok {
		return p.GetStatus()
	}
	return 500
}

func (h Handler) openContracts(c app.Contracts) {
	if c.Global != nil {
		declareOpenKey(c.Global)
	}
	open(c, h, domain.Classes, huma.Operation{
		OperationID: "readOpenSchool", Path: "/open/school", Summary: "Read the school of a key", Description: "Its name, kind and current semester.",
	}, func(ctx context.Context, r application.Records, _ *ApiKeyHeader) (domain.School, error) {
		return r.School(ctx)
	}, func(s domain.School) OpenSchool { return OpenSchool(s) })
	open(c, h, domain.Classes, huma.Operation{
		OperationID: "listOpenClassGroups", Path: "/open/class-groups", Summary: "List the classes", Description: "Of this school year, in the school's order.",
	}, func(ctx context.Context, r application.Records, _ *ApiKeyHeader) ([]domain.ClassGroup, error) {
		return r.ClassGroups(ctx)
	}, func(all []domain.ClassGroup) OpenClassGroupList {
		return OpenClassGroupList{each(all, func(g domain.ClassGroup) OpenClassGroup { return OpenClassGroup(g) })}
	})
	open(c, h, domain.Classes, huma.Operation{
		OperationID: "listOpenSchoolDays", Path: "/open/school-days", Summary: "List the school days of a period", Description: "Weekends and holidays are left out.",
	}, func(ctx context.Context, r application.Records, in *openDaysInput) (domain.SchoolDays, error) {
		if err := in.period().Check(); err != nil {
			return domain.SchoolDays{}, err
		}
		return r.SchoolDays(ctx, in.period())
	}, func(d domain.SchoolDays) OpenSchoolDays { return OpenSchoolDays(d) })
	open(c, h, domain.Students, huma.Operation{
		OperationID: "listOpenStudents", Path: "/open/class-groups/{classGroupId}/students", Summary: "List the students of a class", Description: "Who is in the class today.",
	}, func(ctx context.Context, r application.Records, in *openStudentsInput) ([]domain.Student, error) {
		return r.Students(ctx, in.Class)
	}, func(all []domain.Student) OpenStudentList {
		return OpenStudentList{each(all, func(s domain.Student) OpenStudent { return OpenStudent(s) })}
	})
	open(c, h, domain.Attendance, huma.Operation{
		OperationID: "listOpenAbsences", Path: "/open/class-groups/{classGroupId}/absences", Summary: "Count days away per student", Description: "In a period, for one class.",
	}, func(ctx context.Context, r application.Records, in *openAbsencesInput) ([]domain.Absence, error) {
		if err := in.period().Check(); err != nil {
			return nil, err
		}
		return r.Absences(ctx, in.Class, in.period())
	}, func(all []domain.Absence) OpenAbsenceList {
		return OpenAbsenceList{each(all, func(a domain.Absence) OpenAbsence {
			return OpenAbsence{a.Student, a.Sick, a.Excused, a.Unexcused, a.Complete}
		})}
	})
}
