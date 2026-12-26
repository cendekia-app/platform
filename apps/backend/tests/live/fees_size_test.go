//go:build e2e

package live

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

// slowLink forwards the app's database connections, counts what the app sends and holds each message for a while, as a
// database in another data centre would.
type slowLink struct {
	delay, sent atomic.Int64
}

func (l *slowLink) open(t *testing.T, dsn string) string {
	t.Helper()
	target, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	host := target.Host
	front, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = front.Close() })
	go func() {
		for {
			in, err := front.Accept()
			if err != nil {
				return
			}
			out, err := (&net.Dialer{}).DialContext(t.Context(), "tcp", host)
			if err != nil {
				_ = in.Close()
				continue
			}
			go l.carry(out, in, true)
			go l.carry(in, out, false)
		}
	}()
	target.Host = front.Addr().String()
	return target.String()
}

func (l *slowLink) carry(to, from net.Conn, count bool) {
	defer func() { _, _ = to.Close(), from.Close() }()
	buf := make([]byte, 1<<20)
	for {
		n, err := from.Read(buf)
		if n > 0 {
			if count {
				l.sent.Add(1)
				time.Sleep(time.Duration(l.delay.Load()))
			}
			if _, e := to.Write(buf[:n]); e != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}

// growClass copies the pupils of a class, each with their guardian, authority, consent and placement, a number of times.
const growClass = `DO $grow$
DECLARE copies int := %d; class uuid := '%s'; step record;
BEGIN
 SET LOCAL session_replication_role = replica;
 CREATE TEMP TABLE pupil ON COMMIT DROP AS SELECT DISTINCT e.student_id AS id FROM roster.placement p JOIN roster.enrolment e ON e.id=p.enrolment_id WHERE p.class_group_id=class;
 CREATE TEMP TABLE link ON COMMIT DROP AS SELECT * FROM people.guardian_link WHERE student_id IN (SELECT id FROM pupil);
 CREATE TEMP TABLE enrolled ON COMMIT DROP AS SELECT id FROM roster.enrolment WHERE student_id IN (SELECT id FROM pupil);
 FOR step IN SELECT * FROM (VALUES
  ('people.student','id IN (SELECT id FROM pupil)','{id}','{"nisn":null,"nik_ciphertext":null,"nik_digest":null,"nik_key_version":null,"nik_last_four":null}'),
  ('people.guardian','id IN (SELECT guardian_id FROM link)','{id}','{"nik_ciphertext":null,"nik_digest":null,"nik_last_four":null}'),
  ('people.guardian_link','id IN (SELECT id FROM link)','{id,student_id,guardian_id}','{}'),
  ('people.guardian_authority','link_id IN (SELECT id FROM link)','{id,link_id,revokes_id}','{}'),
  ('privacy.consent_decision','student_id IN (SELECT id FROM pupil)','{id,student_id,guardian_id,authority_id,submission_key}','{}'),
  ('roster.enrolment','id IN (SELECT id FROM enrolled)','{id,student_id}','{}'),
  ('roster.placement','enrolment_id IN (SELECT id FROM enrolled)','{id,enrolment_id}','{}')) AS s(tbl,rows,keys,fixed)
 LOOP
  EXECUTE format('INSERT INTO %%1$s SELECT (jsonb_populate_record(NULL::%%1$s, to_jsonb(r) || %%2$L::jsonb
    || CASE WHEN %%1$L=''people.student'' THEN jsonb_build_object(''nis'',left(md5(r.id::text||n),20)) ELSE ''{}'' END
    || (SELECT jsonb_object_agg(k,md5((to_jsonb(r)->>k)||n)::uuid) FROM unnest(%%3$L::text[]) k))).*
    FROM %%1$s r, generate_series(1,%%4$s) n WHERE %%5$s', step.tbl, step.fixed, step.keys, copies, step.rows);
 END LOOP;
END $grow$`

// TestFeePreviewAtSchoolSize bills a thousand more pupils over a slow link. The preview must not make a trip per pupil.
func TestFeePreviewAtSchoolSize(t *testing.T) {
	if os.Getenv(modeEnv) == "" {
		t.Skip("set CDK_LIVE")
	}
	idp := newIdentity(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	var link slowLink
	d.AppURL = link.open(t, d.AppURL)
	api := serveAPI(t, d, idp.keys)
	out := seed(t, d, api, idp)
	s := seeder{t, api, idp}
	unit, treasurer, principal := out.units[0], out.accounts["treasurer"], out.accounts["principal"]
	month := time.Now().Format("2006-01")
	year := s.get(treasurer, unit, "/roster/school-years?limit=5")["items"].([]any)[0].(map[string]any)
	s.feeRule(out)
	p := s.post(treasurer, unit, "/finance/fee-plans", fmt.Sprintf(`{"schoolYearId":%q,"feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":%q,"closesOn":%q,"eligibilityDay":1,"dueDay":28}}`, year["id"], year["startsOn"], year["endsOn"]))
	s.post(principal, unit, fmt.Sprintf("/finance/fee-plans/%v/publish", p["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, p["version"]))

	const latency = 2 * time.Millisecond
	link.delay.Store(int64(latency))
	preview := func() (map[string]any, int64) {
		t.Helper()
		before, start := link.sent.Load(), time.Now()
		got := s.post(treasurer, unit, "/finance/fee-bill-runs/preview", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"scopeMode":"class_groups","classGroupIds":[%q]}`, p["id"], month, out.classes["4A"]))
		trips := link.sent.Load() - before
		t.Logf("preview: %v eligible, %v refused, %d messages, %s at %s each", got["totalEligibleCount"], got["processingRefusedCount"], trips, time.Since(start).Round(time.Millisecond), latency)
		return got, trips
	}
	_, small := preview()
	const copies = 200 // of a class of five
	if _, err := d.Owner.Exec(t.Context(), fmt.Sprintf(growClass, copies, out.classes["4A"])); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Owner.Exec(t.Context(), "ANALYZE"); err != nil {
		t.Fatal(err)
	}
	got, large := preview()
	if got["totalEligibleCount"] != 4.0*(copies+1) || got["processingRefusedCount"] != 1.0*(copies+1) {
		t.Fatalf("preview of the grown class: %v eligible, %v refused", got["totalEligibleCount"], got["processingRefusedCount"])
	}
	// A long list of ids may need more than one packet, so leave some room.
	if large > small+30 {
		t.Fatalf("preview sent %d messages for %d pupils and %d for 5", large, 5*(copies+1), small)
	}

	// Spec 0019, NFR-001: every part of the run within five seconds, and a thousand bills within thirty.
	const limit = 5 * time.Second
	var slowest time.Duration
	path, body, match := "/finance/fee-bill-runs", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"previewId":%q,"previewDigest":%q}`, p["id"], month, got["previewId"], got["previewDigest"]), "*"
	begun := time.Now()
	for parts := 1; ; parts++ {
		start := time.Now()
		run := s.post(treasurer, unit, path, body, "Expect-Status", "202", "If-Match", match)
		slowest = max(slowest, time.Since(start))
		if run["status"] == "completed" {
			t.Logf("run: %v bills in %d parts, %s, slowest %s", run["issuedCount"], parts, time.Since(begun).Round(time.Millisecond), slowest.Round(time.Millisecond))
			if run["issuedCount"] != got["totalEligibleCount"] || run["billedAmount"] != got["totalNetAmount"] {
				t.Fatalf("run issued %v bills for %v, preview had %v for %v", run["issuedCount"], run["billedAmount"], got["totalEligibleCount"], got["totalNetAmount"])
			}
			break
		}
		path, body, match = fmt.Sprintf("/finance/fee-bill-runs/%v/resume", run["id"]), "{}", fmt.Sprintf(`"%v"`, run["version"])
	}
	if perThousand := time.Since(begun) * 1000 / (4 * (copies + 1)); perThousand > 30*time.Second {
		t.Fatalf("a thousand bills would take %s, want at most 30s", perThousand)
	}
	if slowest > limit {
		t.Fatalf("slowest part of the run took %s, want at most %s", slowest, limit)
	}
}
