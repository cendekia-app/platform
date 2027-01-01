//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

type mtsUnit struct {
	Unit     value.ID `json:"unit"`
	Semester value.ID `json:"semester"`
	Class    value.ID `json:"classId"`
}

func seedSavingsMadrasah(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.mts = make(map[string]mtsUnit)
	for _, width := range []string{"360", "1280"} {
		prefix := "mts_" + width + "_"
		made := seedPack(t, d, api, idp, out, packSchool{
			foundation: "Yayasan Contoh " + width, institution: "Perguruan Contoh " + width, name: "MTs Contoh " + width, level: "mts",
			flags: []string{"importer.reports", "finance.teller_deposit", "finance.cash_custody", "finance.withdrawal", "finance.day_close"},
			staff: []packStaff{
				{prefix + "operator", "Rani Operator", "operator", "operator"},
				{prefix + "teacher", "Dina Wali Kelas", "teacher", "homeroom_teacher"},
				{prefix + "teller", "Dwi Teller", "administration", "teller"},
				{prefix + "treasurer", "Ani Bendahara", "treasurer", "treasurer"},
				{prefix + "principal", "Sari Kepala Madrasah", "principal", "principal"},
			},
			classes: []packClass{{name: "VII Contoh " + width}},
		})
		out.mts[width] = mtsUnit{made.unit, made.semester, made.classes[0]}
	}
}
