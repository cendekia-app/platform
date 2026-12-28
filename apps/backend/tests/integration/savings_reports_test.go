//go:build integration

package integration

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

const (
	savingsExports = "/finance/savings/report-exports"
	januaryRequest = `{"report":"unit","format":"xlsx","from":"2027-01-01","to":"2027-01-31"}`
	januaryReport  = "/finance/savings/reports/unit?from=2027-01-01&to=2027-01-31"
)

func TestWeeklyReportAccess(t *testing.T) {
	t.Parallel()
	f := newBlindCountFixture(t)
	const list = "/finance/savings/reports/weekly"
	f.must(f.call(f.subjects["treasurer"], "GET", list, ""), 403)
	principal := f.subjects["principal"]
	f.must(f.call(principal, "GET", list, ""), 200)
	pdf := f.call(principal, "GET", list+"/"+f.weeklyID.String(), "", "Accept", "application/pdf")
	if pdf.Code != 200 || !strings.HasPrefix(pdf.Header().Get("Content-Type"), "application/pdf") || !bytes.HasPrefix(pdf.Body.Bytes(), []byte("%PDF-")) {
		t.Fatalf("weekly report returned %d %q", pdf.Code, pdf.Header().Get("Content-Type"))
	}
}

func TestSavingsReportExport(t *testing.T) {
	t.Parallel()
	f := newBlindCountFixture(t)
	staff := f.subjects["treasurer"]
	// Lapsed readers retain the same report and export access.
	f.clock.set(f.clock.Now().AddDate(1, 0, 0))
	f.must(f.call(staff, "GET", januaryReport, ""), 200)
	class := "/finance/savings/reports/class-groups/" + f.classes["homeroom_b"].String() + "?from=2027-01-01&to=2027-01-31"
	f.must(f.call(staff, "GET", class, ""), 200)
	key := value.NewID().String()
	post := func() map[string]any {
		return f.must(f.call(staff, "POST", savingsExports, januaryRequest, "Idempotency-Key", key), 202)
	}
	job := post()
	if job["status"] != "running" || job["resultUrl"] != nil {
		t.Fatal("new export must start running without a file")
	}
	f.exportJobID = f.id(job)
	waitExportReady(t, f, staff)
	path := "/finance/jobs/" + f.exportJobID.String()
	ready := f.must(f.call(staff, "GET", path, ""), 200)
	if !strings.HasSuffix(fmt.Sprint(ready["resultUrl"]), "/api/v1"+path+"/download") {
		t.Fatal("missing download link")
	}
	for _, audit := range []struct{ op, purpose string }{{"listClassGroupReport", "view"}, {"createReportExport", "export"}} {
		if n := f.count(`SELECT count(*) FROM audit.read_entry WHERE unit_id=$1 AND operation=$2 AND purpose=$3 AND target_type='finance.report'`, f.unit, audit.op, audit.purpose); n != 1 {
			t.Errorf("%s has %d reads", audit.op, n)
		}
	}
	file := f.call(staff, "GET", path+"/download", "")
	if file.Code != 200 || !bytes.HasPrefix(file.Body.Bytes(), []byte("PK")) || !strings.Contains(file.Header().Get("Content-Type"), "spreadsheetml") {
		t.Fatalf("xlsx download returned %d %q", file.Code, file.Header().Get("Content-Type"))
	}
	f.clock.set(f.clock.Now().Add(15 * time.Minute))
	f.must(f.call(staff, "GET", path+"/download", ""), 403)
	if expired := f.must(f.call(staff, "GET", path, ""), 200); expired["resultUrl"] != nil {
		t.Fatal("expired link still advertised")
	}
	f.exec(`INSERT INTO finance.report_export(id,unit_id,owner_subject,request_key,parameters,created_at)
 SELECT gen_random_uuid(),unit_id,owner_subject,gen_random_uuid()::text,parameters,created_at FROM finance.report_export CROSS JOIN generate_series(1,3) WHERE id=$1`, f.exportJobID)
	limited := f.call(staff, "POST", savingsExports, januaryRequest)
	f.must(limited, 429)
	if limited.Header().Get("Retry-After") != "30" {
		t.Error("wrong retry delay")
	}
	replay := f.call(staff, "POST", savingsExports, januaryRequest, "Idempotency-Key", key)
	if f.id(f.must(replay, 202)) != f.exportJobID || replay.Header().Get("Idempotent-Replayed") != "true" {
		t.Error("lost existing job at the limit")
	}
}

func TestSavingsReportingOff(t *testing.T) {
	t.Parallel()
	w := newSavingsWorld(t)
	w.exec(`UPDATE entitlement.activation SET starts_on='2027-03-01' WHERE unit_id=$1 AND module='finance'`, w.unit)
	w.clock.now = w.clock.now.AddDate(0, 0, 1)
	for _, req := range []struct{ method, path, body string }{{"GET", januaryReport, ""}, {"POST", savingsExports, januaryRequest}} {
		rec := w.call(w.subjects["treasurer"], req.method, req.path, req.body)
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), "module-not-active") {
			t.Errorf("%s: expected inactive module, got %d", req.method, rec.Code)
		}
	}
}
