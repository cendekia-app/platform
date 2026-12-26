//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedLearningCentre adds a PKBM that also gives courses. It has learners and no programme, group or session. The first
// learner of each class may have an account of their own.
func seedLearningCentre(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.course = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Mandiri", institution: "Pusat Belajar Contoh Mandiri", name: "PKBM Contoh Mandiri", level: "pkbm",
		modules: []string{"course"}, flags: []string{"course.programmes", "access.student_accounts", "admission.office", "admission.online"}, born: "2010-02-03", phone: "+62812600",
		staff: []packStaff{
			{"lkp_operator", "Tuti Tata Usaha", "operator", "operator"},
			{"lkp_tutor", "Hendra Tutor", "teacher", "teacher"},
			{"lkp_principal", "Yanti Ketua PKBM", "principal", "principal"},
		},
		classes: []packClass{
			{"Kelas 7", "lkp_guardian", [][2]string{{"Vina Oktaviani", "Lilis Oktaviani"}, {"Mega Pertiwi", "Tini Pertiwi"}}},
			{"Kelas 8", "lkp_second_guardian", [][2]string{{"Wulan Septiani", "Euis Septiani"}, {"Citra Melati", "Nani Melati"}}},
		},
	}).unit
	studentAccounts(t, d, out, out.course, "Kelas 7", "Kelas 8")
}
