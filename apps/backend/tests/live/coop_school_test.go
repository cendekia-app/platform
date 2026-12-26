//go:build e2e

package live

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedCoopSchool adds a school whose cooperative made a profit last year that nobody divided yet.
func seedCoopSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	made := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Bersama", institution: "Perguruan Contoh Bersama", name: "SMP Contoh Bersama", level: "smp",
		modules: []string{"coop", "communication"}, flags: []string{"coop.cooperative", "coop.school_goods", "communication.announcements", "communication.school_site"}, born: "2013-06-07", phone: "+62813100",
		staff: []packStaff{
			{"kop_operator", "Rini Tata Usaha", "operator", "operator"},
			{"kop_officer", "Bambang Pengurus Koperasi", "teacher", "teacher"},
			{"kop_supervisor", "Endah Pengawas Koperasi", "teacher", "teacher"},
			{"kop_member", "Yuni Guru IPA", "teacher", "teacher"},
			{"kop_principal", "Sutrisno Kepala Sekolah", "principal", "principal"},
		},
		classes: []packClass{
			{"VII Ibnu Sina", "kop_guardian", [][2]string{{"Alya Prameswari", "Dewi Prameswari"}, {"Keisha Amalia", "Lina Amalia"}}},
			{"VIII Al Farabi", "kop_second_guardian", [][2]string{{"Nadira Salsabila", "Rosa Salsabila"}, {"Tiara Andini", "Wulan Andini"}}},
		},
	})
	out.coop = made.unit
	made.readyForSite(d, "10000072", "Jalan Contoh Timur 8", "Kabupaten Contoh")
	staff := func(account string) (id value.ID) {
		if err := d.Owner.QueryRow(t.Context(), "SELECT staff_id FROM auth.account WHERE id=$1", out.accounts[account]).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	rules := &pgx.Batch{}
	rules.Queue("INSERT INTO coop.rules(unit_id,entry,regular) VALUES($1,50000,20000)", made.unit)
	for account, role := range map[string]string{"kop_officer": "officer", "kop_supervisor": "supervisor"} {
		rules.Queue("INSERT INTO coop.task(id,unit_id,staff_id,role,since,since_by) VALUES($1,$2,$3,$4,now(),$5)", value.NewID(), made.unit, staff(account), role, out.accounts["kop_principal"])
	}
	ownerExec(t, d, rules)
	officer := out.accounts["kop_officer"]
	post := func(path, key, body string) map[string]any {
		return made.post(officer, made.unit, "/coop"+path, body, "Idempotency-Key", key)
	}
	members := make([]any, 0, 3)
	for _, account := range []string{"kop_officer", "kop_supervisor", "kop_member"} {
		members = append(members, made.post(officer, made.unit, "/coop/members", fmt.Sprintf(`{"staffId":%q}`, staff(account)))["id"])
	}
	post("/savings", "entry", fmt.Sprintf(`{"kind":"entry","via":"cash","note":"","entries":[{"memberId":%q,"amount":50000},{"memberId":%q,"amount":50000},{"memberId":%q,"amount":50000}]}`, members...))
	post("/savings", "voluntary", fmt.Sprintf(`{"kind":"voluntary","via":"cash","note":"","entries":[{"memberId":%q,"amount":250000},{"memberId":%q,"amount":100000},{"memberId":%q,"amount":400000}]}`, members...))
	made.post(officer, made.unit, "/coop/products", `{"name":"Buku tulis","kind":"general","about":"","variants":[{"label":"","price":6000}]}`)
	var book value.ID
	if err := d.Owner.QueryRow(t.Context(), "SELECT id FROM coop.variant WHERE unit_id=$1", made.unit).Scan(&book); err != nil {
		t.Fatal(err)
	}
	post("/goods", "books", fmt.Sprintf(`{"via":"cash","note":"Toko Sumber Ilmu","items":[{"variantId":%q,"quantity":150,"cost":600000}]}`, book))
	post("/sales", "to-member", fmt.Sprintf(`{"memberId":%q,"via":"cash","items":[{"variantId":%q,"quantity":20}],"total":120000}`, members[2], book))
	post("/sales", "to-anybody", fmt.Sprintf(`{"via":"cash","items":[{"variantId":%q,"quantity":100}],"total":600000}`, book))
	post("/money", "bags", `{"kind":"expense","via":"cash","amount":15000,"note":"Kantong plastik"}`)

	// All of that happened a year ago.
	b := &pgx.Batch{}
	for _, table := range []string{"ledger_journal", "ledger_posting", "movement", "member"} {
		b.Queue("ALTER TABLE coop." + table + " DISABLE TRIGGER ALL")
	}
	b.Queue("UPDATE coop.ledger_journal SET posted_on=(posted_on-interval '1 year')::date WHERE unit_id=$1", made.unit)
	b.Queue("UPDATE coop.ledger_posting SET posted_on=(posted_on-interval '1 year')::date WHERE unit_id=$1", made.unit)
	b.Queue("UPDATE coop.movement SET day=(day-interval '1 year')::date,recorded_at=recorded_at-interval '1 year' WHERE unit_id=$1", made.unit)
	b.Queue("UPDATE coop.member SET joined_on=(joined_on-interval '1 year')::date WHERE unit_id=$1", made.unit)
	for _, table := range []string{"ledger_journal", "ledger_posting", "movement", "member"} {
		b.Queue("ALTER TABLE coop." + table + " ENABLE TRIGGER ALL")
	}
	ownerExec(t, d, b)
}
