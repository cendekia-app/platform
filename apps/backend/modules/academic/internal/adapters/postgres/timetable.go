package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/academic/internal/domain"
)

func (s session) HoldYear(ctx context.Context, year value.ID) error {
	return s.exec(ctx, "hold timetable", `SELECT pg_advisory_xact_lock(hashtextextended('academic.timetable'||tenancy.current_unit()::text||$1::text,0))`, year)
}

func (s session) Week(ctx context.Context, year value.ID) (d.Week, int32, error) {
	var version int32
	err := s.tx.QueryRow(ctx, `SELECT version FROM academic.school_week WHERE unit_id=`+readable+` AND school_year_id=$1`, year).Scan(&version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, failed("read school week", err)
	}
	rows, err := s.tx.Query(ctx, `SELECT weekday,coalesce(number,0),coalesce(label,''),(extract(epoch FROM starts_at)/60)::int,(extract(epoch FROM ends_at)/60)::int
 FROM academic.lesson_hour WHERE unit_id=`+readable+` AND school_year_id=$1 ORDER BY weekday,position`, year)
	if err != nil {
		return nil, 0, failed("read lesson hours", err)
	}
	var out d.Week
	var weekday int32
	var h d.Hour
	_, err = pgx.ForEachRow(rows, []any{&weekday, &h.Number, &h.Label, &h.From, &h.To}, func() error {
		if n := len(out); n == 0 || out[n-1].Weekday != weekday {
			out = append(out, d.Day{Weekday: weekday})
		}
		out[len(out)-1].Hours = append(out[len(out)-1].Hours, h)
		return nil
	})
	return out, version, failed("read lesson hours", err)
}

func (s session) SaveWeek(ctx context.Context, year value.ID, w d.Week) error {
	if err := s.exec(ctx, "save school week", `INSERT INTO academic.school_week(school_year_id) VALUES($1)
 ON CONFLICT (unit_id,school_year_id) DO UPDATE SET version=academic.school_week.version+1`, year); err != nil {
		return err
	}
	if err := s.exec(ctx, "clear lesson hours", `DELETE FROM academic.lesson_hour WHERE unit_id=tenancy.current_unit() AND school_year_id=$1`, year); err != nil {
		return err
	}
	var weekdays, positions, numbers, from, to []int32
	var labels []string
	for _, day := range w {
		for i, h := range day.Hours {
			weekdays, positions, numbers = append(weekdays, day.Weekday), append(positions, int32(min(i, 100))+1), append(numbers, h.Number)
			labels, from, to = append(labels, h.Label), append(from, h.From), append(to, h.To)
		}
	}
	return s.exec(ctx, "save lesson hours", `INSERT INTO academic.lesson_hour(school_year_id,weekday,position,number,label,starts_at,ends_at)
 SELECT $1,w,p,nullif(n,0),nullif(l,''),time '00:00'+make_interval(mins=>f),time '00:00'+make_interval(mins=>t)
 FROM unnest($2::int[],$3::int[],$4::int[],$5::text[],$6::int[],$7::int[]) AS x(w,p,n,l,f,t)`, year, weekdays, positions, numbers, labels, from, to)
}

func (s session) Lessons(ctx context.Context, year value.ID) ([]d.Lesson, error) {
	rows, err := s.tx.Query(ctx, `SELECT l.room,l.class_group_id,l.weekday,l.number,l.teaching_id,`+noGroup("l.group_id")+`,coalesce(g.staff_id,t.staff_id)
 FROM academic.lesson l JOIN academic.teaching t ON (t.unit_id,t.id)=(l.unit_id,l.teaching_id)
 LEFT JOIN academic.pupil_group g ON (g.unit_id,g.id)=(l.unit_id,l.group_id)
 WHERE l.unit_id=`+readable+` AND l.school_year_id=$1 ORDER BY l.class_group_id,l.weekday,l.number,g.name,l.group_id`, year)
	if err != nil {
		return nil, failed("list lessons", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Lesson, error) {
		var l d.Lesson
		err := row.Scan(&l.Room, &l.Class, &l.Weekday, &l.Number, &l.Teaching, &l.Group, &l.Staff)
		return l, failed("scan lesson", err)
	})
	return out, failed("list lessons", err)
}

func (s session) Timetables(ctx context.Context) (map[value.ID]a.Timetable, error) {
	rows, err := s.tx.Query(ctx, `SELECT class_group_id,version,changed_on FROM academic.timetable WHERE unit_id=`+readable)
	if err != nil {
		return nil, failed("read timetables", err)
	}
	out := map[value.ID]a.Timetable{}
	var id value.ID
	var t a.Timetable
	_, err = pgx.ForEachRow(rows, []any{&id, &t.Version, &t.Changed}, func() error { out[id] = t; return nil })
	return out, failed("read timetables", err)
}

func (s session) SaveLessons(ctx context.Context, class a.Class, today value.Date, lessons []d.Lesson) error {
	if err := s.exec(ctx, "save timetable", `INSERT INTO academic.timetable(class_group_id,changed_on) VALUES($1,$2)
 ON CONFLICT (unit_id,class_group_id) DO UPDATE SET version=academic.timetable.version+1,changed_on=excluded.changed_on`, class.ID, today); err != nil {
		return err
	}
	if err := s.exec(ctx, "clear lessons", `DELETE FROM academic.lesson WHERE unit_id=tenancy.current_unit() AND class_group_id=$1`, class.ID); err != nil {
		return err
	}
	rooms := make([]string, len(lessons))
	weekdays, numbers, teaching, groups := make([]int32, len(lessons)), make([]int32, len(lessons)), make([]value.ID, len(lessons)), make([]*value.ID, len(lessons))
	for i, l := range lessons {
		rooms[i] = l.Room
		weekdays[i], numbers[i], teaching[i], groups[i] = l.Weekday, l.Number, l.Teaching, optional(l.Group)
	}
	err := s.exec(ctx, "save lessons", `INSERT INTO academic.lesson(class_group_id,school_year_id,weekday,number,teaching_id,group_id,room)
 SELECT $1,$2,w,n,t,g,r FROM unnest($3::int[],$4::int[],$5::uuid[],$6::uuid[],$7::text[]) AS x(w,n,t,g,r)`, class.ID, class.SchoolYear, weekdays, numbers, teaching, groups, rooms)
	var conflict *pgconn.PgError
	if errors.As(err, &conflict) && conflict.ConstraintName == "lesson_room_slot" {
		return &d.FieldError{Field: "body.lessons", Message: "Ruangan sudah dipakai pada jam tersebut"}
	}
	return err
}

func (s session) Clashes(ctx context.Context, year value.ID) ([]d.Clash, error) {
	rows, err := s.tx.Query(ctx, `SELECT coalesce(g.staff_id,t.staff_id),l.weekday,l.number,array_agg(l.class_group_id ORDER BY l.class_group_id)
 FROM academic.lesson l JOIN academic.teaching t ON (t.unit_id,t.id)=(l.unit_id,l.teaching_id)
 LEFT JOIN academic.pupil_group g ON (g.unit_id,g.id)=(l.unit_id,l.group_id)
 WHERE l.unit_id=tenancy.current_unit() AND l.school_year_id=$1 GROUP BY 1,2,3 HAVING count(*)>1 ORDER BY 2,3 LIMIT 20`, year)
	if err != nil {
		return nil, failed("find clashes", err)
	}
	out, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (d.Clash, error) {
		var c d.Clash
		err := row.Scan(&c.Staff, &c.Weekday, &c.Number, &c.Classes)
		return c, failed("scan clash", err)
	})
	return out, failed("find clashes", err)
}

func (s session) Taught(ctx context.Context, year value.ID) (map[value.ID]d.Teaching, error) {
	rows, err := s.tx.Query(ctx, `SELECT t.id,t.school_year_id,t.class_group_id,t.staff_id,s.id,s.name
 FROM academic.teaching t JOIN academic.subject s ON (s.unit_id,s.id)=(t.unit_id,t.subject_id) WHERE t.unit_id=`+readable+` AND t.school_year_id=$1`, year)
	if err != nil {
		return nil, failed("read teaching", err)
	}
	out := map[value.ID]d.Teaching{}
	var t d.Teaching
	_, err = pgx.ForEachRow(rows, []any{&t.ID, &t.SchoolYear, &t.Class, &t.Staff, &t.Subject.ID, &t.Subject.Name}, func() error { out[t.ID] = t; return nil })
	return out, failed("read teaching", err)
}

// noGroup reads an absent group as the zero ID, which means the whole class.
func noGroup(column string) string {
	return "coalesce(" + column + ",'00000000-0000-0000-0000-000000000000')"
}

var entryColumns = `e.id,e.teaching_id,e.staff_id,e.taught_on,e.first_hour,e.last_hour,e.outcome,e.topic,e.note,e.version,` + noGroup("e.group_id")

func scanEntry(row pgx.CollectableRow) (d.Entry, error) {
	var e d.Entry
	err := row.Scan(&e.ID, &e.Teaching, &e.Staff, &e.On, &e.First, &e.Last, &e.Outcome, &e.Topic, &e.Note, &e.Version, &e.Group)
	return e, failed("scan journal", err)
}

func (s session) Entries(ctx context.Context, year value.ID, first, last value.Date, staff value.ID) ([]d.Entry, error) {
	rows, err := s.tx.Query(ctx, `SELECT `+entryColumns+` FROM academic.journal_entry e JOIN academic.teaching t ON (t.unit_id,t.id)=(e.unit_id,e.teaching_id)
 WHERE e.unit_id=`+readable+` AND t.school_year_id=$1 AND e.taught_on BETWEEN $2 AND $3 AND ($4::uuid IS NULL OR e.staff_id=$4)`, year, first, last, optional(staff))
	if err != nil {
		return nil, failed("list journal", err)
	}
	out, err := pgx.CollectRows(rows, scanEntry)
	return out, failed("list journal", err)
}

func (s session) LessonsTaught(ctx context.Context, first, last value.Date) (map[value.ID]int32, error) {
	rows, err := s.tx.Query(ctx, `SELECT staff_id,sum(last_hour-first_hour+1)::int FROM academic.journal_entry WHERE unit_id=`+readable+` AND outcome='taught' AND taught_on BETWEEN $1 AND $2 GROUP BY staff_id`, first, last)
	if err != nil {
		return nil, failed("add up lessons", err)
	}
	out := map[value.ID]int32{}
	var staff value.ID
	var hours int32
	_, err = pgx.ForEachRow(rows, []any{&staff, &hours}, func() error {
		out[staff] = hours
		return nil
	})
	return out, failed("add up lessons", err)
}

func (s session) Entry(ctx context.Context, teaching, group value.ID, on value.Date, first int32) (*d.Entry, error) {
	// Two first writes of one lesson follow each other.
	if err := s.exec(ctx, "hold journal", `SELECT pg_advisory_xact_lock(hashtextextended('academic.journal'||$1::text||$2::text||$3::int::text,0))`, teaching.String(), on.String(), first); err != nil {
		return nil, err
	}
	rows, err := s.tx.Query(ctx, `SELECT `+entryColumns+` FROM academic.journal_entry e WHERE unit_id=tenancy.current_unit() AND teaching_id=$1 AND taught_on=$2 AND first_hour=$3 AND group_id IS NOT DISTINCT FROM $4::uuid FOR UPDATE`, teaching, on, first, optional(group))
	if err != nil {
		return nil, failed("read journal", err)
	}
	found, err := pgx.CollectRows(rows, scanEntry)
	if err != nil || len(found) == 0 {
		return nil, failed("read journal", err)
	}
	return &found[0], nil
}

func (s session) SaveEntry(ctx context.Context, e d.Entry) error {
	return s.exec(ctx, "save journal", `INSERT INTO academic.journal_entry(id,teaching_id,staff_id,taught_on,first_hour,last_hour,outcome,topic,note,group_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
 ON CONFLICT (unit_id,teaching_id,group_id,taught_on,first_hour) DO UPDATE SET last_hour=excluded.last_hour,outcome=excluded.outcome,topic=excluded.topic,note=excluded.note,
 version=academic.journal_entry.version+1,updated_at=now()`, e.ID, e.Teaching, e.Staff, e.On, e.First, e.Last, e.Outcome, e.Topic, e.Note, optional(e.Group))
}
