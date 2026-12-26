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
	out.canteen = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Amanah", institution: "Perguruan Contoh Amanah", name: "MTs Contoh Amanah", level: "mts",
		module: "canteen", flags: []string{"canteen.pocket_money"}, born: "2013-05-06", phone: "+62812700",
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
	}).unit
}
