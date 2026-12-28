//go:build e2e

package live

import (
	"net/http"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedCanteenSchool adds a school that may keep pocket money. It has no rules, no stall and no record.
func seedCanteenSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	made := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Amanah", institution: "Perguruan Contoh Amanah", name: "MTs Contoh Amanah", level: "mts",
		module: "canteen", flags: []string{"canteen.pocket_money", "communication.announcements", "communication.school_site"}, born: "2013-05-06", phone: "+62812900",
		staff: []packStaff{
			{"ktn_operator", "Yusuf Tata Usaha", "operator", "operator"},
			{"ktn_keeper", "Nurul Petugas Uang Saku", "teacher", "teacher"},
			{"ktn_cashier", "Sari Penjaga Kantin", "teacher", "teacher"},
			{"ktn_treasurer", "Ratna Bendahara", "treasurer", "treasurer"},
			{"ktn_principal", "Mahmud Kepala Madrasah", "principal", "principal"},
		},
		classes: []packClass{
			{"VII Khadijah", "ktn_guardian", [][2]string{{"Kirana Maharani", "Tuti Maharani"}, {"Salsabila Azzahra", "Nur Azzahra"}, {"Aqila Ramadhani", "Rini Ramadhani"}}},
			{"VIII Aisyah", "ktn_second_guardian", [][2]string{{"Naura Kamila", "Wati Kamila"}, {"Hilya Nafisah", "Umi Nafisah"}, {"Shafira Anjani", "Lia Anjani"}}},
		},
	})
	made.readyForSite(d, "10000071", "Jalan Contoh Raya 71")
	out.canteen = made.unit
}

// The worker can first receive an enrolment after the public profile is ready.
func TestLiveCanteenSavingsClearance(t *testing.T) {
	if os.Getenv(modeEnv) == "" {
		t.Skip("set CDK_LIVE=test")
	}
	d := pg.NewDatabase(t)
	migrate(t, d.OwnerURL)
	idp := newIdentity(t)
	api := serveAPI(t, d, idp)
	out := school{accounts: make(map[string]value.ID), classes: make(map[string]value.ID), students: make(map[string][]seededStudent)}
	seedCanteenSchool(t, d, api, idp, &out)
	b := &pgx.Batch{}
	b.Queue("SELECT set_config('app.unit_id',$1,true)", out.canteen.String())
	b.Queue(`SELECT finance.require_clearance((SELECT regency FROM org.unit WHERE id=tenancy.current_unit()), '2026-12-27', '2026-12-27')`)
	ownerExec(t, d, b)
}
