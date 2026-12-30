package grading

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/academic"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/adapters/postgres"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
	"github.com/cendekia-app/platform/apps/backend/modules/roster"
)

// What Intake refuses.
var (
	ErrOff          = domain.ErrOff
	ErrNotFound     = domain.ErrNotFound
	ErrLocked       = domain.ErrLocked
	ErrReportLocked = domain.ErrReportLocked
	ErrNoScores     = domain.ErrNoScores
	ErrBookFull     = domain.ErrBookFull
	ErrUnavailable  = domain.ErrUnavailable
)

// Kinds of assessment.
const (
	Topic    = domain.Topic
	Semester = domain.Semester
)

type (
	// Incoming is one assessment that another module marked.
	Incoming = application.Incoming
	// FieldError names a field of Incoming a person has to change.
	FieldError = domain.FieldError
)

// Intake lets exam (0040) and learning (0041) put marks in the grade book of the signed-in teacher.
type Intake interface {
	// ReceiveIn records the marks in the caller's tenant transaction, together with the version they were read at, and
	// returns how many pupils got a score. Sending the same source again updates its assessment.
	ReceiveIn(ctx context.Context, tx pgx.Tx, in Incoming) (int, error)
}

type intake struct {
	service *application.Service
	audit   postgres.Trail
}

func (i intake) ReceiveIn(ctx context.Context, tx pgx.Tx, in Incoming) (int, error) {
	if i.service == nil || tx == nil {
		return 0, domain.ErrUnavailable
	}
	s := application.Service{School: i.service.School, Store: postgres.Store{Tx: tx, Audit: i.audit}}
	return s.Receive(ctx, in)
}

// IssuedScore is one subject of an issued report card.
type IssuedScore = application.IssuedScore

// IssuedScores serves graduation documents (0043). The caller checks who may read them and records the read.
type IssuedScores interface {
	// IssuedScores answers the latest revision of every report card, newest semester first and in report order. Subjects
	// without a score are left out.
	IssuedScores(ctx context.Context, students []value.ID) (map[value.ID][]IssuedScore, error)
}

type issued struct{ service *application.Service }

func (i issued) IssuedScores(ctx context.Context, students []value.ID) (map[value.ID][]IssuedScore, error) {
	if i.service == nil {
		return nil, domain.ErrUnavailable
	}
	return i.service.IssuedScores(ctx, students)
}

// Taught is one subject of a class with its teacher.
type Taught struct{ ID, SchoolYear, Class, Subject, Staff value.ID }

// Classroom is the Desk of a module whose work ends in the grade book: exam (0040) and learning (0041).
type Classroom struct {
	roster.Desk
	Teachers academic.Teaching `optional:"true"`
	Books    Intake            `optional:"true"`
}

// Open asks for subjects and scores besides the module's own flags.
func (c Classroom) Open(ctx context.Context, flags ...string) error {
	if err := c.Desk.Open(ctx, append([]string{academic.ReportsFlag}, flags...)...); err != nil {
		return err
	}
	if c.Teachers == nil || c.Books == nil {
		return ErrUnavailable
	}
	return nil
}

// Teaching lists who teaches what.
func (c Classroom) Teaching(ctx context.Context, f academic.TeachingFilter) ([]Taught, error) {
	rows, err := c.Teachers.Teaching(ctx, f)
	if err != nil {
		return nil, fmt.Errorf("read teaching: %w", err)
	}
	out := make([]Taught, len(rows))
	for i, r := range rows {
		out[i] = Taught{ID: r.ID, SchoolYear: r.SchoolYear, Class: r.Class, Subject: r.Subject.ID, Staff: r.Staff}
	}
	return out, nil
}

// SubjectNames tells a family what the subject of each teaching is called. It reads the plan of the school, nothing about
// a child.
func (c Classroom) SubjectNames(ctx context.Context, teaching []value.ID) (map[value.ID]string, error) {
	scope, _ := tenancy.From(ctx)
	out := make(map[value.ID]string, len(teaching))
	add := func(f academic.TeachingFilter) error {
		rows, err := c.Teachers.Teaching(tenancy.UnitOnly(ctx), f)
		if err != nil {
			return fmt.Errorf("read subjects: %w", err)
		}
		for _, r := range rows {
			out[r.ID] = r.Subject.Name
		}
		return nil
	}
	// Nearly all of it is of the class of today; the rest is from a class the child left.
	if scope.ChildClass != (value.ID{}) && len(teaching) > 0 {
		if err := add(academic.TeachingFilter{Class: scope.ChildClass}); err != nil {
			return nil, err
		}
	}
	for _, id := range teaching {
		if _, ok := out[id]; !ok {
			if err := add(academic.TeachingFilter{ID: id}); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// Send puts one assessment in the grade book within tx and returns how many marks it took.
func (c Classroom) Send(ctx context.Context, tx pgx.Tx, marks Incoming) (int, error) {
	if c.Books == nil {
		return 0, ErrUnavailable
	}
	taken, err := c.Books.ReceiveIn(ctx, tx, marks)
	if err != nil {
		return 0, fmt.Errorf("send marks: %w", err)
	}
	return taken, nil
}

// ReportMark omits descriptions and class comparisons. A homeroom teacher
// may read only cards from their class. The caller checks permission first.
type ReportMark struct {
	Day            value.Date
	Subject, Score string
}

func ReportMarks(ctx context.Context, tx db.TenantTx, student value.ID, class *value.ID, first, last value.Date) ([]ReportMark, error) {
	return db.List(ctx, tx, "read issued scores", `WITH cards AS (
 SELECT DISTINCT ON (semester_id) issued_on,class_group_id,content->'subjects' AS subjects FROM grading.report_card
 WHERE unit_id=tenancy.current_unit() AND student_id=$1 ORDER BY semester_id,revision DESC
 )
 SELECT issued_on,item->>'name',coalesce(nullif(item->>'grade',''),item->>'score')
 FROM cards CROSS JOIN LATERAL jsonb_array_elements(subjects) item
 WHERE ($2::uuid IS NULL OR class_group_id=$2) AND issued_on BETWEEN $3 AND $4
 AND (item->>'score' IS NOT NULL OR coalesce(item->>'grade','')<>'')`,
		[]any{student, class, first, last}, pgx.RowToStructByPos[ReportMark])
}

// What exam (0040) and learning (0041) see of a rubric (0096).
type (
	RubricWork        = domain.Work
	RubricUse         = domain.RubricUse
	RubricHeading     = domain.Heading
	RubricPublication = domain.Publication
	RubricResult      = domain.ChildResult
	PublishedRubric   = domain.PublishedLevels
	Judged            = domain.Judged
	Criterion         = domain.Criterion
	Level             = domain.Level
	RubricUses        = application.RubricUses
)

// The work of another module that carries a rubric.
const (
	OnAssignment = domain.OnAssignment
	OnQuestion   = domain.OnQuestion
)

// What a rubric refuses.
var (
	ErrRubricPoints  = domain.ErrRubricPoints
	ErrRubricScored  = domain.ErrRubricScored
	ErrRubricRetired = domain.ErrRubricRetired
)

// MostPoints is what a score out of 100 asks of a rubric.
const MostPoints = domain.MostPoints

// Rubrics puts rubrics on the work of the calling module, inside its own tenant transaction. The caller has checked who
// may, and audits what it writes.
func Rubrics(tx pgx.Tx) RubricUses { return postgres.Uses{Tx: tx} }

// RubricMost is the highest total the criteria give.
var RubricMost = domain.Most
