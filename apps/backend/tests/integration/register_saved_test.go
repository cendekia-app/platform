//go:build integration

package integration

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/modules/attendance"
)

func TestRegisterSaved(t *testing.T) {
	t.Parallel()
	w := newAttendanceWorld(t)
	const day = "2027-02-12"
	w.policy("calendar_confirmed", `{"boolean":true}`, "2027-01-04")
	p := w.preview("homeroom_a", "homeroom_a", day)
	body := w.body("homeroom_a", day, p["basis"], "", w.mark("a1", "alpa", false), w.mark("a2", "hadir", true), w.mark("desk", "izin", false))
	for range 2 {
		w.must(w.call(w.subjects["homeroom_a"], "POST", "/attendance/registers", body, "Idempotency-Key", "one-day"), 201)
	}
	var count int
	err := w.db.Owner.QueryRow(t.Context(), `SELECT count(*) FROM attendance.outbox
 WHERE unit_id=$1 AND name=$2 AND payload=jsonb_build_object('v',1,'classId',$3::uuid,'day',$4::text)`, w.unit, attendance.RegisterSaved, w.classes["homeroom_a"], day).Scan(&count)
	if err != nil || count != 1 {
		t.Fatalf("expected one class/day event, got %d: %v", count, err)
	}
	keptApart(t, w.db, w.unit, pgx.Identifier{"attendance", "outbox"})
}
