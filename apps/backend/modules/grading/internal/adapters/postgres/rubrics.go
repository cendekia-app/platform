package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/grading/internal/domain"
)

// Uses runs on the caller's transaction, under the caller's tenant scope: grading's own, or that of the module whose work
// carries the rubric.
type Uses struct{ Tx pgx.Tx }

// Put copies the rubric onto the work, or takes it off with a zero rubric. most is what the work is worth and scored
// says the owner holds a score already. Either way it is refused once a score was given.
func (u Uses) Put(ctx context.Context, work d.Work, rubric value.ID, most int32, label string, scored bool) error {
	var chosen bool
	if err := u.Tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM grading.rubric_mark WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=$2 AND part_id=$3 AND levels IS NOT NULL)`,
		work.Kind, work.ID, work.Part).Scan(&chosen); err != nil {
		return db.Doing("check rubric scores", err)
	}
	if chosen || scored {
		return d.ErrRubricScored
	}
	if rubric == (value.ID{}) {
		_, err := u.Tx.Exec(ctx, `DELETE FROM grading.rubric_use WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=$2 AND part_id=$3`, work.Kind, work.ID, work.Part)
		return db.Doing("take rubric off", err)
	}
	r, err := findRubric(ctx, u.Tx, rubric, false)
	switch {
	case err != nil:
		return err
	case r.Retired:
		return d.ErrRubricRetired
	case d.Most(r.Criteria) != most:
		return d.ErrRubricPoints
	}
	_, err = u.Tx.Exec(ctx, `INSERT INTO grading.rubric_use(kind,work_id,part_id,label,criteria) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,kind,work_id,part_id) DO UPDATE SET label=excluded.label,criteria=excluded.criteria`, work.Kind, work.ID, work.Part, label, r.Criteria)
	return db.Doing("put rubric", err)
}

// unit names the unit in a read, also where the scope is read-only.
const unit = "(SELECT coalesce(tenancy.current_unit(),(tenancy.readable_units())[1]))"

// On lists the rubrics on works of one kind, with the levels chosen per pupil.
func (u Uses) On(ctx context.Context, kind string, works []value.ID) ([]d.RubricUse, error) {
	rows, err := u.Tx.Query(ctx, `SELECT u.work_id,u.part_id,u.label,u.criteria,m.student_id,m.levels FROM grading.rubric_use u
 LEFT JOIN grading.rubric_mark m ON (m.unit_id,m.kind,m.work_id,m.part_id)=(u.unit_id,u.kind,u.work_id,u.part_id) AND m.levels IS NOT NULL
 WHERE u.unit_id=`+unit+` AND u.kind=$1 AND u.work_id=ANY($2::uuid[]) ORDER BY u.work_id,u.part_id`, kind, works)
	if err != nil {
		return nil, db.Doing("read rubrics of work", err)
	}
	var out []d.RubricUse
	var use d.RubricUse
	var student *value.ID
	var levels []int32
	_, err = pgx.ForEachRow(rows, []any{&use.ID, &use.Part, &use.Label, &use.Criteria, &student, &levels}, func() error {
		if len(out) == 0 || out[len(out)-1].ID != use.ID || out[len(out)-1].Part != use.Part {
			next := use
			next.Kind, next.Levels = kind, map[value.ID][]int32{}
			out = append(out, next)
		}
		if student != nil {
			out[len(out)-1].Levels[*student] = levels
		}
		// A scan into a used slice would write over the last one.
		use.Criteria, levels = nil, nil
		return nil
	})
	return out, db.Doing("read rubrics of work", err)
}

// Keep saves the levels per pupil of one work; nil levels clear them. What was published stays until the next publication.
func (u Uses) Keep(ctx context.Context, work d.Work, levels map[value.ID][]int32) error {
	for student, chosen := range levels {
		var err error
		if chosen == nil {
			_, err = u.Tx.Exec(ctx, `UPDATE grading.rubric_mark SET levels=NULL WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=$2 AND part_id=$3 AND student_id=$4`,
				work.Kind, work.ID, work.Part, student)
		} else {
			_, err = u.Tx.Exec(ctx, `INSERT INTO grading.rubric_mark(kind,work_id,part_id,student_id,levels) VALUES($1,$2,$3,$4,$5)
 ON CONFLICT (unit_id,kind,work_id,part_id,student_id) DO UPDATE SET levels=excluded.levels`, work.Kind, work.ID, work.Part, student, chosen)
		}
		if err != nil {
			return db.Doing("keep rubric levels", err)
		}
	}
	return nil
}

// Publish freezes what the family of each pupil reads about a work.
func (u Uses) Publish(ctx context.Context, kind string, work value.ID, head d.Heading) error {
	uses, err := u.On(ctx, kind, []value.ID{work})
	if err != nil || len(uses) == 0 {
		return err
	}
	// A cleared score has nothing to read any more.
	if _, err := u.Tx.Exec(ctx, `UPDATE grading.rubric_mark SET published=NULL WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=$2 AND levels IS NULL`, kind, work); err != nil {
		return db.Doing("withdraw rubric levels", err)
	}
	for _, use := range uses {
		for student := range use.Levels {
			result, ok := use.Publish(student, head)
			if !ok {
				continue
			}
			if _, err := u.Tx.Exec(ctx, `UPDATE grading.rubric_mark SET published=$5 WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=$2 AND part_id=$3 AND student_id=$4`,
				kind, work, use.Part, student, result); err != nil {
				return db.Doing("publish rubric levels", err)
			}
		}
	}
	return nil
}

// Child reads under the family's role. A nil list of works means every one of that kind.
func (u Uses) Child(ctx context.Context, kind string, works []value.ID) ([]d.ChildResult, error) {
	rows, err := u.Tx.Query(ctx, `SELECT work_id,published FROM grading.rubric_mark
 WHERE unit_id=tenancy.family_unit() AND student_id=tenancy.family_child() AND kind=$1 AND published IS NOT NULL AND ($2::uuid[] IS NULL OR work_id=ANY($2::uuid[]))
 ORDER BY work_id DESC,part_id LIMIT 500`, kind, works)
	if err != nil {
		return nil, db.Doing("read published rubrics", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[d.ChildResult])
	return out, db.Doing("read published rubrics", err)
}

// Forget removes the copies on work that no longer exists.
func (u Uses) Forget(ctx context.Context, kind string, works []value.ID) error {
	_, err := u.Tx.Exec(ctx, `DELETE FROM grading.rubric_use WHERE unit_id=tenancy.current_unit() AND kind=$1 AND work_id=ANY($2::uuid[])`, kind, works)
	return db.Doing("forget rubrics of work", err)
}

const rubricColumns = `SELECT id,author_id,title,criteria,retired,version FROM grading.rubric WHERE unit_id=` + unit

func scanRubric(row pgx.CollectableRow) (d.Rubric, error) {
	var r d.Rubric
	return r, db.Doing("scan rubric", row.Scan(&r.ID, &r.Author, &r.Title, &r.Criteria, &r.Retired, &r.Version))
}

func readRubrics(ctx context.Context, tx pgx.Tx, query string, args ...any) ([]d.Rubric, error) {
	rows, err := tx.Query(ctx, rubricColumns+query, args...)
	if err != nil {
		return nil, db.Doing("read rubrics", err)
	}
	out, err := pgx.CollectRows(rows, scanRubric)
	return out, db.Doing("read rubrics", err)
}

func findRubric(ctx context.Context, tx pgx.Tx, id value.ID, lock bool) (d.Rubric, error) {
	query := rubricColumns + ` AND id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return d.Rubric{}, db.Doing("read rubric", err)
	}
	out, err := pgx.CollectExactlyOneRow(rows, scanRubric)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, d.ErrNotFound
	}
	return out, db.Doing("read rubric", err)
}

func (s session) Rubrics(ctx context.Context, before value.ID, limit int) ([]d.Rubric, error) {
	return readRubrics(ctx, s.tx, ` AND ($1::uuid='00000000-0000-0000-0000-000000000000' OR id<$1) ORDER BY id DESC LIMIT $2`, before, limit)
}

func (s session) Rubric(ctx context.Context, id value.ID) (d.Rubric, error) {
	return findRubric(ctx, s.tx, id, true)
}

func (s session) AddRubric(ctx context.Context, r d.Rubric, key string) (d.Rubric, bool, error) {
	tag, err := s.tx.Exec(ctx, `INSERT INTO grading.rubric(id,author_id,title,criteria,submission_key) VALUES($1,$2,$3,$4,$5) ON CONFLICT (unit_id,author_id,submission_key) DO NOTHING`,
		r.ID, r.Author, r.Title, r.Criteria, key)
	if err != nil {
		return r, false, failed("add rubric", err)
	}
	if tag.RowsAffected() == 1 {
		return r, true, nil
	}
	held, err := readRubrics(ctx, s.tx, ` AND author_id=$1 AND submission_key=$2`, r.Author, key)
	if err != nil || len(held) != 1 {
		return r, false, failed("find rubric of a key", errors.Join(err, d.ErrNotFound))
	}
	return held[0], false, nil
}

func (s session) SaveRubric(ctx context.Context, r *d.Rubric) error {
	return failed("save rubric", s.tx.QueryRow(ctx, `UPDATE grading.rubric SET title=$2,criteria=$3,retired=$4,version=version+1 WHERE unit_id=tenancy.current_unit() AND id=$1 RETURNING version`,
		r.ID, r.Title, r.Criteria, r.Retired).Scan(&r.Version))
}

func (s session) Uses() a.RubricUses { return Uses{s.tx} }
