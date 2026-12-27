package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/administration/internal/domain"
)

const graduationFields = `g.id,g.school_year_id,g.year_name,g.decided_on,g.class_ids,g.subjects,g.state,g.reason,coalesce(g.number,''),g.revision,g.issued_on,g.head,g.version`

func graduationInto(g *d.Graduation) []any {
	return []any{&g.ID, &g.SchoolYear, &g.YearName, &g.DecidedOn, &g.Classes, &g.Subjects, &g.State, &g.Reason, &g.Number, &g.Revision, &g.IssuedOn, &g.Head, &g.Version}
}

func (s session) Graduations(ctx context.Context) ([]a.GraduationLine, error) {
	return db.List(ctx, s.tx, "read graduations", `SELECT `+graduationFields+`,
 (SELECT count(*) FROM administration.graduate p WHERE (p.unit_id,p.graduation_id)=(g.unit_id,g.id)),
 (SELECT count(*) FROM administration.graduate p WHERE (p.unit_id,p.graduation_id)=(g.unit_id,g.id) AND p.graduated)
 FROM administration.graduation g WHERE g.unit_id=`+db.ReadableUnit+` ORDER BY g.decided_on DESC LIMIT 100`, nil, func(row pgx.CollectableRow) (a.GraduationLine, error) {
		var l a.GraduationLine
		err := row.Scan(append(graduationInto(&l.Graduation), &l.Total, &l.Passed)...)
		return l, db.Doing("scan graduation", err)
	})
}

func (s session) graduation(ctx context.Context, rest string, arg value.ID) (d.Graduation, error) {
	return first(db.List(ctx, s.tx, "read graduation", `SELECT `+graduationFields+` FROM administration.graduation g WHERE g.unit_id=`+db.ReadableUnit+rest, []any{arg}, func(row pgx.CollectableRow) (d.Graduation, error) {
		var g d.Graduation
		err := row.Scan(graduationInto(&g)...)
		return g, db.Doing("scan graduation", err)
	}))
}

// graduates lists the pupils of a graduation, or only one of them.
func (s session) graduates(ctx context.Context, graduation, only value.ID) ([]d.Graduate, error) {
	return db.List(ctx, s.tx, "read graduates", `SELECT pupil,graduated,marks,coalesce(letter_number,''),coalesce(transcript_number,''),coalesce(diploma_number,'')
 FROM administration.graduate WHERE unit_id=`+db.ReadableUnit+` AND graduation_id=$1 AND ($2::uuid=`+nobody+` OR student_id=$2) ORDER BY position`, []any{graduation, only}, func(row pgx.CollectableRow) (d.Graduate, error) {
		var p d.Graduate
		err := row.Scan(&p.Pupil, &p.Graduated, &p.Marks, &p.LetterNumber, &p.TranscriptNumber, &p.Diploma)
		return p, db.Doing("scan graduate", err)
	})
}

func (s session) Graduation(ctx context.Context, id value.ID, lock bool) (d.Graduation, error) {
	rest := ` AND g.id=$1`
	if lock {
		rest += ` FOR UPDATE`
	}
	g, err := s.graduation(ctx, rest, id)
	if err == nil {
		g.Pupils, err = s.graduates(ctx, id, value.ID{})
	}
	return g, err
}

func (s session) GraduationOf(ctx context.Context, student value.ID) (d.Graduation, error) {
	g, err := s.graduation(ctx, ` AND g.state='issued' AND EXISTS (SELECT FROM administration.graduate p WHERE (p.unit_id,p.graduation_id)=(g.unit_id,g.id) AND p.student_id=$1 AND p.graduated)
 ORDER BY g.decided_on DESC LIMIT 1`, student)
	if err == nil {
		g.Pupils, err = s.graduates(ctx, g.ID, student)
	}
	return g, err
}

func (s session) AddGraduation(ctx context.Context, g d.Graduation, by value.ID, key string) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add graduation", `INSERT INTO administration.graduation(id,school_year_id,year_name,decided_on,class_ids,subjects,created_by,submission_key)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT DO NOTHING`, g.ID, g.SchoolYear, g.YearName, g.DecidedOn, g.Classes, g.Subjects, by, key)
	if err != nil {
		return g.ID, false, err
	}
	if n > 0 {
		return g.ID, true, s.setGraduates(ctx, g)
	}
	var id value.ID
	err = s.tx.QueryRow(ctx, `SELECT id FROM administration.graduation WHERE unit_id=tenancy.current_unit() AND created_by=$1 AND submission_key=$2`, by, key).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return id, false, d.ErrYearTaken
	}
	return id, false, db.Doing("find what the key added", err)
}

func (s session) SaveGraduation(ctx context.Context, g d.Graduation) error {
	n, err := s.tx.Run(ctx, "save graduation", `UPDATE administration.graduation SET school_year_id=$2,year_name=$3,decided_on=$4,class_ids=$5,subjects=$6,state=$7,reason=$8,
 number=nullif($9,''),revision=$10,issued_on=$11,head=$12,version=$13 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$13-1`,
		g.ID, g.SchoolYear, g.YearName, g.DecidedOn, g.Classes, g.Subjects, g.State, g.Reason, g.Number, g.Revision, g.IssuedOn, g.Head, g.Version)
	if err := saved(n, yearTaken(err), g.Version); err != nil {
		return err
	}
	return s.setGraduates(ctx, g)
}

// setGraduates writes the list in one statement. Pupils who are no longer in it go.
func (s session) setGraduates(ctx context.Context, g d.Graduation) error {
	type line struct {
		Student    value.ID `json:"student_id"`
		Pupil      d.Pupil  `json:"pupil"`
		Graduated  *bool    `json:"graduated"`
		Marks      []*int32 `json:"marks"`
		Letter     string   `json:"letter_number"`
		Transcript string   `json:"transcript_number"`
		Diploma    string   `json:"diploma_number"`
	}
	lines, ids := make([]line, len(g.Pupils)), make([]value.ID, len(g.Pupils))
	for i, p := range g.Pupils {
		ids[i] = p.ID
		lines[i] = line{Student: p.ID, Pupil: p.Pupil, Graduated: p.Graduated, Marks: p.Marks, Letter: p.LetterNumber, Transcript: p.TranscriptNumber, Diploma: p.Diploma}
	}
	list, err := json.Marshal(lines)
	if err != nil {
		return db.Doing("save graduates", err)
	}
	if _, err := s.tx.Run(ctx, "remove graduates", `DELETE FROM administration.graduate WHERE unit_id=tenancy.current_unit() AND graduation_id=$1 AND student_id<>ALL($2::uuid[])`, g.ID, ids); err != nil {
		return err
	}
	_, err = s.tx.Run(ctx, "save graduates", `INSERT INTO administration.graduate(graduation_id,student_id,position,pupil,graduated,marks,letter_number,transcript_number,diploma_number)
 SELECT $1,student_id,ord,pupil,graduated,marks,nullif(letter_number,''),nullif(transcript_number,''),nullif(diploma_number,'')
 FROM ROWS FROM (jsonb_to_recordset($2::jsonb) AS (student_id uuid,pupil jsonb,graduated boolean,marks integer[],letter_number text,transcript_number text,diploma_number text))
  WITH ORDINALITY AS x(student_id,pupil,graduated,marks,letter_number,transcript_number,diploma_number,ord)
 ON CONFLICT (unit_id,graduation_id,student_id) DO UPDATE SET position=excluded.position,pupil=excluded.pupil,graduated=excluded.graduated,marks=excluded.marks,
 letter_number=excluded.letter_number,transcript_number=excluded.transcript_number,diploma_number=excluded.diploma_number`, g.ID, list)
	return err
}
