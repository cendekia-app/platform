//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedCanteenSchool adds a school that may keep pocket money. It has no rules, no stall and no record.
func seedCanteenSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	made := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Amanah", institution: "Perguruan Contoh Amanah", name: "MTs Contoh Amanah", level: "mts",
		modules: []string{"canteen", "communication"}, flags: []string{"canteen.pocket_money", "communication.announcements", "communication.school_site"}, born: "2013-05-06", phone: "+62812900",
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
	made.readyForSite(d, "10000071", "Jalan Contoh Raya 71", "Kota Contoh")
	out.canteen = made.unit
}
