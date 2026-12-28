//go:build e2e

package live

import (
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// seedNextSchool gives the foundation of the kindergarten a primary school, an office and a board, so its pupils have a
// school to go on to (spec 0057). One operator works in all three units.
func seedNextSchool(t *testing.T, d *testpg.Database, out *school) {
	t.Helper()
	var foundation, operator value.ID
	b := &pgx.Batch{}
	b.Queue("SELECT foundation_id, staff_id FROM auth.account WHERE id=$1", out.accounts["tk_operator"]).QueryRow(func(row pgx.Row) error { return row.Scan(&foundation, &operator) })
	out.nextSchool, out.nextOffice = value.NewID(), value.NewID()
	units := []value.ID{out.nextSchool, out.nextOffice}
	for i, unit := range [][2]string{{"SD Contoh Tunas", "sd"}, {"Kantor Yayasan Contoh Tunas", "office"}} {
		b.Queue("INSERT INTO org.unit(id,name,institution_id,level) SELECT $1,$3,institution_id,$4 FROM org.unit WHERE id=$2", units[i], out.preschool, unit[0], unit[1])
	}
	ownerExec(t, d, b)
	entitle(t, d, foundation, units)

	today := value.Today(value.SystemClock{})
	year, start, end := value.NewID(), today.AddDays(-120), today.AddDays(240)
	b = &pgx.Batch{}
	b.Queue("INSERT INTO roster.school_year(id,unit_id,name,starts_on,ends_on,status) VALUES ($1,$2,'2027/2028',$3,$4,'planned')", year, out.nextSchool, start, end)
	b.Queue("INSERT INTO roster.semester(id,unit_id,school_year_id,number,starts_on,ends_on) VALUES ($1,$2,$3,1,$4,$5),($6,$2,$3,2,$7,$8)", value.NewID(), out.nextSchool, year, start, today.AddDays(60), value.NewID(), today.AddDays(61), end)
	b.Queue("INSERT INTO roster.grade_level(id,unit_id,code,name,position) VALUES ($1,$2,'one','Kelas 1',1)", value.NewID(), out.nextSchool)
	for _, unit := range append(units, out.preschool) {
		b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.central',$1,true)", unit)
	}
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('admission.office',$1,true),('admission.online',$1,true)", out.nextSchool)
	member := func(account, unit value.ID, role string, readOnly bool) {
		b.Queue("INSERT INTO access.membership(unit_id,account_id,foundation_id,read_only) VALUES ($1,$2,$3,$4)", unit, account, foundation, readOnly)
		b.Queue("INSERT INTO access.membership_role(unit_id,account_id,role) VALUES ($1,$2,$3)", unit, account, role)
	}
	assign := func(staff, unit value.ID, position string) {
		b.Queue("INSERT INTO people.staff_assignment(id,unit_id,staff_id,foundation_id,position,starts_on) VALUES ($1,$2,$3,$4,$5,$6)", value.NewID(), unit, staff, foundation, position, start)
	}
	for _, unit := range units {
		assign(operator, unit, "operator")
		member(out.accounts["tk_operator"], unit, "operator", false)
	}
	head, principal, board := value.NewID(), value.NewID(), value.NewID()
	out.accounts["next_principal"], out.accounts["tk_board"] = principal, board
	b.Queue("INSERT INTO people.staff(id,unit_id,foundation_id,full_name,name_key,gender) VALUES ($1,$2,$3,'Ratna Kepala SD','ratna kepala sd','female')", head, out.nextSchool, foundation)
	assign(head, out.nextSchool, "principal")
	b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,staff_id,foundation_id) VALUES ($1,$2,'staff',$3,$4)", principal, principal.String(), head, foundation)
	member(principal, out.nextSchool, "principal", false)
	assign(head, out.preschool, "principal") // one head leads both schools
	member(principal, out.preschool, "principal", false)
	b.Queue("INSERT INTO auth.account(id,clerk_user_id,kind,foundation_id) VALUES ($1,$2,'board',$3)", board, board.String(), foundation)
	b.Queue("INSERT INTO access.board_grant(foundation_id,account_id,created_at) VALUES ($1,$2,now())", foundation, board)
	for _, unit := range append(units, out.preschool) {
		member(board, unit, "foundation_board", true)
	}
	ownerExec(t, d, b)
}
