//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedDiniyah adds an MDT Ula with five pupils in each class, the fewest that show a class average. The spec adds the
// subjects and says who teaches them.
func seedDiniyah(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.diniyah = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Pelita", institution: "Diniyah Contoh Pelita", name: "MDT Ula Contoh Pelita", level: "mdt_ula",
		flags: []string{"grading.report_cards"}, born: "2017-02-03", phone: "+62812300",
		staff: []packStaff{
			{"mdt_operator", "Sari Tata Usaha", "operator", "operator"},
			{"mdt_teacher", "Hasan Guru Diniyah", "teacher", "homeroom_teacher"},
			{"mdt_principal", "Mahmud Kepala Diniyah", "principal", "principal"},
		},
		classes: []packClass{
			{"Ula 1", "mdt_guardian", [][2]string{{"Nabila Zahra", "Yanti Zahra"}, {"Fathimah Azka", "Lilis Azka"}, {"Hanifah Putri", "Neneng Putri"}, {"Khansa Amira", "Tuti Amira"}, {"Raihana Syifa", "Wulan Syifa"}}},
			{"Ula 2", "mdt_second_guardian", [][2]string{{"Alifa Kirana", "Dewi Kirana"}, {"Maryam Hasna", "Euis Hasna"}, {"Naura Salsabila", "Imas Salsabila"}, {"Qonita Lestari", "Rini Lestari"}, {"Shofiya Anggraini", "Titin Anggraini"}}},
		},
	}).unit
}
