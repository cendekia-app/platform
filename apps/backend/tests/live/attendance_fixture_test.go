//go:build e2e

package live

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// attendanceFixture stores what the API would have stored had a class been marked on an earlier day, so that a journey
// can ask for a correction after its window. The API itself always gives a register a window that is still open, and
// these writes change no check: the register is read, corrected and decided like any other.
func attendanceFixture(api http.Handler, d *testpg.Database, school school) http.Handler {
	type past struct {
		Unit, Class value.ID
		Day, Basis  string
		Pupils      []value.ID
	}
	handle := func(write func(past, time.Time, *pgx.Batch)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			var in past
			err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in)
			day, dayErr := time.Parse(time.DateOnly, in.Day)
			if err != nil || dayErr != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			b := &pgx.Batch{}
			write(in, day, b)
			if err := d.Owner.SendBatch(r.Context(), b).Close(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		}
	}
	mux := http.NewServeMux()
	mux.Handle("/", api)
	// The school confirmed its calendar, and the teacher led the class, from that day on.
	mux.HandleFunc("POST /api/_live/attendance/open-day", handle(func(in past, _ time.Time, b *pgx.Batch) {
		b.Queue(`INSERT INTO setting.policy_change(id,unit_id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,$2,'attendance.calendar_confirmed','{"boolean":true}',$3,'approved','synthetic','operator','principal',now())`, value.NewID(), in.Unit, in.Day)
		b.Queue(`UPDATE roster.homeroom_assignment SET effective_from=$3 WHERE unit_id=$1 AND class_group_id=$2 AND effective_from>$3`, in.Unit, in.Class, in.Day)
	}))
	mux.HandleFunc("POST /api/_live/attendance/withdraw-day", handle(func(in past, _ time.Time, b *pgx.Batch) {
		b.Queue(`UPDATE setting.policy_change SET status='superseded',version=version+1
 WHERE unit_id=$1 AND key='attendance.calendar_confirmed' AND effective_from=$2 AND status='approved'`, in.Unit, in.Day)
		b.Queue(`INSERT INTO setting.policy_change(id,unit_id,key,value,effective_from,status,reason,proposed_by,decided_by,decided_at)
 VALUES ($1,$2,'attendance.calendar_confirmed','{"boolean":false}',$3,'approved','synthetic','operator','principal',now())`, value.NewID(), in.Unit, in.Day)
	}))
	// Everyone present, correctable until the next day: a window of one school day, which a school may set.
	mux.HandleFunc("POST /api/_live/attendance/register", handle(func(in past, day time.Time, b *pgx.Batch) {
		marks := make([]map[string]any, len(in.Pupils))
		for i, id := range in.Pupils {
			marks[i] = map[string]any{"studentId": id, "status": "hadir", "late": false}
		}
		through := day.AddDate(0, 0, 1)
		if through.Weekday() == time.Sunday {
			through = through.AddDate(0, 0, 1)
		}
		b.Queue(`INSERT INTO attendance.register_revision(id,unit_id,register_id,class_group_id,school_day,semester_id,revision,actor_id,request_key,fingerprint,basis,marks,reason,correct_through,created_at)
 SELECT $1,$2,$3,$4,$5,s.id,1,$6,$7,$8,$9,$10,'',$11,$5::date + time '07:00' FROM roster.semester s WHERE s.unit_id=$2 AND $5::date BETWEEN s.starts_on AND s.ends_on`,
			value.NewID(), in.Unit, value.NewID(), in.Class, in.Day, school.accounts["homeroom_teacher"], "fixture:"+in.Day, strings.Repeat("0", 64), in.Basis, marks, through.Format(time.DateOnly))
	}))
	return mux
}
