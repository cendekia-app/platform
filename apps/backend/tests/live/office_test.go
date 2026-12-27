//go:build e2e

package live

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedOffice adds a foundation with one school and an office. Both keep books, each with a treasurer of its own.
func seedOffice(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	flags := []string{"accounting.books", "consolidation.foundation"}
	made := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Sejahtera", institution: "Perguruan Contoh Sejahtera", name: "SD Contoh Sejahtera", level: "sd",
		flags: flags, phone: "+62812500",
		staff: []packStaff{
			{"csr_operator", "Nia Tata Usaha", "operator", "operator"},
			{"csr_treasurer", "Hasan Bendahara", "treasurer", "treasurer"},
		},
	})
	out.paying, out.office = made.unit, value.NewID()
	staff, account := value.NewID(), value.NewID()
	out.accounts["office_treasurer"] = account
	b := &pgx.Batch{}
	b.Queue("INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'Kantor Yayasan Contoh Sejahtera',institution_id,'office' FROM org.unit WHERE id=$2", out.office, out.paying)
	for _, flag := range flags {
		b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)", flag, out.office)
	}
	// The treasurer of the office belongs to the same foundation as the one of the school.
	b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) SELECT $1,$2,foundation_id,'Laila Bendahara Yayasan','laila bendahara yayasan','female' FROM people.staff WHERE unit_id=$3 LIMIT 1", staff, out.office, out.paying)
	b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) SELECT $1,$2,$3,foundation_id,'treasurer','2026-07-01' FROM people.staff WHERE id=$3", value.NewID(), out.office, staff)
	b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) SELECT $1,$2,'staff',$3,foundation_id FROM people.staff WHERE id=$3", account, account.String(), staff)
	b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) SELECT $1,$2,foundation_id,false FROM people.staff WHERE id=$3", out.office, account, staff)
	b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'treasurer')", out.office, account)
	ownerExec(t, d, b)
	entitle(t, d, made.foundation, []value.ID{out.office})

	today := value.Today(value.SystemClock{}).MidnightUTC()
	since := today.AddDate(0, -2, 1-today.Day()).Format("2006-01-02")
	for unit, treasurer := range map[value.ID]value.ID{out.paying: out.accounts["csr_treasurer"], out.office: account} {
		made.post(treasurer, unit, "/accounting/books", fmt.Sprintf(`{"firstMonth":7,"since":%q}`, since))
	}
}
