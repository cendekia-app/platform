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

// seedOffice adds a foundation with one school, an office and a board. Both units keep books and have people of their own.
func seedOffice(t *testing.T, d *testpg.Database, api http.Handler, idp identity, out *school) {
	t.Helper()
	flags := []string{"accounting.books", "consolidation.foundation", "consolidation.governance"}
	made := seedPack(t, d, api, idp, out, packSchool{
		foundation: "Yayasan Contoh Sejahtera", institution: "Perguruan Contoh Sejahtera", name: "SD Contoh Sejahtera", level: "sd",
		flags: flags, phone: "+62812500",
		staff: []packStaff{
			{"csr_operator", "Nia Tata Usaha", "operator", "operator"},
			{"csr_treasurer", "Hasan Bendahara", "treasurer", "treasurer"},
			{"csr_principal", "Yusuf Kepala Sekolah", "principal", "principal"},
		},
	})
	out.paying, out.office = made.unit, value.NewID()
	b := &pgx.Batch{}
	b.Queue("INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,'Kantor Yayasan Contoh Sejahtera',institution_id,'office' FROM org.unit WHERE id=$2", out.office, out.paying)
	for _, flag := range flags {
		b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ($1,$2,true)", flag, out.office)
	}
	for _, person := range [][3]string{{"office_treasurer", "Laila Bendahara Yayasan", "treasurer"}, {"office_principal", "Hasyim Ketua Yayasan", "principal"}} {
		staff, account, role := value.NewID(), value.NewID(), person[2]
		out.accounts[person[0]] = account
		b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,$4,lower($4),'female')", staff, out.office, made.foundation, person[1])
		b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,$5,'2026-07-01')", value.NewID(), out.office, staff, made.foundation, role)
		b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)", account, account.String(), staff, made.foundation)
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,false)", out.office, account, made.foundation)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", out.office, account, role)
	}
	board := value.NewID()
	out.accounts["csr_board"] = board
	b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)", board, board.String(), made.foundation)
	b.Queue("INSERT INTO access.board_grant(foundation_id,account_id,created_at) VALUES ($1,$2,now())", made.foundation, board)
	for _, unit := range []value.ID{out.paying, out.office} {
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,true)", unit, board, made.foundation)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,'foundation_board')", unit, board)
	}
	ownerExec(t, d, b)
	entitle(t, d, made.foundation, []value.ID{out.office})

	today := value.Today(value.SystemClock{}).MidnightUTC()
	since := today.AddDate(0, -2, 1-today.Day()).Format("2006-01-02")
	for unit, treasurer := range map[value.ID]value.ID{out.paying: out.accounts["csr_treasurer"], out.office: out.accounts["office_treasurer"]} {
		made.post(treasurer, unit, "/accounting/books", fmt.Sprintf(`{"firstMonth":7,"since":%q}`, since))
	}
}
