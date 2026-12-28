import type { FeeInvoice } from "@cendekia/api-client/finance";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Avatar } from "@cendekia/ui/components/avatar";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Checkbox } from "@cendekia/ui/components/checkbox";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { Skeleton } from "@cendekia/ui/components/skeleton";

import { errorMessage } from "~/api/errors";
import type { Found } from "~/components/directory/person-picker";

import { amounts, type Edits } from "../model/payment";
import { shortDay } from "../model/periods";

/** What one pupil owes, and how much of each bill is settled now. */
export function PupilBills({
  person,
  query,
  edits,
  only,
  disabled,
  onEdit,
  onRemove,
}: {
  person: Found;
  query:
    | {
        data?: { items: FeeInvoice[]; countPending: boolean };
        isPending: boolean;
        error: Error | null;
      }
    | undefined;
  edits: Edits;
  /** The one pupil on the desk is swapped for another; one of several is taken off. */
  only: boolean;
  disabled: boolean;
  onEdit: (id: string, amount: number | null) => void;
  onRemove: () => void;
}) {
  const { items: rows, countPending } = query?.data ?? { items: [], countPending: false };
  const paid = amounts(rows, edits);
  return (
    <Card>
      <header className="flex items-center gap-3 border-b px-4 py-3">
        <Avatar name={person.name} size="sm" aria-hidden="true" />
        <h2 className="min-w-0 flex-1 truncate text-base font-semibold">{person.name}</h2>
        <Button
          variant="ghost"
          disabled={disabled}
          aria-label={only ? undefined : m.fee_remove_student({ name: person.name })}
          onClick={onRemove}
        >
          {only ? m.fee_change_student() : m.fee_remove()}
        </Button>
      </header>
      {countPending && (
        <output className="p-4 text-sm text-muted-foreground">{m.fee_count_pending()}</output>
      )}
      {query?.error ? (
        <p role="alert" className="p-4 text-sm text-destructive-ink">
          {errorMessage(query.error)}
        </p>
      ) : query?.isPending ? (
        <div className="p-4">
          <Skeleton className="h-16" />
        </div>
      ) : rows.length === 0 ? (
        countPending ? null : (
          <output className="p-4 text-sm text-muted-foreground">{m.fee_no_bills()}</output>
        )
      ) : (
        <ul className="divide-y">
          {rows.map((bill) => (
            <BillRow
              key={bill.id}
              bill={bill}
              amount={paid[bill.id]}
              disabled={disabled}
              onEdit={(amount) => onEdit(bill.id, amount)}
            />
          ))}
        </ul>
      )}
    </Card>
  );
}

function BillRow({
  bill,
  amount,
  disabled,
  onEdit,
}: {
  bill: FeeInvoice;
  /** Undefined when this bill is not being paid now. */
  amount: number | undefined;
  disabled: boolean;
  onEdit: (amount: number | null) => void;
}) {
  const over = amount !== undefined && amount > bill.balance;
  return (
    <li className="flex flex-col gap-3 px-4 py-3 @xl:flex-row @xl:items-center">
      <label className="flex min-h-11 min-w-0 flex-1 cursor-pointer items-center gap-3">
        <Checkbox
          disabled={disabled}
          checked={amount !== undefined}
          aria-label={m.fee_pay_pick({ title: bill.title })}
          onCheckedChange={(on) => onEdit(on === true ? bill.balance : null)}
        />
        <span className="flex min-w-0 flex-1 flex-col">
          <span className="truncate text-sm font-medium">{bill.title}</span>
          <span
            className={
              bill.overdueDays > 0 ? "text-xs text-warning-ink" : "text-xs text-muted-foreground"
            }
          >
            {bill.overdueDays > 0
              ? m.fee_days_late({ days: bill.overdueDays })
              : m.fee_due_on({ date: shortDay(bill.dueOn) })}
          </span>
        </span>
        <span className="flex shrink-0 flex-col items-end text-sm tabular">
          <span className="font-medium">{formatRupiah(bill.balance)}</span>
          {bill.paidAmount > 0 && (
            <span className="text-xs text-muted-foreground">{m.fee_status_partial()}</span>
          )}
        </span>
      </label>
      {amount !== undefined && (
        <div className="flex flex-col gap-1 pl-7 @xl:w-40 @xl:pl-0">
          <RupiahInput
            aria-label={m.fee_pay_amount_for({ title: bill.title })}
            aria-invalid={over || undefined}
            disabled={disabled}
            value={amount}
            onValueChange={onEdit}
          />
          {over && (
            <span role="alert" className="text-xs text-destructive-ink">
              {m.fee_pay_too_much()}
            </span>
          )}
        </div>
      )}
    </li>
  );
}
