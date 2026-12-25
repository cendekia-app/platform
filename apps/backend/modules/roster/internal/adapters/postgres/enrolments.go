package postgres

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	"github.com/cendekia-app/platform/apps/backend/modules/people"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

type EnrolmentStore struct {
	*GroupStore
	Audit audit.Service
}

const enrolmentColumns = `e.id,e.student_id,e.semester_id,p.class_group_id,p.effective_from,e.version,e.ended_on,coalesce(e.end_reason,'')`

// effectivePlacement picks the current class on $1, falling back to the last
// effective placement or the first scheduled one if enrolment has yet to start.
const effectivePlacement = ` FROM enrolment e JOIN LATERAL (
 SELECT * FROM placement_span x WHERE x.unit_id=e.unit_id AND x.enrolment_id=e.id
 ORDER BY ($1 BETWEEN x.effective_from AND x.through_day) DESC,
 (x.effective_from <= $1 AND (e.ended_on IS NULL OR x.effective_from<e.ended_on)) DESC,
 CASE WHEN x.effective_from>$1 THEN x.effective_from END ASC NULLS LAST,x.revision DESC LIMIT 1
 ) p ON true`

func (s *EnrolmentStore) List(ctx context.Context, f application.EnrolmentQuery) ([]domain.Enrolment, error) {
	var result []domain.Enrolment
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		if f.Semester == (value.ID{}) {
			err := q.db.QueryRow(ctx, `SELECT s.id FROM semester s JOIN school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id)
 WHERE s.unit_id=$1 AND y.status='active' AND $2 BETWEEN s.starts_on AND s.ends_on`, unit, f.On).Scan(&f.Semester)
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNoCurrentSemester
			}
			if err != nil {
				return fmt.Errorf("resolve semester: %w", err)
			}
		}
		rows, err := q.db.Query(ctx, `SELECT `+enrolmentColumns+effectivePlacement+`
 WHERE e.unit_id=$2 AND e.semester_id=$3 AND ($4='' OR e.status=$4)
 AND ($5::uuid IS NULL OR p.class_group_id=$5)
 AND ($6 OR (p.class_group_id=ANY($7::uuid[]) AND $1 BETWEEN p.effective_from AND p.through_day))`,
			f.On, unit, f.Semester, f.Status, optionalID(f.Group), f.All, f.Allowed)
		if err != nil {
			return fmt.Errorf("list enrolments: %w", err)
		}
		result, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Enrolment])
		if err != nil {
			return fmt.Errorf("collect enrolments: %w", err)
		}
		return nil
	})
	return result, err
}

func (s *EnrolmentStore) History(ctx context.Context, student value.ID) ([]domain.Placement, error) {
	var result []domain.Placement
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		rows, err := q.db.Query(ctx, `SELECT p.id,p.enrolment_id,p.class_group_id,y.name,g.name,p.reason,s.number,p.effective_from,p.through_day
 FROM placement_span p JOIN semester s ON (s.unit_id,s.id)=(p.unit_id,p.semester_id)
 JOIN school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id)
 JOIN class_group g ON (g.unit_id,g.id)=(p.unit_id,p.class_group_id)
 WHERE p.unit_id=$1 AND p.student_id=$2 ORDER BY p.effective_from DESC,p.id DESC`, unit, student)
		if err != nil {
			return fmt.Errorf("class history: %w", err)
		}
		result, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Placement])
		if err != nil {
			return fmt.Errorf("collect history: %w", err)
		}
		return nil
	})
	return result, err
}

func optionalID(id value.ID) *value.ID {
	if id == (value.ID{}) {
		return nil
	}
	return &id
}

// loadEnrolment reads the latest revision for move validation, including planned moves.
func loadEnrolment(ctx context.Context, q *Queries, id value.ID) (domain.Enrolment, error) {
	return scanEnrolment(q.db.QueryRow(ctx, `SELECT `+enrolmentColumns+` FROM enrolment e JOIN placement p
 ON (p.unit_id,p.enrolment_id)=(e.unit_id,e.id) WHERE e.unit_id=tenancy.current_unit() AND e.id=$1 ORDER BY p.revision DESC LIMIT 1`, id))
}

func effectiveEnrolment(ctx context.Context, q *Queries, id value.ID, on value.Date) (domain.Enrolment, error) {
	return scanEnrolment(q.db.QueryRow(ctx, `SELECT `+enrolmentColumns+effectivePlacement+`
 WHERE e.unit_id=tenancy.current_unit() AND e.id=$2`, on, id))
}

func scanEnrolment(row pgx.Row) (domain.Enrolment, error) {
	var r domain.Enrolment
	err := row.Scan(&r.ID, &r.Student, &r.Semester, &r.Group, &r.From, &r.Version, &r.Ended, &r.Reason)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, domain.ErrNotFound
	}
	if err != nil {
		return r, fmt.Errorf("load enrolment: %w", err)
	}
	return r, nil
}

func validatePlacement(ctx context.Context, q *Queries, c application.EnrolmentChange, r domain.Enrolment) error {
	var period domain.Period
	var year value.ID
	var group domain.ClassGroup
	err := q.db.QueryRow(ctx, `SELECT s.starts_on,s.ends_on,s.school_year_id,g.school_year_id,g.archived_at IS NOT NULL
 FROM semester s JOIN class_group g ON g.unit_id=s.unit_id
 WHERE s.unit_id=tenancy.current_unit() AND s.id=$1 AND g.id=$2`, r.Semester, c.Group).Scan(&period.Start, &period.End, &year, &group.SchoolYearID, &group.Archived)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("validate placement: %w", err)
	}
	if r.Group == c.Group {
		return domain.ErrPlacementDate
	}
	return domain.CheckPlacement(period, year, group, c.From, r.From)
}

func (s *EnrolmentStore) Change(ctx context.Context, c application.EnrolmentChange, lookup func(value.ID) (people.StudentInfo, error)) (application.EnrolmentRow, error) {
	var row application.EnrolmentRow
	scope, ok := tenancy.From(ctx)
	if !ok || !scope.Write || scope.Unit == (value.ID{}) {
		return row, tenancy.ErrForbidden
	}
	err := inTx(ctx, s.pool, func(q *Queries, unit value.ID) error {
		if err := lockGroups(ctx, q, unit); err != nil {
			return err
		}
		today := value.Today(s.clock)
		r, replay, hash, err := loadChange(ctx, q, c, today)
		if err != nil {
			return err
		}
		row.Info, err = lookup(r.Student)
		if err != nil {
			return err
		}
		if replay {
			row.Enrolment = r
			return nil
		}
		if err := openSemester(ctx, q, r.Semester); err != nil {
			return err
		}
		row.Enrolment, err = s.apply(ctx, q, c, r, row.Info.Status, today)
		if err != nil || c.Key == "" {
			return err
		}
		response, err := json.Marshal(row.ID)
		if err != nil {
			return fmt.Errorf("encode enrolment ID: %w", err)
		}
		n, err := q.SaveKey(ctx, SaveKeyParams{Key: c.Key, RequestHash: hash, StatusCode: 201, Response: response})
		if err != nil {
			return fmt.Errorf("remember enrolment: %w", err)
		}
		if n != 1 {
			return domain.ErrIdempotencyKeyReused
		}
		return nil
	})
	return row, err
}

// openSemester refuses placements in a school year that was closed (0028 FR-008).
func openSemester(ctx context.Context, q *Queries, id value.ID) error {
	var closed bool
	err := q.db.QueryRow(ctx, `SELECT y.status='closed' FROM semester s JOIN school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id)
 WHERE s.unit_id=tenancy.current_unit() AND s.id=$1`, id).Scan(&closed)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("check school year: %w", err)
	}
	if closed {
		return domain.ErrSchoolYearClosed
	}
	return nil
}

func loadChange(ctx context.Context, q *Queries, c application.EnrolmentChange, today value.Date) (domain.Enrolment, bool, []byte, error) {
	if c.Note != "" {
		r, err := effectiveEnrolment(ctx, q, c.ID, today)
		return r, false, nil, err
	}
	if c.Key == "" {
		r, err := loadEnrolment(ctx, q, c.ID)
		return r, false, nil, err
	}
	r := domain.Enrolment{ID: value.NewID(), Student: c.Student, Semester: c.Semester}
	hash := sha256.Sum256([]byte("enrol:" + c.Student.String() + c.Semester.String() + c.Group.String() + c.From.String()))
	key, err := q.FindKey(ctx, c.Key)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, false, hash[:], nil
	}
	if err != nil {
		return r, false, nil, fmt.Errorf("find enrolment key: %w", err)
	}
	if !bytes.Equal(hash[:], key.RequestHash) {
		return r, false, nil, domain.ErrIdempotencyKeyReused
	}
	if err := json.Unmarshal(key.Response, &r.ID); err != nil {
		return r, false, nil, fmt.Errorf("read enrolment ID: %w", err)
	}
	r, err = effectiveEnrolment(ctx, q, r.ID, today)
	return r, true, nil, err
}

func (s *EnrolmentStore) apply(ctx context.Context, q *Queries, c application.EnrolmentChange, r domain.Enrolment, status string, today value.Date) (domain.Enrolment, error) {
	if r.Version != c.Version {
		return r, domain.ErrVersionMismatch
	}
	if r.Ended != nil {
		return r, domain.ErrEnded
	}
	if c.Note != "" {
		r.Ended = &today
		r.Reason = "entered_in_error"
		r.Version++
		return r, s.end(ctx, q, r, c.Note, nil)
	}
	if status != "active" {
		return r, domain.ErrInactiveStudent
	}
	if err := validatePlacement(ctx, q, c, r); err != nil {
		return r, err
	}
	previous := r.Group
	r.Group = c.Group
	r.From = c.From
	r.Version++
	kind := "moved"
	if r.Version == 1 {
		kind = "enrolled"
		tag, err := q.db.Exec(ctx, `INSERT INTO enrolment(id,student_id,semester_id) VALUES ($1,$2,$3)
 ON CONFLICT(unit_id,student_id,semester_id) DO NOTHING`, r.ID, r.Student, r.Semester)
		if err != nil {
			return r, fmt.Errorf("insert enrolment: %w", err)
		}
		if tag.RowsAffected() != 1 {
			return r, domain.ErrAlreadyEnrolled
		}
	} else if err := advance(ctx, q, r); err != nil {
		return r, err
	}
	if err := s.place(ctx, q, r, previous, kind, nil, ""); err != nil {
		return r, err
	}
	if kind == "moved" && r.From.After(today) {
		return effectiveEnrolment(ctx, q, r.ID, today)
	}
	return r, nil
}

func advance(ctx context.Context, q *Queries, r domain.Enrolment) error {
	_, err := q.db.Exec(ctx, `UPDATE enrolment SET version=version+1,status='active',ended_on=NULL,end_reason=NULL,ended_by_entry_id=NULL
 WHERE id=$1 AND unit_id=tenancy.current_unit()`, r.ID)
	if err != nil {
		return fmt.Errorf("advance enrolment: %w", err)
	}
	return nil
}

func (s *EnrolmentStore) place(ctx context.Context, q *Queries, r domain.Enrolment, previous value.ID, kind string, exit *value.Date, reason string) error {
	scope, _ := tenancy.From(ctx)
	actor := scope.Subject
	if kind == "reopened" {
		actor = "system"
	}
	_, err := q.db.Exec(ctx, `INSERT INTO placement(id,enrolment_id,class_group_id,effective_from,recorded_by,revision,previous_end,previous_reason)
 VALUES ($1,$2,$3,$4,$5,$6,$7,nullif($8,''))`, value.NewID(), r.ID, r.Group, r.From, actor, r.Version, exit, reason)
	if err != nil {
		return fmt.Errorf("append placement: %w", err)
	}
	return s.notify(ctx, q, r, kind, r.From, optionalID(previous), &r.Group)
}

func (s *EnrolmentStore) end(ctx context.Context, q *Queries, r domain.Enrolment, note string, entry *value.ID) error {
	_, err := q.db.Exec(ctx, `UPDATE enrolment SET status='ended',ended_on=$2,end_reason=$3,ended_by_entry_id=$4,
 cancellation_note=nullif($5,''),version=version+1 WHERE id=$1 AND unit_id=tenancy.current_unit()`, r.ID, r.Ended, r.Reason, entry, note)
	if err != nil {
		return fmt.Errorf("end enrolment: %w", err)
	}
	return s.notify(ctx, q, r, "ended", *r.Ended, &r.Group, nil)
}

func (s *EnrolmentStore) notify(ctx context.Context, q *Queries, r domain.Enrolment, kind string, on value.Date, from, to *value.ID) error {
	tx, ok := q.db.(pgx.Tx)
	if !ok || s.Audit == nil {
		return application.ErrAudit
	}
	scope, _ := tenancy.From(ctx)
	action := map[string]string{"enrolled": "create", "moved": "move", "ended": "cancel", "reopened": "reopen"}[kind]
	if kind == "ended" && r.Reason != "entered_in_error" {
		action = "end"
	}
	change := audit.Change{Field: "classGroupId"}
	if from != nil {
		change.Old = json.RawMessage(`"` + from.String() + `"`)
	}
	if to != nil {
		change.New = json.RawMessage(`"` + to.String() + `"`)
	}
	if err := s.Audit.Record(ctx, tx, audit.Entry{Action: "roster.enrolment." + action, TargetType: "roster.enrolment", TargetID: r.ID, Changes: []audit.Change{change}}); err != nil {
		return application.ErrAudit
	}
	e, err := event.New("roster.enrolment_changed", scope.Unit, s.clock.Now(), map[string]any{"enrolmentId": r.ID, "unitId": scope.Unit, "studentId": r.Student, "semesterId": r.Semester, "change": kind, "effectiveOn": on, "fromClassGroupId": from, "toClassGroupId": to})
	if err != nil {
		return fmt.Errorf("enrolment change: %w", err)
	}
	return event.Publish(ctx, tx, "roster", e)
}
