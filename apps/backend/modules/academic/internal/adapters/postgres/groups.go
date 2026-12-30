package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

func (s session) Groups(ctx context.Context, class value.ID) ([]d.Group, error) {
	rows, err := s.tx.Query(ctx, `SELECT g.id,g.class_group_id,g.division_id,g.teaching_id,g.staff_id,g.division,g.name,g.active AND t.active
 FROM academic.pupil_group g JOIN academic.teaching t ON (t.unit_id,t.id)=(g.unit_id,g.teaching_id)
 WHERE g.unit_id=`+readable+` AND ($1::uuid IS NULL OR g.class_group_id=$1) ORDER BY g.class_group_id,g.division,g.division_id,g.name,g.id`, optional(class))
	if err != nil {
		return nil, failed("list pupil groups", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Group, error) {
		var g d.Group
		err := row.Scan(&g.ID, &g.Class, &g.Division, &g.Teaching, &g.Staff, &g.DivisionName, &g.Name, &g.Standing)
		return g, failed("scan pupil group", err)
	})
	return out, failed("list pupil groups", err)
}

func (s session) Members(ctx context.Context, class value.ID) (map[value.ID][]value.ID, error) {
	rows, err := s.tx.Query(ctx, `SELECT m.group_id,m.student_id FROM academic.group_member m
 JOIN academic.pupil_group g ON (g.unit_id,g.id)=(m.unit_id,m.group_id) WHERE m.unit_id=`+readable+` AND g.class_group_id=$1`, class)
	if err != nil {
		return nil, failed("list group pupils", err)
	}
	out := map[value.ID][]value.ID{}
	var group, student value.ID
	_, err = pgx.ForEachRow(rows, []any{&group, &student}, func() error { out[group] = append(out[group], student); return nil })
	return out, failed("list group pupils", err)
}

func (s session) GroupingVersion(ctx context.Context, class value.ID) (int32, error) {
	var version int32
	err := s.tx.QueryRow(ctx, `SELECT version FROM academic.class_grouping WHERE unit_id=`+readable+` AND class_group_id=$1`, class).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return version, failed("read grouping", err)
}

func (s session) SaveGroups(ctx context.Context, class value.ID, divisions []d.Division, removed []value.ID) error {
	if err := s.exec(ctx, "save grouping", `INSERT INTO academic.class_grouping(class_group_id) VALUES($1)
 ON CONFLICT (unit_id,class_group_id) DO UPDATE SET version=academic.class_grouping.version+1`, class); err != nil {
		return err
	}
	if err := s.exec(ctx, "clear group pupils", `DELETE FROM academic.group_member m USING academic.pupil_group g
 WHERE m.unit_id=tenancy.current_unit() AND g.class_group_id=$1 AND (g.unit_id,g.id)=(m.unit_id,m.group_id)`, class); err != nil {
		return err
	}
	if len(removed) > 0 {
		if err := s.exec(ctx, "remove groups", `UPDATE academic.pupil_group SET active=false WHERE unit_id=tenancy.current_unit() AND id=ANY($1)`, removed); err != nil {
			return err
		}
		if err := s.exec(ctx, "drop lessons of removed groups", `DELETE FROM academic.lesson WHERE unit_id=tenancy.current_unit() AND group_id=ANY($1)`, removed); err != nil {
			return err
		}
	}
	for _, v := range divisions {
		for _, g := range v.Groups {
			if err := s.exec(ctx, "save group", `INSERT INTO academic.pupil_group(id,class_group_id,division_id,division,name,teaching_id,staff_id) VALUES($1,$2,$3,$4,$5,$6,$7)
 ON CONFLICT (id) DO UPDATE SET division=excluded.division,name=excluded.name,staff_id=excluded.staff_id`, g.ID, class, v.ID, v.Name, g.Name, g.Teaching, g.Staff); err != nil {
				return err
			}
			if err := s.exec(ctx, "save group pupils", `INSERT INTO academic.group_member(division_id,student_id,group_id) SELECT $1,p,$2 FROM unnest($3::uuid[]) AS p`,
				v.ID, g.ID, append([]value.ID{}, g.Pupils...)); err != nil {
				return err
			}
		}
	}
	return nil
}

// loadParts adds up the lessons of a year per teacher, class, subject and group, as they stand now.
const loadParts = `SELECT coalesce(jsonb_agg(p ORDER BY p.class,p.teaching,p."group",p.staff),'[]') FROM (
 SELECT coalesce(g.staff_id,t.staff_id) AS staff,l.class_group_id AS class,l.teaching_id AS teaching,coalesce(l.group_id,'00000000-0000-0000-0000-000000000000') AS "group",
  count(*) AS lessons,sum(extract(epoch FROM h.ends_at-h.starts_at)/60)::int AS minutes
 FROM academic.lesson l
 JOIN academic.teaching t ON (t.unit_id,t.id)=(l.unit_id,l.teaching_id)
 JOIN academic.lesson_hour h ON (h.unit_id,h.school_year_id,h.weekday,h.number)=(l.unit_id,l.school_year_id,l.weekday,l.number)
 LEFT JOIN academic.pupil_group g ON (g.unit_id,g.id)=(l.unit_id,l.group_id)
 WHERE l.unit_id=` + readable + ` AND l.school_year_id=$1 GROUP BY 1,2,3,4) p`

func (s session) KeepLoad(ctx context.Context, year value.ID, day value.Date) error {
	return s.exec(ctx, "keep teaching load", `INSERT INTO academic.load_snapshot(school_year_id,from_day,parts) SELECT $1,$2,(`+loadParts+`)
 ON CONFLICT (unit_id,school_year_id,from_day) DO UPDATE SET parts=excluded.parts`, year, day)
}

func (s session) Load(ctx context.Context, year value.ID, day value.Date) ([]d.Part, bool, error) {
	var parts []d.Part
	err := s.tx.QueryRow(ctx, `SELECT parts FROM academic.load_snapshot WHERE unit_id=`+readable+` AND school_year_id=$1 AND from_day<=$2 ORDER BY from_day DESC LIMIT 1`, year, day).Scan(&parts)
	if !errors.Is(err, pgx.ErrNoRows) {
		return parts, err == nil, failed("read teaching load", err)
	}
	// Nothing kept by that day. A year never kept stands as it is since its last saved timetable.
	var kept bool
	var since *value.Date
	if err := s.tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM academic.load_snapshot WHERE unit_id=`+readable+` AND school_year_id=$1),
 (SELECT max(t.changed_on) FROM academic.timetable t JOIN academic.lesson l USING (unit_id,class_group_id) WHERE l.unit_id=`+readable+` AND l.school_year_id=$1)`, year).Scan(&kept, &since); err != nil {
		return nil, false, failed("read teaching load", err)
	}
	if kept || (since != nil && day.Before(*since)) {
		return nil, false, nil
	}
	err = s.tx.QueryRow(ctx, loadParts, year).Scan(&parts)
	return parts, err == nil, failed("add up teaching load", err)
}
