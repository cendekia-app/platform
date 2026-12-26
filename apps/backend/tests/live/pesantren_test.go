//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedPesantren adds a pesantren without a dormitory. The spec builds one for each class and names who keeps the health post.
func seedPesantren(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.pesantren = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Barokah", institution: "Pondok Contoh Barokah", name: "Pesantren Contoh Barokah", level: "pesantren",
		modules: []string{"boarding"}, flags: []string{"boarding.residence", "boarding.health_post", "admission.office", "admission.online"}, born: "2013-08-09", phone: "+62812400",
		staff: []packStaff{
			{"psn_operator", "Wahyu Tata Usaha", "operator", "operator"},
			{"psn_caretaker", "Halimah Pengasuh", "teacher", "teacher"},
			{"psn_keeper", "Asma Petugas Kesehatan", "teacher", "teacher"},
			{"psn_principal", "Lukman Pengasuh Pondok", "principal", "principal"},
		},
		classes: []packClass{
			{"Wustha 1", "psn_guardian", [][2]string{{"Zulfa Khairunnisa", "Ida Khairunnisa"}, {"Inayah Safitri", "Yuli Safitri"}, {"Rahma Aulia", "Santi Aulia"}}},
			{"Wustha 2", "psn_second_guardian", [][2]string{{"Hafshah Mutia", "Erna Mutia"}, {"Laila Badriyah", "Nining Badriyah"}, {"Syakira Dewi", "Tika Dewi"}}},
		},
	}).unit
}
