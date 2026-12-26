//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedInclusiveSchool adds a primary school without a learning plan. The spec names who writes them.
func seedInclusiveSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.inclusive = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Setara", institution: "Sekolah Contoh Setara", name: "SD Inklusif Contoh Setara", level: "sd",
		modules: []string{"inclusive"}, flags: []string{"inclusive.learning_plans"}, born: "2018-05-06", phone: "+62812500",
		staff: []packStaff{
			{"ink_operator", "Winda Tata Usaha", "operator", "operator"},
			{"ink_teacher", "Agus Wali Kelas", "teacher", "homeroom_teacher"},
			{"ink_support", "Mira Guru Pembimbing", "teacher", "teacher"},
			{"ink_principal", "Retno Kepala Sekolah", "principal", "principal"},
		},
		classes: []packClass{
			{"3 Anggrek", "ink_guardian", [][2]string{{"Kinanti Ayu", "Ratna Ayu"}, {"Tiara Puspita", "Endah Puspita"}}},
			{"3 Dahlia", "ink_second_guardian", [][2]string{{"Salwa Nuraini", "Murni Nuraini"}, {"Gendis Larasati", "Sri Larasati"}}},
		},
	}).unit
}
