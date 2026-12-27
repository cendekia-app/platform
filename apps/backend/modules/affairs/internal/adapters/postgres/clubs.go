package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	a "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/application"
	d "github.com/cendekia-app/platform/apps/backend/modules/affairs/internal/domain"
)

const clubColumns = "c.id,c.name,c.coach_id,c.weekday,c.starts_at,c.ends_at,c.place,c.archived,c.recorded_by,c.version"

func intoClub(c *d.Club) []any {
	return []any{&c.ID, &c.Name, &c.Coach, &c.Weekday, &c.StartsAt, &c.EndsAt, &c.Place, &c.Archived, &c.RecordedBy, &c.Version}
}

func (s session) ClubList(ctx context.Context, coach value.ID, all bool) ([]a.ClubSize, error) {
	return db.List(ctx, s.tx, "read clubs", `SELECT `+clubColumns+`,(SELECT count(*) FROM affairs.club_member m WHERE (m.unit_id,m.club_id)=(c.unit_id,c.id))::int
 FROM affairs.club c WHERE c.unit_id=`+db.ReadableUnit+` AND ($1 OR c.coach_id=$2) ORDER BY c.archived,lower(c.name),c.id LIMIT 200`, []any{all, coach},
		func(row pgx.CollectableRow) (a.ClubSize, error) {
			var c a.ClubSize
			err := row.Scan(append(intoClub(&c.Club), &c.Members)...)
			return c, db.Doing("scan club", err)
		})
}

func (s session) Club(ctx context.Context, id value.ID, lock bool) (d.Club, error) {
	query := `SELECT ` + clubColumns + ` FROM affairs.club c WHERE c.unit_id=` + db.ReadableUnit + ` AND c.id=$1`
	if lock {
		query += " FOR UPDATE"
	}
	var c d.Club
	err := s.tx.QueryRow(ctx, query, id).Scan(intoClub(&c)...)
	if isNone(err) {
		return c, d.ErrNotFound
	}
	return c, db.Doing("read club", err)
}

func (s session) AddClub(ctx context.Context, c d.Club, key value.Submission) (value.ID, bool, error) {
	n, err := s.tx.Run(ctx, "add club", `INSERT INTO affairs.club(id,name,coach_id,weekday,starts_at,ends_at,place,recorded_by,submission_key,request_hash)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT (unit_id,recorded_by,submission_key) DO NOTHING`, c.ID, c.Name, c.Coach, c.Weekday, c.StartsAt, c.EndsAt, c.Place, c.RecordedBy, key.Key, key.Hash[:])
	if err != nil {
		return c.ID, false, err
	}
	return s.added(ctx, n, c.ID, `SELECT id,request_hash FROM affairs.club WHERE unit_id=tenancy.current_unit() AND recorded_by=$1 AND submission_key=$2`, c.RecordedBy, key)
}

func (s session) SaveClub(ctx context.Context, c d.Club) error {
	n, err := s.tx.Run(ctx, "save club", `UPDATE affairs.club SET name=$2,coach_id=$3,weekday=$4,starts_at=$5,ends_at=$6,place=$7,archived=$8,version=$9
 WHERE unit_id=tenancy.current_unit() AND id=$1 AND version=$9-1`, c.ID, c.Name, c.Coach, c.Weekday, c.StartsAt, c.EndsAt, c.Place, c.Archived, c.Version)
	return saved(n, err, c.Version)
}

func (s session) Members(ctx context.Context, club value.ID, since value.Date) (map[value.ID]a.Tally, error) {
	type member struct {
		id    value.ID
		tally a.Tally
	}
	rows, err := db.List(ctx, s.tx, "read members", `SELECT m.student_id,(count(*) FILTER (WHERE t.state='present'))::int,(count(*) FILTER (WHERE t.state='excused'))::int,(count(*) FILTER (WHERE t.state='absent'))::int
 FROM affairs.club_member m LEFT JOIN affairs.club_attendance t ON (t.unit_id,t.club_id,t.student_id)=(m.unit_id,m.club_id,m.student_id) AND t.held_on>=$2
 WHERE m.unit_id=`+db.ReadableUnit+` AND m.club_id=$1 GROUP BY m.student_id`, []any{club, since}, func(row pgx.CollectableRow) (member, error) {
		var m member
		err := row.Scan(&m.id, &m.tally.Present, &m.tally.Excused, &m.tally.Absent)
		return m, db.Doing("scan member", err)
	})
	out := make(map[value.ID]a.Tally, len(rows))
	for _, m := range rows {
		out[m.id] = m.tally
	}
	return out, err
}

func (s session) SetMembers(ctx context.Context, club value.ID, students []value.ID) error {
	if _, err := s.tx.Run(ctx, "remove members", `DELETE FROM affairs.club_member WHERE unit_id=tenancy.current_unit() AND club_id=$1 AND NOT student_id=ANY(coalesce($2::uuid[],'{}'))`, club, students); err != nil {
		return err
	}
	_, err := s.tx.Run(ctx, "add members", `INSERT INTO affairs.club_member(club_id,student_id) SELECT $1,u FROM unnest($2::uuid[]) AS x(u) ON CONFLICT DO NOTHING`, club, students)
	return err
}

func (s session) Meetings(ctx context.Context, club value.ID, since value.Date) ([]a.MeetingCount, error) {
	return db.List(ctx, s.tx, "read meetings", `SELECT g.held_on,g.activity,(count(*) FILTER (WHERE t.state='present'))::int,count(t.state)::int
 FROM affairs.club_meeting g LEFT JOIN affairs.club_attendance t ON (t.unit_id,t.club_id,t.held_on)=(g.unit_id,g.club_id,g.held_on)
 WHERE g.unit_id=`+db.ReadableUnit+` AND g.club_id=$1 AND g.held_on>=$2 GROUP BY g.unit_id,g.club_id,g.held_on ORDER BY g.held_on DESC LIMIT 200`, []any{club, since},
		func(row pgx.CollectableRow) (a.MeetingCount, error) {
			var g a.MeetingCount
			err := row.Scan(&g.HeldOn, &g.Activity, &g.Present, &g.Total)
			return g, db.Doing("scan meeting", err)
		})
}

func (s session) Meeting(ctx context.Context, club value.ID, day value.Date) (d.Meeting, error) {
	m := d.Meeting{HeldOn: day, Marks: map[value.ID]string{}}
	err := s.tx.QueryRow(ctx, `SELECT activity,recorded_by FROM affairs.club_meeting WHERE unit_id=`+db.ReadableUnit+` AND club_id=$1 AND held_on=$2`, club, day).Scan(&m.Activity, &m.RecordedBy)
	if isNone(err) {
		return m, d.ErrNotFound
	}
	if err != nil {
		return m, db.Doing("read meeting", err)
	}
	type mark struct {
		id    value.ID
		state string
	}
	rows, err := db.List(ctx, s.tx, "read attendance", `SELECT student_id,state FROM affairs.club_attendance WHERE unit_id=`+db.ReadableUnit+` AND club_id=$1 AND held_on=$2`, []any{club, day},
		func(row pgx.CollectableRow) (mark, error) {
			var x mark
			err := row.Scan(&x.id, &x.state)
			return x, db.Doing("scan attendance", err)
		})
	for _, x := range rows {
		m.Marks[x.id] = x.state
	}
	return m, err
}

func (s session) SaveMeeting(ctx context.Context, club value.ID, m d.Meeting) error {
	if _, err := s.tx.Run(ctx, "save meeting", `INSERT INTO affairs.club_meeting(club_id,held_on,activity,recorded_by) VALUES($1,$2,$3,$4)
 ON CONFLICT (unit_id,club_id,held_on) DO UPDATE SET activity=excluded.activity,recorded_by=excluded.recorded_by`, club, m.HeldOn, m.Activity, m.RecordedBy); err != nil {
		return err
	}
	if _, err := s.tx.Run(ctx, "clear attendance", `DELETE FROM affairs.club_attendance WHERE unit_id=tenancy.current_unit() AND club_id=$1 AND held_on=$2`, club, m.HeldOn); err != nil {
		return err
	}
	students, states := make([]value.ID, 0, len(m.Marks)), make([]string, 0, len(m.Marks))
	for id, state := range m.Marks {
		students, states = append(students, id), append(states, state)
	}
	_, err := s.tx.Run(ctx, "save attendance", `INSERT INTO affairs.club_attendance(club_id,held_on,student_id,state) SELECT $1,$2,u,t FROM unnest($3::uuid[],$4::text[]) AS x(u,t)`, club, m.HeldOn, students, states)
	return err
}

func (s session) RemoveMeeting(ctx context.Context, club value.ID, day value.Date) error {
	_, err := s.tx.Run(ctx, "remove meeting", `DELETE FROM affairs.club_meeting WHERE unit_id=tenancy.current_unit() AND club_id=$1 AND held_on=$2`, club, day)
	return err
}
