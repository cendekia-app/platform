//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedVocationalSchool adds an SMK without partners, internships or competency tests. The first pupil of each class may
// have an account of their own.
func seedVocationalSchool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.vocational = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Karya", institution: "SMK Contoh Karya", name: "SMK Contoh Karya", level: "smk",
		modules: []string{"vocational"}, flags: []string{"vocational.internships", "access.student_accounts", "admission.office", "admission.online"}, born: "2009-03-04", phone: "+62812700",
		staff: []packStaff{
			{"smk_operator", "Wati Tata Usaha", "operator", "operator"},
			{"smk_teacher", "Agus Pembimbing", "teacher", "teacher"},
			{"smk_colleague", "Rina Guru Lain", "teacher", "teacher"},
			{"smk_principal", "Bambang Kepala SMK", "principal", "principal"},
		},
		classes: []packClass{
			{"XI Otomotif", "smk_guardian", [][2]string{{"Galih Prakoso", "Ningsih Prakoso"}, {"Fajar Nugroho", "Partini Nugroho"}}},
			{"XII Otomotif", "smk_second_guardian", [][2]string{{"Rizky Hidayat", "Marni Hidayat"}, {"Yusuf Maulana", "Siti Maulana"}}},
		},
	}).unit
	studentAccounts(t, d, out, out.vocational, "XI Otomotif", "XII Otomotif")
}
