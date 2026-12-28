//go:build integration

package integration

import (
	"fmt"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/fx"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules"
)

const (
	feePlansPath = "/finance/fee-plans"
	feeGiftsPath = "/finance/fee-contributions"
	oneGift      = `{"channel":"cash","amount":20000,"receivedOn":"2027-02-12"}`
)

// feeWorld is a school that may ask a monthly fee and take gifts, with a published plan and one receipt.
type feeWorld struct {
	*savingsWorld
	principal     string
	plan, receipt string
}

func newFeeWorld(t *testing.T) feeWorld {
	t.Helper()
	w := feeWorld{savingsWorld: newSavingsWorld(t)}
	w.principal = w.savingsWorld.principal("kepala")
	w.mayAsk(w.unit)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('finance.fees',$1,true)`, w.unit)
	var year string
	if err := w.db.Owner.QueryRow(t.Context(), `SELECT id::text FROM roster.school_year WHERE unit_id=$1`, w.unit).Scan(&year); err != nil {
		t.Fatal(err)
	}
	fee := w.must(w.treasurer("POST", feePlansPath, fmt.Sprintf(`{"schoolYearId":"%s","feeCode":"spp","kind":"spp","title":"SPP bulanan","amount":350000,"schedule":{"opensOn":"2026-07-01","closesOn":"2027-06-30","eligibilityDay":15,"dueDay":28}}`, year)), 201)
	w.plan = feePlansPath + "/" + fmt.Sprint(fee["id"])
	w.receipt = "/finance/fee-receipts/" + fmt.Sprint(w.must(w.treasurer("POST", feeGiftsPath, oneGift), 201)["id"])
	return w
}

// mayAsk puts the approved decree of a private school in force.
func (w feeWorld) mayAsk(unit value.ID) {
	w.t.Helper()
	w.exec(`INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,decreed_on,jurisdiction,status,proposed_by,proposed_at,decided_by,decided_at,decision_note)
 VALUES ($1,$2,1,'private','sekolah','{spp}',true,true,true,false,'2026-07-01','2027-06-30','Pengurus yayasan','012/SK/2026','2026-06-20','Dinas Contoh','approved',$3,now(),$4,now(),'Sesuai SK')`, value.NewID(), unit, value.NewID(), value.NewID())
}

// restart serves the same school afresh, so a changed flag is read now and not after its minute in the cache.
func (w feeWorld) restart() {
	w.t.Helper()
	mods := make([]fx.Option, 0, len(servingModules)+2)
	mods = append(mods, modules.BindRelations, fx.Replace(fx.Annotate(w.clock, fx.As(new(value.Clock)))))
	for _, m := range servingModules {
		mods = append(mods, m)
	}
	w.router = signedInHandlerWithLog(w.t, w.db.AppURL, slog.New(slog.DiscardHandler), mods...)
}

func (w feeWorld) treasurer(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	w.t.Helper()
	return w.call(w.subjects["treasurer"], method, path, body, headers...)
}

// written counts what a refused request may not leave behind.
func (w feeWorld) written() int {
	w.t.Helper()
	return w.count(`SELECT (SELECT count(*) FROM finance.fee_receipt)+(SELECT count(*) FROM finance.ledger_journal)+(SELECT count(*) FROM finance.fee_command)+(SELECT count(*) FROM finance.outbox)+(SELECT count(*) FROM finance.fee_plan)`)
}

// 0019 AC-019: another unit of the same foundation, a forged unit and the board.
func TestFeesStayInTheirUnit(t *testing.T) {
	t.Parallel()
	w := newFeeWorld(t)
	sibling, stranger, board := value.NewID(), value.NewID(), value.NewID()
	w.exec(`INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'Unit lain',institution_id,'mts' FROM org.unit WHERE id=$2`, sibling, w.unit)
	w.exec(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by) SELECT gen_random_uuid(),agreement_id,$2,module,starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$1`, w.unit, sibling)
	w.exec(`INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES('finance.fees',$1,true)`, sibling)
	w.mayAsk(sibling)
	theirs := value.NewID()
	w.exec(`INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) SELECT $1,$2,foundation_id,'Staf lain','staf lain','female' FROM auth.account WHERE id=$3`, theirs, sibling, w.subjects["treasurer"])
	w.exec(`INSERT INTO people.staff_assignment(id,unit_id,foundation_id,staff_id,position,starts_on) SELECT $1,unit_id,foundation_id,id,'treasurer','2026-07-13' FROM people.staff WHERE id=$2`, value.NewID(), theirs)
	for account, as := range map[value.ID]struct {
		kind, role string
		staff      any
		unit       value.ID
	}{stranger: {"staff", "treasurer", theirs, sibling}, board: {"board", "foundation_board", nil, w.unit}} {
		w.exec(`INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) SELECT $1,$2,$3,$4,foundation_id FROM auth.account WHERE id=$5`, account, account.String(), as.kind, as.staff, w.subjects["treasurer"])
		w.exec(`INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) SELECT $1,$2,foundation_id,$3 FROM auth.account WHERE id=$2`, as.unit, account, as.kind == "board")
		w.exec(`INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)`, as.unit, account, as.role)
	}
	there := func(method, path, body string, headers ...string) *httptest.ResponseRecorder {
		return w.call(stranger.String(), method, path, body, append(headers, tenancy.Header, sibling.String())...)
	}
	if own := w.must(there("GET", feePlansPath, ""), 200); len(rows(own, "items")) != 0 {
		t.Errorf("the other unit lists %v", own)
	}
	before := w.written()
	wantProblem(t, there("GET", w.receipt, ""), 404, "not-found")
	wantProblem(t, there("PATCH", w.plan, `{"title":"Diubah"}`, "If-Match", `"1"`), 404, "not-found")
	wantProblem(t, there("POST", w.plan+"/publish", "", "If-Match", `"1"`), 403, "forbidden")
	wantProblem(t, w.treasurer("GET", feePlansPath, "", tenancy.Header, sibling.String()), 403, "no-membership")
	wantProblem(t, w.treasurer("POST", feeGiftsPath, oneGift, tenancy.Header, sibling.String()), 403, "no-membership")
	for _, path := range []string{feePlansPath, "/finance/fee-invoices", "/finance/fee-receipts", w.receipt} {
		wantProblem(t, w.call(board.String(), "GET", path, ""), 403, "forbidden")
	}
	if after := w.written(); after != before {
		t.Errorf("refused requests wrote %d records", after-before)
	}
}

// 0019 AC-007 and AC-011: what the contract refuses never reaches the books.
func TestFeeRequestsAreCheckedBeforeAnythingIsWritten(t *testing.T) {
	t.Parallel()
	w := newFeeWorld(t)
	before := w.written()
	for name, body := range map[string]string{
		"part of a rupiah": strings.Replace(oneGift, "20000", "20000.5", 1),
		"nothing":          strings.Replace(oneGift, "20000", "0", 1),
		"less than zero":   strings.Replace(oneGift, "20000", "-20000", 1),
		"a bill":           strings.Replace(oneGift, "{", `{"feeInvoiceId":"`+value.NewID().String()+`",`, 1),
		"a pupil":          strings.Replace(oneGift, "{", `{"studentId":"`+w.students["a1"].String()+`",`, 1),
	} {
		if rec := w.treasurer("POST", feeGiftsPath, body); rec.Code != 422 {
			t.Errorf("a gift with %s answers %d", name, rec.Code)
		}
	}
	id := value.NewID().String()
	if rec := w.treasurer("POST", "/finance/fee-payments", `{"amount":1000.25,"channel":"cash","receivedOn":"2027-02-12","allocations":[{"feeInvoiceId":"`+id+`","amount":1000.25}]}`); rec.Code != 422 {
		t.Errorf("a payment with part of a rupiah answers %d", rec.Code)
	}
	if rec := w.treasurer("PATCH", w.plan, `{"title":"Tanpa versi"}`); rec.Code != 428 {
		t.Errorf("an edit without a version answers %d", rec.Code)
	}
	wantProblem(t, w.treasurer("PATCH", w.plan, `{"title":"Versi lama"}`, "If-Match", `"7"`), 412, "version-conflict")
	if after := w.written(); after != before {
		t.Errorf("refused requests wrote %d records", after-before)
	}
}

// 0019 AC-023: a paused rollout and a lapsed module keep the history, a module that is off hides it.
func TestFeesPausedLapsedAndOff(t *testing.T) {
	t.Parallel()
	w := newFeeWorld(t)
	state := func(name string, read int, refusal string) {
		t.Helper()
		before := w.written()
		for _, path := range []string{feePlansPath, w.receipt} {
			if rec := w.treasurer("GET", path, ""); rec.Code != read {
				t.Errorf("%s: %s answers %d, want %d", name, path, rec.Code, read)
			}
		}
		wantProblem(t, w.treasurer("POST", feeGiftsPath, oneGift), 403, refusal)
		wantProblem(t, w.treasurer("PATCH", w.plan, `{"title":"Baru"}`, "If-Match", `"1"`), 403, refusal)
		if after := w.written(); after != before {
			t.Errorf("%s: refused requests wrote %d records", name, after-before)
		}
	}
	w.exec(`UPDATE flag.feature_flags SET enabled=false WHERE key='finance.fees' AND unit_id=$1`, w.unit)
	w.restart()
	state("paused", 200, "flow-read-only")
	w.exec(`UPDATE flag.feature_flags SET enabled=true WHERE key='finance.fees' AND unit_id=$1`, w.unit)
	w.restart()
	w.clock.now = w.clock.Now().AddDate(1, 0, 0)
	state("lapsed", 200, "module-read-only")
	w.clock.now = time.Date(2020, 1, 6, 3, 0, 0, 0, time.UTC)
	state("off", 403, "module-not-active")
}
