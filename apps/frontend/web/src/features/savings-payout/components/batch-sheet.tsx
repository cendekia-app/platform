import type { PayoutBatch, PayoutClass } from "@cendekia/api-client/finance";
import { formatDate, formatDateTime, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cendekia/ui/components/alert-dialog";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import {
  Sheet,
  SheetBody,
  SheetContent,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@cendekia/ui/components/sheet";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Facts, type Fact } from "~/components/display/fact-list";
import { Failure, FormDialog } from "~/components/forms/form-sheet";
import { useCommand } from "~/components/forms/use-command";
import { asTimeZone, unitZoneQuery } from "~/lib/pin-lock";

import { payoutApi } from "../hooks/payout-api";
import { movesOf, statuses, totals, type Access } from "../model/payout";

type Asking = "return" | "cancel" | "close";
type Props = {
  unit: string;
  batch: PayoutBatch;
  can: Access;
  onSaved: (batch: PayoutBatch, message: string) => void;
  onClose: () => void;
};

/** One payout day: its classes, how far it has got, and the one step this person may take. */
export function BatchSheet({ unit, batch, can, onSaved, onClose }: Props) {
  const [asking, ask] = useState<Asking>();
  const moves = movesOf(batch, can);
  const approve = useCommand<void, PayoutBatch>({
    send: () => payoutApi.approve(unit, batch),
    done: (next) => onSaved(next, m.payout_approved()),
  });
  const done = (next: PayoutBatch, message: string) => {
    ask(undefined);
    onSaved(next, message);
  };
  if (asking === "return" || asking === "cancel")
    return (
      <ReasonDialog
        unit={unit}
        batch={batch}
        kind={asking}
        onSaved={done}
        onClose={() => ask(undefined)}
      />
    );
  return (
    <Sheet open onOpenChange={(visible) => !visible && !approve.busy && onClose()}>
      <SheetContent width="lg" aria-describedby={undefined}>
        <SheetHeader>
          <SheetTitle>
            {m.payout_batch_title({ date: formatDate(new Date(batch.payOn)) })}
          </SheetTitle>
        </SheetHeader>
        <SheetBody>
          <div className="flex flex-col gap-5">
            {can.approve && batch.status === "waiting" && batch.requestedByYou && (
              <Notice tone="warning" title={m.payout_same_person()} />
            )}
            <Summary unit={unit} batch={batch} />
            {batch.status === "waiting" && (
              <p className="text-sm text-muted-foreground">{m.payout_amount_today()}</p>
            )}
            <Classes batch={batch} />
          </div>
          <Failure text={approve.failure} />
        </SheetBody>
        {(moves.decide || moves.cancel || moves.close) && (
          <SheetFooter>
            {moves.cancel && (
              <Button variant="danger" onClick={() => ask("cancel")}>
                {m.payout_cancel()}
              </Button>
            )}
            {moves.decide && (
              <Button disabled={approve.busy} onClick={() => ask("return")}>
                {m.payout_send_back()}
              </Button>
            )}
            {moves.close && (
              <Button className="sm:ml-auto" onClick={() => ask("close")}>
                {m.payout_close()}
              </Button>
            )}
            {moves.decide && (
              <Button
                variant="primary"
                className="sm:ml-auto"
                loading={approve.busy}
                onClick={() => approve.run()}
              >
                {m.payout_approve()}
              </Button>
            )}
          </SheetFooter>
        )}
        {asking === "close" && (
          <CloseDialog unit={unit} batch={batch} onSaved={done} onClose={() => ask(undefined)} />
        )}
      </SheetContent>
    </Sheet>
  );
}

function Summary({ unit, batch }: { unit: string; batch: PayoutBatch }) {
  const timeZone = asTimeZone(useQuery(unitZoneQuery(unit)).data);
  const state = statuses[batch.status];
  const sum = totals(batch.classes);
  const when = (at: string) => formatDateTime(new Date(at), { timeZone });
  const items: Fact[] = [
    { label: m.withdrawal_col_status(), value: <Badge tone={state.tone}>{state.label()}</Badge> },
    {
      label: m.payout_planned_by(),
      value: [batch.requestedByName, when(batch.requestedAt)].filter(Boolean).join(", "),
    },
    ...(batch.decidedAt && batch.status !== "rejected"
      ? [
          {
            label: m.payout_approved_by(),
            value: [batch.decidedByName, when(batch.decidedAt)].filter(Boolean).join(", "),
          },
        ]
      : []),
    ...(batch.reason ? [{ label: m.payout_reason(), value: batch.reason }] : []),
    ...(sum.paidCount > 0 || batch.status === "open"
      ? [
          {
            label: m.payout_paid_total(),
            value: m.payout_amount_of({
              amount: formatRupiah(sum.paidAmount),
              count: formatNumber(sum.paidCount),
            }),
          },
        ]
      : []),
    ...(batch.status === "waiting" || batch.status === "open"
      ? [
          {
            label: m.payout_remaining_total(),
            value: m.payout_amount_of({
              amount: formatRupiah(sum.remainingAmount),
              count: formatNumber(sum.remainingCount),
            }),
            strong: true,
          },
        ]
      : []),
  ];
  return <Facts items={items} />;
}

function Classes({ batch }: { batch: PayoutBatch }) {
  return (
    <section>
      <h2 className="mb-2 text-sm font-medium">{m.payout_classes()}</h2>
      <ul className="divide-y rounded-lg border text-sm">
        {batch.classes.map((row) => (
          <li
            key={row.classGroupId}
            className="flex min-h-11 items-center justify-between gap-4 px-4 py-2.5"
          >
            <span className="font-medium">{row.className ?? "-"}</span>
            <span className="text-right text-muted-foreground tabular">
              {classLine(row, batch.status)}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function classLine(row: PayoutClass, status: PayoutBatch["status"]): string {
  if (status === "waiting" || (status === "open" && row.paidCount === 0))
    return m.payout_amount_of({
      amount: formatRupiah(row.remainingAmount),
      count: formatNumber(row.remainingCount),
    });
  if (status === "open" && row.remainingCount > 0)
    return m.payout_class_progress({
      paid: formatNumber(row.paidCount),
      total: formatNumber(row.paidCount + row.remainingCount),
    });
  if (row.paidCount === 0) return m.payout_class_none();
  return m.payout_class_done({
    amount: formatRupiah(row.paidAmount),
    count: formatNumber(row.paidCount),
  });
}

function ReasonDialog({
  unit,
  batch,
  kind,
  onSaved,
  onClose,
}: Pick<Props, "unit" | "batch" | "onSaved" | "onClose"> & { kind: "return" | "cancel" }) {
  const back = kind === "return";
  return (
    <FormDialog
      title={back ? m.payout_send_back_title() : m.payout_cancel_title()}
      description={back ? m.payout_send_back_about() : m.payout_cancel_about()}
      submit={back ? m.payout_send_back() : m.payout_cancel()}
      send={(_, form) => {
        const reason = form.get("reason");
        const text = typeof reason === "string" ? reason.trim() : "";
        return back ? payoutApi.sendBack(unit, batch, text) : payoutApi.cancel(unit, batch, text);
      }}
      onSaved={(next) => onSaved(next, back ? m.payout_sent_back() : m.payout_cancelled())}
      onClose={onClose}
    >
      {(errors) => (
        <Field label={m.payout_reason()} hint={m.payout_reason_hint()} error={errors.reason}>
          <Input
            name="reason"
            required
            maxLength={200}
            pattern="\s*\S.{8,}\S\s*"
            title={m.withdrawal_cancel_reason_short()}
          />
        </Field>
      )}
    </FormDialog>
  );
}

function CloseDialog({
  unit,
  batch,
  onSaved,
  onClose,
}: Pick<Props, "unit" | "batch" | "onSaved" | "onClose">) {
  const command = useCommand<void, PayoutBatch>({
    send: () => payoutApi.close(unit, batch),
    done: (next) => onSaved(next, m.payout_closed()),
  });
  const { remainingCount, remainingAmount } = totals(batch.classes);
  return (
    <AlertDialog open onOpenChange={(open) => !open && !command.busy && onClose()}>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{m.payout_close_ask()}</AlertDialogTitle>
          <AlertDialogDescription>
            {remainingCount > 0
              ? m.payout_close_left({
                  amount: formatRupiah(remainingAmount),
                  count: formatNumber(remainingCount),
                })
              : m.payout_close_all_paid()}
          </AlertDialogDescription>
          <Failure text={command.failure} />
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel asChild>
            <Button disabled={command.busy}>{m.period_cancel()}</Button>
          </AlertDialogCancel>
          <Button variant="primary" loading={command.busy} onClick={() => command.run()}>
            {m.payout_close()}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
