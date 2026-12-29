package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/db"
	"github.com/cendekia-app/platform/apps/backend/kernel/event"
	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/access"
	"github.com/cendekia-app/platform/apps/backend/modules/auth"
	a "github.com/cendekia-app/platform/apps/backend/modules/notify/internal/application"
	"github.com/cendekia-app/platform/apps/backend/modules/org"
)

type Consumers struct {
	Store    *Store
	Peers    org.RelayDirectory
	Accounts auth.Service
	Org      org.Service
	Log      *slog.Logger
}

type route struct {
	template                       a.Template
	permission, scope, label, path string
}

var routes = map[string]route{
	access.OperatorExpiryRefused:           {template: a.WorkStatus},
	"finance.handover_submitted":           {a.VerificationPending, "finance.handover.count", "holders", "", ""},
	"finance.withdrawal_requested":         {a.ApprovalRequested, "finance.withdrawal.approve", "holders", "Penarikan", ""},
	"finance.payout_requested":             {a.ApprovalRequested, "finance.payout_batch.approve", "holders", "Pembagian tabungan", ""},
	"finance.deposit_correction_requested": {a.ApprovalRequested, "finance.correction.approve", "holders", "Koreksi setoran", ""},
	"finance.purpose_proposed":             {a.ApprovalRequested, "finance.purpose.approve", "holders", "Keperluan", ""},
	"finance.deduction_requested":          {a.ApprovalRequested, "finance.deduction.approve", "holders", "Potongan", ""},
	"finance.handover_closed":              {a.FinanceStatus, "finance.handover.read", "holder", "Serah terima selesai", "/savings/handovers"},
	"finance.handover_disputed":            {a.FinanceStatus, "finance.handover.read", "holder-principal", "Serah terima berselisih", "/savings/handovers"},
	"finance.shortage_recorded":            {a.FinanceStatus, "finance.cash_difference.read", "principal", "Selisih kas tercatat", "/savings/closing"},
	"finance.day_closed":                   {a.FinanceStatus, "finance.day_close.read", "principal", "Kas harian ditutup", "/savings/closing"},
	"finance.deposit_correction_decided":   {a.FinanceStatus, "finance.correction.read", "requester", "Koreksi setoran diputuskan", "/finance/savings"},
	"finance.deduction_approved":           {a.FinanceStatus, "finance.deduction.read", "requester", "Potongan disetujui", "/savings/deductions"},
	"finance.deduction_declined":           {a.FinanceStatus, "finance.deduction.read", "requester", "Potongan ditolak", "/savings/deductions"},
	"finance.deduction_expired":            {a.FinanceStatus, "finance.deduction.read", "requester", "Potongan kedaluwarsa", "/savings/deductions"},
	"finance.withdrawal_paid":              {a.FinanceStatus, "finance.withdrawal.read", "requester", "Penarikan dibayar", "/savings/withdrawals"},
	"finance.purpose_payment_paid":         {a.FinanceStatus, "finance.purpose_payment.read", "requester", "Pembayaran selesai", "/savings/purpose-payments"},
	"finance.weekly_report_ready":          {a.WeeklyReportReady, "finance.weekly_report.read", "principal", "", "/bookkeeping/weekly"},
	"finance.fees_overdue":                 {a.WorkStatus, "finance.fee_aging.read", "holder", "tagihan melewati jatuh tempo", "/billing/receivables"},
	"access.membership_changed":            {a.WorkStatus, "notify.notification.read", "requester", "Hak akses berubah", "/my-account/profile"},
	"roster.homeroom_assigned":             {a.WorkStatus, "roster.class_group.read", "assigned", "Penugasan wali kelas berubah", "/tasks"},
	"people.guardian_pin_locked":           {a.WorkStatus, "people.guardian.reset_pin", "operator", "PIN wali terkunci", "/people-data/guardians"},
	"importer.export_completed":            {a.WorkStatus, "importer.export.read", "requester", "Ekspor selesai", "/tasks"},
	"privacy.request_due_soon":             {a.WorkStatus, "privacy.request.read", "principal-operator", "Permintaan data mendekati batas waktu", "/tasks"},
	"setting.policy_change_proposed":       {a.WorkStatus, "setting.policy.approve", "principal", "Perubahan kebijakan diajukan", "/approvals"},
	"setting.policy_changed":               {a.WorkStatus, "setting.policy.read", "requester", "Kebijakan berubah", "/tasks"},
	"billing.support_answered":             {a.WorkStatus, "billing.support_question.read", "requester", "Cendekia menjawab pertanyaan Anda", "/help/questions/"},
	"auth.account_deactivated":             {}, "audit.chain_broken": {}, "notify.email_queued": {},
}

type refs struct {
	Maker     value.ID `json:"requested_by"`
	Proposer  value.ID `json:"proposed_by"`
	Account   value.ID `json:"accountId"`
	Requester value.ID `json:"requestedBy"`
	Holder    value.ID `json:"holder_staff_id"`
	Assigned  value.ID `json:"staffId"`
	Class     value.ID `json:"classGroupId"`
	Delivery  value.ID `json:"delivery_id"`
	Bills     int32    `json:"invoice_count"`
	Question  value.ID `json:"questionId"`
}

func (c Consumers) Subscribe(bus event.Bus) error {
	for name := range routes {
		if err := bus.Subscribe(name, "notify.route", c.Handle); err != nil {
			return err
		}
	}
	return nil
}

func (c Consumers) Handle(ctx context.Context, e event.Event) error {
	scope, ok := tenancy.From(ctx)
	if !ok || scope.Unit != e.UnitID {
		return errors.New("notify: invalid unit")
	}
	var r refs
	if err := json.Unmarshal(e.Payload, &r); err != nil {
		return fmt.Errorf("decode notice source: %w", err)
	}
	return event.Once(ctx, c.Store.Pool, "notify.route", e, func(ctx context.Context, tx pgx.Tx) error {
		switch e.Name {
		case "notify.email_queued":
			return c.Store.send(ctx, tx, r.Delivery)
		case "audit.chain_broken":
			c.Log.ErrorContext(ctx, "audit-chain-broken", "unit", e.UnitID)
			return nil
		}
		unit, err := c.Org.Unit(ctx, e.UnitID)
		if err != nil {
			return err
		}
		scope.Foundation = unit.FoundationID
		ctx = tenancy.With(ctx, scope)
		if e.Name == access.OperatorExpiryRefused {
			return c.refusal(ctx, tx, e, scope)
		}
		var staff value.ID
		for _, id := range []value.ID{r.Maker, r.Proposer, r.Account, r.Requester} {
			if id == (value.ID{}) {
				continue
			}
			r.Maker = id
			account, lookupErr := c.makerAccount(ctx, e.Name, id)
			if errors.Is(lookupErr, auth.ErrNotFound) {
				// Approval recipients are staff IDs. An unknown account cannot safely be excluded.
				if routes[e.Name].excludesMaker() {
					return c.noRecipient(ctx, tx, e)
				}
				break
			}
			if lookupErr != nil {
				return lookupErr
			}
			r.Maker = account.ID
			if account.StaffID != nil {
				staff = *account.StaffID
			}
			break
		}
		if e.Name == "auth.account_deactivated" {
			_, err = tx.Exec(ctx, `UPDATE email_delivery SET status='suppressed',error_code='account_inactive',secret_params=NULL,
    final_at=$1,version=version+1 WHERE recipient_staff_id=$2 AND status IN ('queued','rate_limited')`, c.Store.Clock.Now(), staff)
			return queryError("Handle", err)
		}
		return c.route(ctx, tx, e, r, staff, unit.Name)
	})
}

// Finance stores the requesting staff member. Access checks use the sign-in account.
func (c Consumers) makerAccount(ctx context.Context, name string, id value.ID) (auth.AccountInfo, error) {
	if !strings.HasPrefix(name, "finance.") {
		return c.Accounts.Account(ctx, id)
	}
	account, err := c.Accounts.AccountOfStaff(ctx, id)
	if err == nil && (account.StaffID == nil || *account.StaffID != id) {
		return auth.AccountInfo{}, auth.ErrNotFound
	}
	return account, err
}

func (c Consumers) route(ctx context.Context, tx pgx.Tx, e event.Event, r refs, staff value.ID, unit string) error {
	rule := routes[e.Name]
	target := access.Target{}
	if r.Maker != (value.ID{}) {
		target.Maker = &r.Maker
	}
	if r.Holder != (value.ID{}) {
		target.HolderStaff = &r.Holder
	}
	if r.Class != (value.ID{}) {
		target.ClassGroupID = &r.Class
	}
	holders, err := c.Store.Access.HoldersOf(ctx, rule.permission, target)
	if err != nil {
		return err
	}
	recipients, err := c.filter(ctx, rule, r, staff, holders)
	if err != nil {
		return err
	}
	if len(recipients) == 0 {
		return c.noRecipient(ctx, tx, e)
	}
	p := map[string]string{"unitName": unit}
	switch rule.template {
	case a.ApprovalRequested:
		p["requestKind"] = rule.label
		p["count"] = "1"
	case a.VerificationPending:
		p["count"] = "1"
	case a.WeeklyReportReady:
		p["link"] = rule.path
	case a.Invitation, a.SignInReset, a.SignInMoved, a.IncidentNotice:
		return a.ErrInvalidMessage
	case a.FinanceStatus, a.WorkStatus:
		p["statusLabel"] = rule.label
		if r.Bills > 0 {
			p["statusLabel"] = strconv.Itoa(int(r.Bills)) + " " + rule.label
		}
		p["link"] = rule.link(r)
	}
	for group := range slices.Chunk(recipients, 50) {
		if err = c.Store.Enqueue(ctx, tx, a.Message{To: group, Template: rule.template, SourceKey: e.ID.String(), Params: p}); err != nil {
			return err
		}
	}
	return nil
}

func (c Consumers) filter(ctx context.Context, rule route, r refs, staff value.ID, holders []value.ID) ([]a.Recipient, error) {
	allowed := map[value.ID]bool{}
	for _, role := range strings.Split(rule.scope, "-") {
		switch role {
		case "holder":
			allowed[r.Holder] = true
		case "requester":
			allowed[staff] = true
		case "assigned":
			allowed[r.Assigned] = true
		case "principal", "operator":
			ids, err := c.Store.Access.MembersWithRole(ctx, role)
			if err != nil {
				return nil, err
			}
			for _, id := range ids {
				allowed[id] = true
			}
		}
	}
	var result []a.Recipient
	for _, id := range holders {
		if rule.excludesMaker() && (id == staff || id == r.Maker) {
			continue
		}
		if rule.scope == "holders" || allowed[id] {
			result = append(result, a.Recipient{StaffID: id})
		}
	}
	return result, nil
}

// link is the page of the notice; a page of questions opens the one the event is about.
func (r route) link(about refs) string {
	if about.Question == (value.ID{}) {
		return r.path
	}
	return r.path + about.Question.String()
}

func (r route) excludesMaker() bool {
	return r.template == a.ApprovalRequested || r.permission == "setting.policy.approve"
}

func (c Consumers) noRecipient(ctx context.Context, tx pgx.Tx, e event.Event) error {
	c.Log.WarnContext(ctx, "notify-no-recipient", "unit", e.UnitID, "template", routes[e.Name].template)
	_, err := tx.Exec(ctx, "UPDATE inbox SET outcome='no_recipient' WHERE event_id=$1 AND handler='notify.route'", e.ID)
	return queryError("route", err)
}

// Keep sibling notices in their own inboxes. A staff member with several
// assignments gets the source unit first, then the first sibling in ID order.
func (c Consumers) refusal(ctx context.Context, tx pgx.Tx, e event.Event, scope tenancy.Scope) error {
	params, err := refusalParams(e)
	if err != nil {
		return err
	}
	if scope.Foundation == (value.ID{}) || c.Peers == nil {
		return errors.New("notify: missing foundation directory")
	}
	peers, err := c.Peers.FoundationPeers(ctx)
	if err != nil {
		return err
	}
	seen := map[value.ID]bool{}
	for _, unit := range append([]value.ID{e.UnitID}, peers...) {
		scope.Unit = unit
		scoped := tenancy.With(ctx, scope)
		var ids []value.ID
		if unit == e.UnitID {
			ids, err = c.Store.Access.HoldersOf(scoped, "access.membership.create", access.Target{})
		} else {
			ids, err = c.Store.Access.MembersWithRole(scoped, "operator")
		}
		if err != nil {
			return err
		}
		to := uniqueRecipients(ids, seen)
		if err := db.ScopeTx(scoped, tx); err != nil {
			return err
		}
		for group := range slices.Chunk(to, 50) {
			if err := c.Store.Enqueue(scoped, tx, a.Message{Template: a.WorkStatus, To: group, Params: params, SourceKey: e.ID.String()}); err != nil {
				return err
			}
		}
	}
	if err := db.ScopeTx(ctx, tx); err != nil {
		return err
	}
	if len(seen) == 0 {
		return c.noRecipient(ctx, tx, e)
	}
	return nil
}

func uniqueRecipients(ids []value.ID, seen map[value.ID]bool) []a.Recipient {
	var to []a.Recipient
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			to = append(to, a.Recipient{StaffID: id})
		}
	}
	return to
}

func refusalParams(e event.Event) (map[string]string, error) {
	var p access.OperatorExpiryRefusedV1
	if err := json.Unmarshal(e.Payload, &p); err != nil || p.UnitID != e.UnitID || p.AccountID == (value.ID{}) || p.EndsOn.IsZero() {
		return nil, errors.New("notify: invalid operator expiry refusal")
	}
	return map[string]string{
		"unitName":    e.UnitID.String(),
		"statusLabel": fmt.Sprintf("Akses operator terakhir %s tetap aktif setelah %s", p.AccountID, p.EndsOn),
		"link":        "/tasks",
	}, nil
}
