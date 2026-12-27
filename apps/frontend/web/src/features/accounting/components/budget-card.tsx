import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { RupiahInput } from "@cendekia/ui/components/rupiah-input";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import { overspent, used, type BudgetGroup, type BudgetRow } from "../model/budget";
import { kindLabel } from "../model/words";

const grid =
  "grid grid-cols-2 items-center gap-x-4 gap-y-2 px-5 @2xl:grid-cols-[minmax(0,1fr)_11rem_9rem_9rem]";

/** Income or expenses of a year: plan, recorded and what is left. The plan turns into fields with `onPlan`. */
export function BudgetCard({
  group,
  onPlan,
}: {
  group: BudgetGroup;
  onPlan?: (accountId: string, amount: number) => void;
}) {
  const title = kindLabel[group.kind]();
  return (
    <Card className="@container">
      <CardHeader title={title} />
      <div
        aria-hidden
        className={cn(
          grid,
          "border-b py-2 text-xs font-medium text-muted-foreground *:text-right @max-2xl:hidden",
        )}
      >
        <span className="text-left!">{m.acc_account()}</span>
        <span>{m.acc_planned()}</span>
        <span>{m.acc_actual()}</span>
        <span>{m.acc_left()}</span>
      </div>
      <ul aria-label={title} className="divide-y">
        {group.rows.map((row) => (
          <Row key={row.account.id} {...{ row, onPlan }} over={overspent(group.kind, row)} />
        ))}
      </ul>
      <div className={cn(grid, "border-t py-3 text-sm font-semibold")}>
        <span className="col-span-2 @2xl:col-span-1">{m.acc_sum()}</span>
        <Amounts planned={group.planned} actual={group.actual} />
      </div>
    </Card>
  );
}

function Row({
  row,
  over,
  onPlan,
}: {
  row: BudgetRow;
  over: boolean;
  onPlan?: (accountId: string, amount: number) => void;
}) {
  const { account, planned, actual } = row;
  const share = used(row);
  return (
    <li className={cn(grid, "py-2.5 text-sm")}>
      <span className="col-span-2 font-medium @2xl:col-span-1">
        {account.name}
        {share !== undefined && !onPlan && (
          <span
            className={cn(
              "block text-xs font-normal",
              over ? "text-warning-ink" : "text-muted-foreground",
            )}
          >
            {over ? m.acc_over({ percent: share }) : m.acc_used({ percent: share })}
          </span>
        )}
      </span>
      <Amounts
        planned={planned}
        actual={actual}
        field={
          onPlan && (
            <RupiahInput
              aria-label={m.acc_plan_of({ name: account.name })}
              value={planned}
              onValueChange={(amount) => onPlan(account.id, amount)}
            />
          )
        }
      />
    </li>
  );
}

const small = "text-xs font-normal text-muted-foreground @2xl:hidden";

/** On a phone every amount says what it is; on a desk the head of the table does. */
const Amounts = ({
  planned,
  actual,
  field,
}: {
  planned: number;
  actual: number;
  field?: ReactNode;
}) => (
  <>
    <span className={cn("tabular @2xl:text-right", field && "col-span-2 @2xl:col-span-1")}>
      {field ?? (
        <>
          <span className={cn(small, "block")}>{m.acc_planned()}</span>
          {planned ? formatRupiah(planned) : "–"}
        </>
      )}
    </span>
    <span className={cn("tabular @2xl:text-right", !field && "@max-2xl:text-right")}>
      <span className={cn(small, "block")}>{m.acc_actual()}</span>
      {formatRupiah(actual)}
    </span>
    <span className="tabular @max-2xl:hidden @2xl:text-right">
      {planned ? formatRupiah(planned - actual) : "–"}
    </span>
  </>
);
