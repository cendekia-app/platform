//go:build e2e

package live

import (
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
)

// feeConsent publishes the notice and records that every guardian of 4A but the last agreed to their child being billed.
// The last pupil stays without consent, so a bill run has someone to refuse.
func (s seeder) feeConsent(out school) {
	s.t.Helper()
	unit, console, operator := out.units[0], out.accounts["console"], out.accounts["operator"]
	today := value.Today(value.SystemClock{}).String()
	base := "/privacy/console/foundations/" + out.foundation.String()
	notice := s.create(console, value.ID{}, base+"/notices", fmt.Sprintf(`{"title":"Pemberitahuan privasi sekolah","effectiveFrom":%q,"body":%q}`, today,
		"Sekolah menyimpan nama, kelas, tabungan, dan tagihan murid untuk menyelenggarakan pendidikan. Wali dapat meminta untuk melihat atau memperbaiki data anaknya."))
	purpose := s.create(console, value.ID{}, base+"/consent-purposes", `{"code":"fee_administration","title":"Penagihan biaya sekolah","description":"Nama dan kelas anak dipakai untuk membuat tagihan dan kuitansi."}`)
	s.create(console, value.ID{}, base+"/consent-purposes", `{"code":"mobile_view","title":"Melihat data anak di portal wali","description":"Wali melihat tabungan, presensi, rapor, dan pengumuman anaknya dari HP."}`)
	s.create(console, value.ID{}, base+"/consent-purposes", `{"code":"student_account","title":"Akun siswa","description":"Siswa masuk dengan akunnya sendiri dan melihat presensi, rapor, dan pengumumannya."}`)
	pupils := out.students["4A"]
	for _, p := range pupils[:len(pupils)-1] {
		s.post(operator, unit, "/privacy/consent-decisions", fmt.Sprintf(`{"studentId":%q,"guardianId":%q,"authorityId":%q,"purposeId":%q,"decision":"given","noticeId":%q,"evidence":"witnessed_in_person","decidedOn":%q}`,
			p.ID, p.guardian, p.authority, purpose, notice, today))
	}
}

// feeRule records the foundation's decree on fees and has a second person approve it. Until then the unit refuses every fee.
func (s seeder) feeRule(out school) {
	s.t.Helper()
	unit := out.units[0]
	year := s.get(out.accounts["treasurer"], unit, "/roster/school-years?limit=5")["items"].([]any)[0].(map[string]any)
	rules := "/org/console/units/" + unit.String() + "/fee-authorities"
	rule := s.post(out.accounts["console"], value.ID{}, rules, fmt.Sprintf(`{"ownership":"private","educationStream":"sekolah","allowedFeeKinds":["spp","activity"],"acceptVoluntary":true,"reliefApproved":true,"custodyApproved":true,"openingApproved":true,
 "validFrom":%q,"validThrough":%q,"issuer":"Pengurus yayasan","decreeNumber":"012/SK/2026","decreedOn":%q,"jurisdiction":"Dinas Pendidikan Contoh"}`, year["startsOn"], year["endsOn"], year["startsOn"]))
	s.post(out.accounts["console_checker"], value.ID{}, fmt.Sprintf("%s/%v/decide", rules, rule["id"]), `{"decision":"approve","note":"SK sudah dicocokkan."}`, "If-Match", fmt.Sprintf(`"%v"`, rule["version"]))
}

// TestFeeJourney runs one month of school fees through the real operations: the signed rule, the plan, the bills, a payment at
// the desk and its receipt.
func TestFeeJourney(t *testing.T) {
	if os.Getenv(modeEnv) == "" {
		t.Skip("set CDK_LIVE")
	}
	idp := newIdentity(t)
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	api := serveAPI(t, d, idp)
	out := seed(t, d, api, idp)
	s := seeder{t, api, idp}
	unit, treasurer, principal, teller := out.units[0], out.accounts["treasurer"], out.accounts["principal"], out.accounts["teller"]
	today := time.Now()
	month := today.Format("2006-01")
	year := s.get(treasurer, unit, "/roster/school-years?limit=5")["items"].([]any)[0].(map[string]any)
	version := func(r map[string]any) []string { return []string{"If-Match", fmt.Sprintf(`"%v"`, r["version"])} }
	refuse := func(account value.ID, path, body, problem string, status int) {
		t.Helper()
		r := s.post(account, unit, path, body, "Expect-Status", fmt.Sprint(status))
		if r["type"] != "https://cendekia.app/problems/"+problem {
			t.Fatalf("POST %s: want %s, got %v", path, problem, r)
		}
	}

	plan := fmt.Sprintf(`{"schoolYearId":%q,"feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":%q,"closesOn":%q,"eligibilityDay":1,"dueDay":28}}`, year["id"], year["startsOn"], year["endsOn"])
	refuse(treasurer, "/finance/fee-plans", plan, "fee-not-authorised", 422)

	s.feeRule(out)

	p := s.post(treasurer, unit, "/finance/fee-plans", plan)
	s.post(principal, unit, fmt.Sprintf("/finance/fee-plans/%v/publish", p["id"]), "", version(p)...)
	preview := s.post(treasurer, unit, "/finance/fee-bill-runs/preview", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"scopeMode":"class_groups","classGroupIds":[%q]}`, p["id"], month, out.classes["4A"]))
	if preview["totalEligibleCount"] != 4.0 || preview["processingRefusedCount"] != 1.0 || preview["totalNetAmount"] != 1400000.0 {
		t.Fatalf("preview: %v", preview)
	}
	run := s.post(treasurer, unit, "/finance/fee-bill-runs", fmt.Sprintf(`{"feePlanId":%q,"occurrence":%q,"previewId":%q,"previewDigest":%q}`, p["id"], month, preview["previewId"], preview["previewDigest"]))
	invoice := run["invoiceIds"].([]any)[0]
	on := today.Format(time.DateOnly)
	receipt := s.post(teller, unit, "/finance/fee-payments", fmt.Sprintf(`{"amount":200000,"channel":"cash","receivedOn":%q,"allocations":[{"feeInvoiceId":%q,"amount":200000}]}`, on, invoice))
	got := s.call(http.MethodGet, teller, unit, fmt.Sprintf("/finance/fee-receipts/%v", receipt["receiptId"]), "", "Accept", "application/json")
	if got["studentDisplay"] == nil || got["classGroupName"] != "4A" || got["issuedBy"] != "Tono Teller" || got["unitName"] != unitNames[0] || got["number"] == "" {
		t.Fatalf("receipt: %v", got)
	}
	bill := s.get(treasurer, unit, fmt.Sprintf("/finance/fee-invoices/%v", invoice))
	if bill["balance"] != 150000.0 || bill["status"] != "partial" || bill["studentDisplay"] != got["studentDisplay"] {
		t.Fatalf("bill: %v", bill)
	}
	refuse(teller, "/finance/fee-payments", fmt.Sprintf(`{"amount":150001,"channel":"cash","receivedOn":%q,"allocations":[{"feeInvoiceId":%q,"amount":150001}]}`, on, invoice), "allocation-invalid", 422)
	// The teller's cash reaches the safe after somebody else counts it.
	handover := s.post(teller, unit, "/finance/fee-handovers", `{"stream":"fees"}`)
	if handover["expectedAmount"] != 200000.0 || handover["holderName"] != "Tono Teller" {
		t.Fatalf("handover: %v", handover)
	}
	waiting := s.get(treasurer, unit, "/finance/fee-handovers?status=open")["items"].([]any)[0].(map[string]any)
	if _, shown := waiting["expectedAmount"]; shown {
		t.Fatalf("the treasurer saw the amount before counting: %v", waiting)
	}
	settled := s.post(treasurer, unit, fmt.Sprintf("/finance/fee-handovers/%v/count", handover["id"]), `{"countedAmount":200000}`, version(handover)...)
	if settled["status"] != "settled" {
		t.Fatalf("count: %v", settled)
	}
	t.Logf("cash %v", s.get(treasurer, unit, "/finance/fee-cash"))
	aging := s.get(principal, unit, "/finance/fee-aging")
	summary := s.get(treasurer, unit, "/finance/fee-monthly-summary?month="+month)
	t.Logf("aging %v\nsummary %v", aging, summary)
}
