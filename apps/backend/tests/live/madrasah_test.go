//go:build e2e

package live

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedMadrasah adds an MI whose teacher will hear a circle with pupils of two classes. The spec makes the circles.
func seedMadrasah(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	out.madrasah = seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Cahaya", institution: "Perguruan Contoh Cahaya", name: "MI Contoh Cahaya", level: "mi",
		module: "tahfizh", flags: []string{"tahfizh.progress", "access.student_accounts"}, born: "2016-05-06", phone: "+62812200",
		staff: []packStaff{{"mi_operator", "Ratna Operator", "operator", "operator"}, {"mi_teacher", "Umar Guru Tahfizh", "teacher", "homeroom_teacher"}, {"mi_principal", "Kepala Contoh", "principal", "principal"}},
		classes: []packClass{
			{"MI 5", "mi_guardian", [][2]string{{"Hilmi Ramadhan", "Fitri Ramadhan"}, {"Salma Nuraini", "Endah Nuraini"}, {"Yusuf Maulana", "Ratna Maulana"}}},
			{"MI 6", "mi_second_guardian", [][2]string{{"Aisyah Rahmah", "Lina Rahmah"}, {"Ibrahim Hakim", "Nur Hakim"}, {"Zaki Firdaus", "Wati Firdaus"}}},
		},
	}).unit
	studentAccounts(t, d, out, out.madrasah, "MI 5", "MI 6")
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO org.official_appointment(id,unit_id,position,name,identifier_kind,identifier,effective_from)
 VALUES($1,$2,'principal','Kepala Contoh','niy','123','2026-07-13')`, value.NewID(), out.madrasah)
	ownerExec(t, d, b)
}
