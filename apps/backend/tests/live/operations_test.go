//go:build e2e

package live

import (
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/tests/testpg"
)

// Use the canteen school's existing teacher, office, principal and treasury accounts.
func seedOperations(t *testing.T, d *testpg.Database, unit value.ID) {
	t.Helper()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'procurement',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('procurement.purchasing',$1,true),('procurement.inventory',$1,true),('procurement.repairs',$1,true)", unit)
	ownerExec(t, d, b)
}

func seedGate(t *testing.T, d *testpg.Database, unit, foundation value.ID) value.ID {
	t.Helper()
	purpose := value.NewID()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'security',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('security.gate',$1,true)", unit)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'early_leave','Pulang awal','Izin pulang','gate')", purpose, foundation)
	ownerExec(t, d, b)
	return purpose
}

func seedEventPlans(t *testing.T, d *testpg.Database, unit, foundation value.ID) value.ID {
	t.Helper()
	purpose := value.NewID()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'events',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('events.programme',$1,true)", unit)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_event','Acara','Izin acara','event')", purpose, foundation)
	ownerExec(t, d, b)
	return purpose
}

func seedTransport(t *testing.T, d *testpg.Database, unit, foundation value.ID) value.ID {
	t.Helper()
	purpose := value.NewID()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'transport',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('transport.shuttle',$1,true)", unit)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_transport','Antar jemput','Layanan antar jemput murid','bus')", purpose, foundation)
	ownerExec(t, d, b)
	return purpose
}

func seedShuttleFees(t *testing.T, d *testpg.Database, unit, foundation value.ID, start, end value.Date) value.ID {
	t.Helper()
	id := value.NewID()
	b := &pgx.Batch{}
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('finance.fees',$1,true)", unit)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'fee_administration','Tagihan','Administrasi tagihan','fare')", id, foundation)
	b.Queue(`INSERT INTO org.fee_authority(id,unit_id,revision,ownership,education_stream,allowed_fee_kinds,accept_voluntary,relief_approved,custody_approved,opening_approved,valid_from,valid_through,issuer,decree_number,decreed_on,jurisdiction,status,proposed_by,proposed_at,decided_by,decided_at,decision_note)
 VALUES ($1,$2,1,'private','madrasah','{activity}',false,true,true,false,$3,$4,'Pengurus yayasan','012/SK/2026',$3,'Dinas Contoh','approved',$5,now(),$6,now(),'Sesuai SK')`, value.NewID(), unit, start, end, value.NewID(), value.NewID())
	ownerExec(t, d, b)
	return id
}

func (p packed) publishFare(out *school, today, end value.Date) {
	p.t.Helper()
	plan := p.post(out.accounts["ktn_treasurer"], p.unit, "/finance/fee-plans", fmt.Sprintf(`{"schoolYearId":%q,"feeCode":"shuttle","kind":"activity","title":"Antar jemput semester ini","amount":150000,"schedule":{"opensOn":%q,"closesOn":%q,"eligibilityOn":%q,"dueOn":%q}}`, p.year, today, end, today, today.AddDays(7)))
	p.post(out.accounts["ktn_principal"], p.unit, fmt.Sprintf("/finance/fee-plans/%v/publish", plan["id"]), "", "If-Match", fmt.Sprintf(`"%v"`, plan["version"]))
}

func seedMeals(t *testing.T, d *testpg.Database, unit, foundation value.ID) value.ID {
	t.Helper()
	purpose := value.NewID()
	b := &pgx.Batch{}
	b.Queue(`INSERT INTO entitlement.activation(id,agreement_id,unit_id,module,starts_on,ends_on,created_by)
 SELECT $1,agreement_id,unit_id,'meals',starts_on,ends_on,created_by FROM entitlement.activation WHERE unit_id=$2 AND module='core'`, value.NewID(), unit)
	b.Queue("INSERT INTO flag.feature_flags(key,unit_id,enabled) VALUES ('meals.kitchen',$1,true),('people.biodata',$1,true)", unit)
	b.Queue("INSERT INTO privacy.consent_purpose(id,foundation_id,code,title,description,submission_key) VALUES ($1,$2,'school_meals','Makanan','Izin makan','meal')", purpose, foundation)
	ownerExec(t, d, b)
	return purpose
}
