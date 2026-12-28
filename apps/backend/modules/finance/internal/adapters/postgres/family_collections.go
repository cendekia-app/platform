package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/cendekia-app/platform/apps/backend/kernel/tenancy"
	"github.com/cendekia-app/platform/apps/backend/kernel/value"
	"github.com/cendekia-app/platform/apps/backend/modules/audit"
	a "github.com/cendekia-app/platform/apps/backend/modules/finance/internal/application"
)

func (r *FeeRepository) Bills(ctx context.Context, cursor string) (a.ChildBills, error) {
	out := a.ChildBills{Items: []a.ChildBill{}}
	before, err := feeCursor(cursor)
	if err != nil {
		return out, err
	}
	err = r.read(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT id,title,due_on::text,balance,version,instruction_id
 FROM finance.child_bills(coalesce($1::uuid,'ffffffff-ffff-ffff-ffff-ffffffffffff'::uuid))`, optionalFeeID(before))
		if err != nil {
			return feeStorageError("load bills", err)
		}
		defer rows.Close()
		for rows.Next() {
			if len(out.Items) == 50 {
				cursor := out.Items[49].ID.String()
				out.NextCursor = &cursor
				break
			}
			var b a.ChildBill
			if err := rows.Scan(&b.ID, &b.Title, &b.DueOn, &b.Balance, &b.Version, &b.InstructionID); err != nil {
				return feeStorageError("scan bill", err)
			}
			out.Items = append(out.Items, b)
		}
		return rows.Err()
	})
	return out, feeStorageError("child bills", err)
}

func (r *FeeRepository) Request(ctx context.Context, in a.CollectionRequest, key string) (value.ID, error) {
	var id value.ID
	err := r.write(ctx, func(tx pgx.Tx) error {
		var matches, replayed bool
		err := tx.QueryRow(ctx, "SELECT request_id,matches,replayed FROM finance.request_collection($1,$2,$3,$4,$5,$6)", value.NewID(), in.InvoiceID, in.Version, in.Channel, key, r.clock.Now()).Scan(&id, &matches, &replayed)
		if errors.Is(err, pgx.ErrNoRows) {
			return a.FeeNotFound
		}
		if err != nil {
			return feeStorageError("register request", err)
		}
		if !matches {
			return a.FeeError("idempotency-conflict")
		}
		if replayed {
			return nil
		}
		return r.Audit.Record(ctx, tx, audit.Entry{Action: "finance.collection_instruction.create", TargetType: "finance.collection_instruction", TargetID: id})
	})
	return id, feeStorageError("request instruction", err)
}

func (r *FeeRepository) Instruction(ctx context.Context, id value.ID) (a.CollectionInstruction, value.ID, error) {
	out := a.CollectionInstruction{ID: id}
	var binding value.ID
	err := r.read(ctx, func(tx pgx.Tx) error {
		var snapshot []byte
		var remaining value.Rupiah
		var changed, captured bool
		err := tx.QueryRow(ctx, `SELECT invoice_id,channel,merchant,amount,expires_at,binding_id,remaining,changed,captured,receipt
 FROM finance.child_instruction($1)`, id).Scan(&out.InvoiceID, &out.Channel, &out.Merchant, &out.Amount, &out.ExpiresAt, &binding, &remaining, &changed, &captured, &snapshot)
		if errors.Is(err, pgx.ErrNoRows) {
			return a.FeeNotFound
		}
		if err != nil {
			return feeStorageError("load instruction", err)
		}
		switch {
		case len(snapshot) > 0:
			out.Status = "paid"
			if remaining > 0 {
				out.Status = "partial"
			}
			return json.Unmarshal(snapshot, &out.Receipt)
		case captured:
			out.Status = "review"
		case changed:
			out.Status = "changed"
		case !r.clock.Now().Before(out.ExpiresAt):
			out.Status = "expired"
		default:
			out.Status = "pending"
		}
		return nil
	})
	return out, binding, feeStorageError("child instruction", err)
}

// The merchant comes from the provider registry. A browser can only supply a
// bill to request_collection. The service processes the resulting request ID.
func (r *FeeRepository) providerWrite(ctx context.Context, m a.Merchant, operation string, fn func(context.Context, *feeTx) error) error {
	if r.Audit == nil || m.ID == (value.ID{}) || m.Unit == (value.ID{}) || m.Foundation == (value.ID{}) {
		return a.FeeDependency
	}
	// The fee purpose belongs to the foundation. Both IDs come from the registered merchant.
	scope := tenancy.Scope{Unit: m.Unit, Foundation: m.Foundation, Subject: m.ID.String(), Write: true}
	ctx = tenancy.WithActor(tenancy.With(ctx, scope), tenancy.Actor{Kind: tenancy.ActorSystem, Subject: "finance.gateway"})
	return r.write(ctx, func(tx pgx.Tx) error {
		f := feeTx{FeeRepository: r, tx: tx, c: a.FeeCommand{Operation: operation, Subject: m.ID}, today: value.Today(r.clock)}
		if err := f.prepare(ctx, scope); err != nil {
			return err
		}
		return fn(ctx, &f)
	})
}

func (f *feeTx) onlineBill(ctx context.Context, bill value.ID, on value.Date) (a.FeeInvoice, error) {
	_, invoices, err := f.lockAllocations(ctx, []a.FeePaymentSessionPupil{{Allocations: []a.FeeAllocation{{FeeInvoiceID: bill}}}}, on)
	if err == nil {
		err = f.checkReplacement(ctx, &collection{}, []value.ID{bill})
	}
	return invoices[bill], err
}

func (r *FeeRepository) Provision(ctx context.Context, m a.Merchant, id value.ID) error {
	return r.providerWrite(ctx, m, "issueCollectionInstruction", func(ctx context.Context, f *feeTx) error {
		var bill value.ID
		var version int32
		var issued bool
		err := f.tx.QueryRow(ctx, `SELECT q.invoice_id,q.bill_version,d.id IS NOT NULL
 FROM collection_request q LEFT JOIN collection_instruction d USING(unit_id,id)
 JOIN bank_account b ON b.unit_id=q.unit_id AND b.id=$2
 JOIN ledger_account l ON (l.unit_id,l.id)=(b.unit_id,b.ledger_account_id)
 WHERE q.id=$1 AND l.status='open' FOR SHARE OF l`, id, m.Bank).Scan(&bill, &version, &issued)
		if errors.Is(err, pgx.ErrNoRows) {
			return a.FeeCustodyUnavailable
		}
		if err != nil || issued {
			return feeStorageError("resolve school account", err)
		}
		i, err := f.onlineBill(ctx, bill, f.today)
		if err != nil {
			return err
		}
		if i.Version != version {
			return a.FeeVersion
		}
		if i.Balance <= 0 || i.Balance > 100000000 {
			return a.FeeAllocationInvalid
		}
		now := r.clock.Now()
		_, err = f.tx.Exec(ctx, `INSERT INTO collection_instruction(id,binding_id,bank_account_id,merchant,amount,expires_at,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7)`, id, m.ID, m.Bank, m.Name, i.Balance, now.Add(m.Lifetime), now)
		if err != nil {
			return feeStorageError("register instruction", err)
		}
		return r.Audit.Record(ctx, f.tx, audit.Entry{Action: "finance.collection_instruction.issue", TargetType: "finance.collection_instruction", TargetID: id})
	})
}
