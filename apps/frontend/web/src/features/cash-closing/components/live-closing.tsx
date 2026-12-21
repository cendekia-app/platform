import type { DayClose, DayCloseLineKind } from "@cendekia/api-client/finance";
import type { Denomination } from "@cendekia/api-client/setting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { Block, Page, PageHeader } from "~/components/page/page";
import { CashWriteState } from "~/components/states/cash-write-state";
import { ErrorState } from "~/components/states/error-state";
import { useBusinessDay } from "~/hooks/use-business-day";
import { useLiveHandovers } from "~/hooks/use-live-handovers";
import { cashDifference } from "~/lib/cash-difference";

import { useCloseChange, useLiveClose } from "../hooks/use-live-close";
import { denominationKey, physicalCount } from "../model/live-count";

const labels: Record<DayCloseLineKind, () => string> = {
  handover_in: m.cash_handover_in,
  shortage_settlement_in: m.cash_shortage_settlement_in,
  bank_to_safe: m.cash_bank_to_safe,
  safe_to_bank: m.cash_safe_to_bank,
  withdrawal_out: m.cash_withdrawal_out,
  purpose_payment_out: m.cash_purpose_payment_out,
  payout_out: m.cash_payout_out,
};
type Access = { readHandovers?: boolean; unit: string; canCount: boolean; canLock: boolean };
export function LiveClosing(props: Access) {
  return <ClosingDay key={props.unit} {...props} />;
}
type Snapshot = { date: string; row: DayClose | null; choices: Denomination[] };
function ClosingDay(props: Access) {
  const [held, setHeld] = useState<Snapshot>();
  const day = useBusinessDay(props.unit);
  const date = held?.date ?? day.data?.oldestUnlockedDate ?? day.data?.today;
  return (
    <Page>
      <PageHeader title={m.nav_day_close()} meta={date ? [formatDate(new Date(date))] : []} />
      <Block>
        {props.readHandovers && date && <Disputes unit={props.unit} date={date} />}
        {day.isPending ? (
          <Skeleton className="h-40" />
        ) : !date ? (
          <Card className="p-4">{m.closing_unavailable()}</Card>
        ) : (
          <Daily held={held} setHeld={setHeld} key={date} date={date} {...props} />
        )}
      </Block>
    </Page>
  );
}

function PolicyState({ policy }: { policy: ReturnType<typeof useLiveClose>["policy"] }) {
  if (policy.isPending) return <Skeleton className="h-40" />;
  if (policy.isError) return <ErrorState onRetry={() => void policy.refetch()} />;
  return !policy.data ? <Card className="p-4">{m.cash_invalid()}</Card> : null;
}

function Daily({
  unit,
  date,
  canCount,
  canLock,
  held,
  setHeld,
}: Access & { date: string; held: Snapshot | undefined; setHeld: (held?: Snapshot) => void }) {
  const { close, policy } = useLiveClose(unit, date, canCount);
  if (!held) {
    if (close.isPending) return <Skeleton className="h-40" />;
    if (close.isError) return <ErrorState onRetry={() => void close.refetch()} />;
  }
  const { row, choices } = held ?? {
    row: close.data ?? null,
    choices: canCount ? (policy.data ?? []) : [],
  };

  if (!canCount && !row) return <Card className="p-4">{m.cash_count_empty()}</Card>;
  return (
    <>
      {canCount && row?.status !== "locked" && <PolicyState policy={policy} />}
      <CountForm
        key={row?.version ?? 0}
        unit={unit}
        date={date}
        row={row}
        canLock={canLock}
        choices={choices}
        onHold={(busy) => setHeld(busy ? { date, row, choices } : undefined)}
      />
    </>
  );
}

function hasReconciliation(
  row: DayClose,
): row is DayClose &
  Required<
    Pick<DayClose, "expectedAmount" | "countedAmount" | "openingAmount" | "differenceAmount">
  > {
  return (
    row.expectedAmount !== undefined &&
    row.countedAmount !== undefined &&
    row.differenceAmount !== undefined &&
    row.openingAmount !== undefined
  );
}

function needsNote(difference: number, note: string) {
  return (difference !== 0 || note.trim() !== "") && note.trim().length < 10;
}

function CountForm({
  unit,
  date,
  row,
  canLock,
  choices,
  onHold,
}: {
  unit: string;
  date: string;
  row: DayClose | null;
  canLock: boolean;
  choices: Denomination[];
  onHold: (busy: boolean) => void;
}) {
  const [recount, setRecount] = useState(false);
  const [note, setNote] = useState("");
  const write = useCloseChange(unit, date, row, onHold);
  const locked = row?.status === "locked";
  return (
    <div className="grid min-w-0 gap-4 wrap-anywhere">
      {(!row || recount) && !locked && choices.length > 0 && (
        <BlindCount
          choices={choices}
          write={write}
          recount={recount}
          onCancel={() => setRecount(false)}
        />
      )}
      {row && !recount && (
        <Card className="gap-3 p-4">
          {!locked && choices.length > 0 && (
            <Button type="button" disabled={write.busy} onClick={() => setRecount(true)}>
              {m.closing_count_recount()}
            </Button>
          )}
          {hasReconciliation(row) && (
            <>
              <h2 className="font-semibold">{m.closing_recon_title()}</h2>
              <p>
                {m.closing_recon_opening()} · {formatRupiah(row.openingAmount)}
              </p>
              {row.lines?.map((line) => (
                <p key={line.kind}>
                  {labels[line.kind]()} · {formatRupiah(line.amount)}
                </p>
              ))}
              <p>
                {m.closing_recon_expected()} · {formatRupiah(row.expectedAmount)}
              </p>
              <p>
                {m.closing_recon_counted()} · {formatRupiah(row.countedAmount)}
              </p>
              <strong>{cashDifference(row.differenceAmount)}</strong>
              {locked ? (
                <p>
                  {m.closing_locked_chip()} · {row.reportNumber}
                </p>
              ) : (
                canLock && (
                  <form
                    className="grid gap-3"
                    onSubmit={(e) => {
                      e.preventDefault();
                      write.lock(note.trim());
                    }}
                  >
                    <Field label={m.closing_review_note()}>
                      <Input
                        required={row.differenceAmount !== 0}
                        minLength={10}
                        maxLength={500}
                        disabled={write.busy}
                        value={note}
                        onChange={(e) => setNote(e.target.value)}
                      />
                    </Field>
                    <Button
                      variant="primary"
                      type="submit"
                      disabled={write.busy || needsNote(row.differenceAmount, note)}
                    >
                      {m.closing_finish_lock()}
                    </Button>
                  </form>
                )
              )}
            </>
          )}
        </Card>
      )}
      <CashWriteState write={write} />
    </div>
  );
}

function CountRow({
  d,
  onQuantity,
}: {
  d: ReturnType<typeof physicalCount>["items"][number];
  onQuantity: (value: number) => void;
}) {
  const key = denominationKey(d);
  const label =
    d.form === "note"
      ? m.closing_count_label_note({ value: formatRupiah(d.value) })
      : m.closing_count_label_coin({ value: formatRupiah(d.value) });
  return (
    <div className="grid min-w-0 grid-cols-[minmax(0,1fr)_6rem] items-center gap-1 text-sm">
      <label htmlFor={key}>{label}</label>
      <Input
        id={key}
        type="number"
        inputMode="numeric"
        min={0}
        max={100000}
        step={1}
        placeholder="0"
        value={d.quantity || ""}
        onChange={(event) => {
          const n = Number(event.target.value);
          if (Number.isInteger(n) && n >= 0 && n <= 100000) onQuantity(n);
        }}
      />
      <span className="col-span-2 text-right tabular">{formatRupiah(d.subtotal)}</span>
    </div>
  );
}

function BlindCount({
  choices,
  write,
  recount,
  onCancel,
}: {
  choices: Denomination[];
  write: ReturnType<typeof useCloseChange>;
  recount: boolean;
  onCancel: () => void;
}) {
  const [counts, setCounts] = useState<Record<string, number>>({});
  const count = physicalCount(choices, counts);
  return (
    <Card className="p-4">
      <form
        onSubmit={(e) => {
          e.preventDefault();
          write.count(count.items.map(({ form, value, quantity }) => ({ form, value, quantity })));
        }}
      >
        <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
          <legend className="pb-3 font-semibold">
            {recount ? m.closing_count_recount() : m.closing_recon_blind_title()}
          </legend>
          {count.items.map((d) => (
            <CountRow
              key={denominationKey(d)}
              d={d}
              onQuantity={(quantity) => setCounts({ ...counts, [denominationKey(d)]: quantity })}
            />
          ))}
          <output className="font-semibold tabular">
            {m.closing_count_total()} · {formatRupiah(count.total)}
          </output>
          <Button type="submit" variant="primary">
            {recount ? m.closing_count_recount() : m.closing_count_save()}
          </Button>
          {recount && (
            <Button type="button" onClick={onCancel}>
              {m.account_cancel()}
            </Button>
          )}
        </fieldset>
      </form>
    </Card>
  );
}

function Disputes({ unit, date }: { unit: string; date: string }) {
  const query = useLiveHandovers(unit);
  if (query.isError) return <ErrorState onRetry={() => void query.refetch()} />;
  const rows =
    query.data?.pages
      .flatMap((page) => page.items)
      .filter((row) => row.status === "disputed" && row.businessDate === date) ?? [];
  if (!rows.length && !query.hasNextPage) return null;
  return (
    <Card className="grid gap-2 p-4">
      {rows.length > 0 && <p>{m.closing_returned_hint()}</p>}
      {rows.map((row) => (
        <Link key={row.id} to="/savings/handovers" search={true} className="underline">
          {row.classNames?.join(", ") || row.holderName || m.cash_ref({ id: row.id })}
          {row.expectedAmount !== undefined && <> · {formatRupiah(row.expectedAmount)}</>}
        </Link>
      ))}
      {query.hasNextPage && (
        <Button disabled={query.isFetchingNextPage} onClick={() => void query.fetchNextPage()}>
          {m.kit_page_next()}
        </Button>
      )}
    </Card>
  );
}
