//go:build e2e

package live

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedPreschool adds a kindergarten with two classes of one teacher and a subject reported in words.
func seedPreschool(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	s := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Tunas", institution: "Perguruan Contoh Tunas", name: "TK Contoh Tunas", level: "tk",
		modules: []string{"preschool"}, flags: []string{"preschool.daily_care", "grading.report_cards", "admission.office", "admission.online"}, born: "2021-03-04", phone: "+62812100",
		staff: []packStaff{{"tk_operator", "Lilis Operator", "operator", "operator"}, {"tk_teacher", "Nia Guru Kelas", "teacher", "homeroom_teacher"}},
		classes: []packClass{
			{"TK A", "tk_guardian", [][2]string{{"Arka Wijaya", "Ratih Wijaya"}, {"Naura Salsabila", "Dian Salsabila"}, {"Rafa Hidayat", "Yanti Hidayat"}, {"Zahra Amelia", "Mira Amelia"}}},
			{"TK B", "tk_second_guardian", [][2]string{{"Bayu Kurnia", "Wulan Kurnia"}, {"Kayla Putri", "Nani Putri"}, {"Raka Mahesa", "Sinta Mahesa"}}},
		},
	})
	out.preschool = s.unit
	subject := s.create(s.operator, s.unit, "/academic/subjects", `{"code":"perkembangan","name":"Perkembangan anak","category":"general","reporting":"narrative","position":1}`)
	for _, class := range s.classes {
		s.call(http.MethodPut, s.operator, s.unit, "/academic/classes/"+class.String()+"/teaching", fmt.Sprintf(`{"schoolYearId":%q,"items":[{"subjectId":%q,"staffId":%q}]}`, s.year, subject, s.teacher), "If-Match", `"0"`)
	}
}
