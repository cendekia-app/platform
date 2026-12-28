package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/roster/internal/domain"
)

// holdRoster keeps years and placements still until a writing transaction ends. A read takes no lock.
func holdRoster(ctx context.Context, tx pgx.Tx) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit == (value.ID{}) {
		return tenancy.ErrForbidden
	}
	if !scope.Write {
		return nil
	}
	return lockGroups(ctx, New(tx), scope.Unit)
}

// FeeYear reads a school year and its semesters in the caller's transaction.
func FeeYear(ctx context.Context, tx pgx.Tx, year value.ID) (application.FeeYear, error) {
	out := application.FeeYear{ID: year}
	if err := holdRoster(ctx, tx); err != nil {
		return out, err
	}
	err := tx.QueryRow(ctx, `SELECT name,starts_on,ends_on,status,version FROM roster.school_year WHERE id=$1 AND unit_id=tenancy.current_unit()`, year).
		Scan(&out.Name, &out.StartsOn, &out.EndsOn, &out.Status, &out.Revision)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, domain.ErrNotFound
	}
	if err != nil {
		return out, fmt.Errorf("read fee year: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT starts_on,ends_on FROM roster.semester WHERE school_year_id=$1 AND unit_id=tenancy.current_unit() ORDER BY number`, year)
	if err != nil {
		return out, fmt.Errorf("read fee semesters: %w", err)
	}
	out.Semesters, err = pgx.CollectRows(rows, pgx.RowToStructByPos[application.FeeSemester])
	if err != nil {
		return out, fmt.Errorf("read fee semesters: %w", err)
	}
	return out, nil
}

// A placement that only the semester's end closed still holds through the break, until the next semester starts. An exit, a
// move or a semester that began without the student ends it. The first year a unit records says nothing about who is new:
// everyone in it arrives in the system together, so their admission year stays unknown.
const feePlacements = `SELECT wanted.student,p.known,p.active,p.grade_level_id,p.class,p.revision,p.since,p.admission,p.unknown
FROM unnest($2::uuid[]) AS wanted(student) CROSS JOIN LATERAL (
WITH spans AS (
 SELECT p.class_group_id,p.effective_from,p.through_day,p.revision,s.number,s.ends_on,e.ended_on
 FROM roster.placement_span p JOIN roster.semester s ON (s.unit_id,s.id)=(p.unit_id,p.semester_id)
 JOIN roster.enrolment e ON (e.unit_id,e.id)=(p.unit_id,p.enrolment_id)
 WHERE p.unit_id=(SELECT tenancy.current_unit()) AND p.student_id=wanted.student AND s.school_year_id=$1 AND p.through_day>=p.effective_from
), latest AS (
 SELECT * FROM spans WHERE effective_from<=$3 ORDER BY number DESC,effective_from DESC,revision DESC LIMIT 1
), years AS (
 SELECT DISTINCT y.id,y.starts_on
 FROM roster.enrolment e JOIN roster.semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
 JOIN roster.school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id)
 WHERE e.unit_id=(SELECT tenancy.current_unit()) AND e.student_id=wanted.student AND e.end_reason IS DISTINCT FROM 'entered_in_error'
), admission AS (
 SELECT id,NOT EXISTS(SELECT FROM roster.enrolment e JOIN roster.semester s ON (s.unit_id,s.id)=(e.unit_id,e.semester_id)
  JOIN roster.school_year y ON (y.unit_id,y.id)=(s.unit_id,s.school_year_id)
  WHERE e.unit_id=(SELECT tenancy.current_unit()) AND e.end_reason IS DISTINCT FROM 'entered_in_error' AND y.starts_on<years.starts_on) AS unknown
 FROM years ORDER BY starts_on LIMIT 1
)
SELECT EXISTS(SELECT FROM years) AS known,
 coalesce(l.through_day>=$3 OR (l.through_day=l.ends_on AND (l.ended_on IS NULL OR $3<l.ended_on) AND $3<=y.ends_on AND NOT EXISTS(
  SELECT FROM roster.semester n WHERE n.unit_id=y.unit_id AND n.school_year_id=y.id AND n.number>l.number AND n.starts_on<=$3)),false) AS active,
 g.grade_level_id,coalesce(g.name,'') AS class,coalesce(l.revision,0) AS revision,(SELECT min(effective_from) FROM spans) AS since,
 a.id AS admission,coalesce(a.unknown,true) AS unknown
FROM roster.school_year y LEFT JOIN latest l ON true
LEFT JOIN roster.class_group g ON g.unit_id=y.unit_id AND g.id=l.class_group_id
LEFT JOIN admission a ON true
WHERE y.unit_id=(SELECT tenancy.current_unit()) AND y.id=$1
) p`

// FeePlacement reads where one student stands in a school year on a day.
func FeePlacement(ctx context.Context, tx pgx.Tx, year, student value.ID, on value.Date) (application.FeePlacement, error) {
	found, err := FeePlacements(ctx, tx, year, []value.ID{student}, on)
	if err != nil {
		return application.FeePlacement{}, err
	}
	out, ok := found[student]
	if !ok {
		return out, domain.ErrNotFound
	}
	return out, nil
}

// FeePlacements reads where each student stands, in one trip to the database. A student the year does not know is left out.
func FeePlacements(ctx context.Context, tx pgx.Tx, year value.ID, students []value.ID, on value.Date) (map[value.ID]application.FeePlacement, error) {
	if err := holdRoster(ctx, tx); err != nil {
		return nil, err
	}
	found := make(map[value.ID]application.FeePlacement, len(students))
	rows, err := tx.Query(ctx, feePlacements, year, students, on)
	if err != nil {
		return nil, fmt.Errorf("read fee placements: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		student, out, known, err := scanFeePlacement(rows, year)
		if err != nil {
			return nil, err
		}
		if known {
			found[student] = out
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read fee placements: %w", err)
	}
	return found, nil
}

func scanFeePlacement(row pgx.Row, year value.ID) (student value.ID, out application.FeePlacement, known bool, err error) {
	var unknown bool
	var grade, admission *value.ID
	var from *value.Date
	err = row.Scan(&student, &known, &out.Active, &grade, &out.ClassGroupName, &out.Revision, &from, &admission, &unknown)
	if err != nil {
		return student, out, false, fmt.Errorf("read fee placement: %w", err)
	}
	if grade != nil {
		out.GradeLevelID = *grade
	}
	if from != nil {
		out.EnrolledOn = *from
	}
	out.Admission = "unknown"
	switch {
	case admission == nil || unknown && *admission == year:
	case *admission == year:
		out.Admission, out.AdmissionYearID = "first_admission", *admission
	default:
		out.Admission = "returning"
		if !unknown {
			out.AdmissionYearID = *admission
		}
	}
	return student, out, known, nil
}

// FeeCandidates lists the students placed at any time in a school year, in the given classes or in all of them, by ID.
func FeeCandidates(ctx context.Context, tx pgx.Tx, year value.ID, classes []value.ID, limit int32) ([]value.ID, error) {
	if err := holdRoster(ctx, tx); err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT DISTINCT p.student_id FROM roster.placement_span p
 JOIN roster.semester s ON (s.unit_id,s.id)=(p.unit_id,p.semester_id)
 WHERE p.unit_id=tenancy.current_unit() AND s.school_year_id=$1 AND p.through_day>=p.effective_from
 AND (cardinality($2::uuid[])=0 OR p.class_group_id=ANY($2)) ORDER BY p.student_id LIMIT $3`, year, append([]value.ID{}, classes...), limit)
	if err != nil {
		return nil, fmt.Errorf("list fee candidates: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[value.ID])
	if err != nil {
		return nil, fmt.Errorf("list fee candidates: %w", err)
	}
	return out, nil
}
