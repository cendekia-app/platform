//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedInternationalSchool adds a junior secondary school that teaches the Cambridge curriculum beside the national one.
// The spec adds the subjects with their scale.
func seedInternationalSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.international = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Cakrawala", institution: "Sekolah Contoh Cakrawala", name: "SMP SPK Contoh Cakrawala", level: "smp",
		flags: []string{"grading.report_cards", "admission.office", "admission.online"}, born: "2012-07-08", phone: "+62812800",
		staff: []packStaff{
			{"spk_operator", "Tania Tata Usaha", "operator", "operator"},
			{"spk_teacher", "Arif Guru Fisika", "teacher", "homeroom_teacher"},
			{"spk_principal", "Ratih Kepala SPK", "principal", "principal"},
		},
		classes: []packClass{
			{"Year 8 Maple", "spk_guardian", [][2]string{{"Amara Wijaya", "Sinta Wijaya"}, {"Kenzo Hartono", "Lina Hartono"}}},
			{"Year 9 Cedar", "spk_second_guardian", [][2]string{{"Nadia Kusuma", "Mega Kusuma"}, {"Rafa Santoso", "Vina Santoso"}}},
		},
	}).unit
}
