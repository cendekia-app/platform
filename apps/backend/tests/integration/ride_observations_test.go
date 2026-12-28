//go:build integration

package integration

import (
	"fmt"
	"testing"
	"time"
)

func TestReviewShuttleAbsenceTime(t *testing.T) {
	t.Parallel()
	w := newBusSchool(t)
	const crew = "homeroom_a"
	id := w.students["a1"]
	path := w.route(w.plan(id, crew))
	w.must(w.post(crew, path+"/departures", "go", 1, departForSchool), 201)
	began := w.clock.Now()
	w.clock.now = w.clock.now.Add(16 * time.Minute)
	events := []string{"absent", "reset", "board", "alight"}
	for i, event := range events {
		seen := began.Add(time.Duration(i+1) * time.Minute)
		body := fmt.Sprintf(`{"studentId":"%s","event":"%s","observed":"%s"}`, id, event, seen.Format(time.RFC3339Nano))
		w.must(w.post(crew, path+"/marks", event, 2+i, body), 201)
	}
	for i, event := range events {
		seen := began.Add(time.Duration(i+1) * time.Minute)
		if w.count(`SELECT count(*) FROM transport.shuttle_revision
 WHERE version=$1 AND marked_id=$2 AND snapshot#>>'{mark,event}'=$3
 AND (snapshot#>>'{mark,observed}')::timestamptz=$4 AND created_at=$5`, 3+i, id, event, seen, w.clock.Now()) != 1 {
			t.Errorf("revision lost %s or its observation time", event)
		}
	}
	if w.count(`SELECT count(*) FROM transport.shuttle_revision WHERE version<=2 AND snapshot ? 'mark'`) != 0 {
		t.Fatal("mark added to non-mark revision")
	}
}
