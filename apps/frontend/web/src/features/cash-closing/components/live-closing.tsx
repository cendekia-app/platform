import type { DayClose, DayCloseLineKind } from "@cendekia/api-client/finance";
import type { Denomination } from "@cendekia/api-client/setting";
import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Badge } from "@cendekia/ui/components/badge";
import { Button } from "@cendekia/ui/components/button";
import { Card } from "@cendekia/ui/components/card";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Field } from "@cendekia/ui/components/field";
import { Input } from "@cendekia/ui/components/input";
import { Notice } from "@cendekia/ui/components/notice";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { cn } from "@cendekia/ui/lib/utils";
import {
  ArrowRightIcon,
  ArrowsCounterClockwiseIcon,
  EyeSlashIcon,
  LockSimpleIcon,
  ScalesIcon,
} from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";
import { useMemo, useState } from "react";

import { CashWriteState } from "~/components/states/cash-write-state";
import { useBusinessDay } from "~/hooks/use-business-day";
import { useLiveHandovers } from "~/hooks/use-live-handovers";
import { cashDifference } from "~/lib/cash-difference";

import { useCloseChange, useLiveClose } from "../hooks/use-live-close";
import { denominationKey, physicalCount } from "../model/live-count";
import { type SafeStream, type StreamAmounts, StreamFields, StreamResults } from "./safe-streams";

const labels: Record<DayCloseLineKind, () => string> = {
  handover_in: m.cash_handover_in,
  shortage_settlement_in: m.cash_shortage_settlement_in,
  bank_to_safe: m.cash_bank_to_safe,
  safe_to_bank: m.cash_safe_to_bank,
  withdrawal_out: m.cash_withdrawal_out,
  purpose_payment_out: m.cash_purpose_payment_out,
  payout_out: m.cash_payout_out,
  deposit_correction_in: m.cash_deposit_correction_in,
  deposit_correction_out: m.cash_deposit_correction_out,
};

const DENOM_COLOR: Record<number, string> = {
  100_000: "bg-primary",
  50_000: "bg-chart-2",
  20_000: "bg-chart-3",
  10_000: "bg-chart-4",
  5_000: "bg-border-strong",
  2_000: "bg-border-strong",
  1_000: "bg-border-strong",
  500: "bg-muted-foreground/40",
  200: "bg-muted-foreground/40",
  100: "bg-muted-foreground/40",
};

type Access = { readHandovers?: boolean; unit: string; canCount: boolean; canLock: boolean };
export function LiveClosing(props: Access) {
  return <ClosingDay key={props.unit} {...props} />;
}
type Snapshot = { date: string; row: DayClose | null; choices: Denomination[] };

function ClosingDay(props: Access) {
  const [held, setHeld] = useState<Snapshot>();
  const day = useBusinessDay(props.unit);
  // After today is locked, new money posts to a later day, and that day cannot be counted yet.
  const { oldestUnlockedDate: oldest, today } = day.data ?? {};
  const date = held?.date ?? (oldest && today && oldest < today ? oldest : today);
  const headerMeta = useMemo(
    () => (date ? [formatDate(new Date(date), { weekday: true })] : []),
    [date],
  );
  return (
    <Page className="wrap-anywhere">
      <PageHeader title={m.nav_day_close()} meta={headerMeta} />
      <Block>
        <div className="grid min-w-0 gap-4">
          {props.readHandovers && date && <Disputes unit={props.unit} date={date} />}
          {day.isPending ? (
            <SkeletonGroup label={m.shell_nav_loading()} className="grid gap-3">
              <Skeleton className="h-44 rounded-xl" />
            </SkeletonGroup>
          ) : !date ? (
            <Card pad>
              <p className="text-sm text-muted-foreground">{m.closing_unavailable()}</p>
            </Card>
          ) : (
            <Daily
              held={held}
              setHeld={setHeld}
              key={date}
              date={date}
              streams={day.data?.safeStreams ?? []}
              {...props}
            />
          )}
        </div>
      </Block>
    </Page>
  );
}

function PolicyState({ policy }: { policy: ReturnType<typeof useLiveClose>["policy"] }) {
  if (policy.isPending) return <Skeleton className="h-40 rounded-xl" />;
  if (policy.isError) return <ErrorState onRetry={() => void policy.refetch()} />;
  return !policy.data ? (
    <Card pad>
      <p className="text-sm text-muted-foreground">{m.cash_invalid()}</p>
    </Card>
  ) : null;
}

function Daily({
  unit,
  date,
  canCount,
  canLock,
  streams,
  held,
  setHeld,
}: Access & {
  date: string;
  streams: SafeStream[];
  held: Snapshot | undefined;
  setHeld: (held?: Snapshot) => void;
}) {
  const { close, policy } = useLiveClose(unit, date, canCount);
  if (!held) {
    if (close.isPending) return <Skeleton className="h-40 rounded-xl" />;
    if (close.isError) return <ErrorState onRetry={() => void close.refetch()} />;
  }
  const { row, choices } = held ?? {
    row: close.data ?? null,
    choices: canCount ? (policy.data ?? []) : [],
  };

  if (!canCount && !row) {
    return (
      <Card pad>
        <p className="text-sm text-muted-foreground">{m.cash_count_empty()}</p>
      </Card>
    );
  }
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
        streams={streams}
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

function needsNote(matches: boolean, note: string) {
  return (!matches || note.trim() !== "") && note.trim().length < 10;
}

function CountForm({
  unit,
  date,
  row,
  canLock,
  choices,
  streams,
  onHold,
}: {
  unit: string;
  date: string;
  row: DayClose | null;
  canLock: boolean;
  choices: Denomination[];
  streams: SafeStream[];
  onHold: (busy: boolean) => void;
}) {
  const [recount, setRecount] = useState(false);
  const write = useCloseChange(unit, date, row, onHold);
  const locked = row?.status === "locked";
  return (
    <div className="grid min-w-0 gap-4 wrap-anywhere">
      {(!row || recount) && !locked && choices.length > 0 && (
        <BlindCount
          choices={choices}
          streams={streams}
          write={write}
          recount={recount}
          onCancel={() => setRecount(false)}
        />
      )}
      {row && !recount && (
        <ReconciliationCard
          row={row}
          canLock={canLock}
          canRecount={!locked && choices.length > 0}
          write={write}
          onRecount={() => setRecount(true)}
        />
      )}
      <CashWriteState write={write} />
    </div>
  );
}

function ReconciliationCard({
  row,
  canLock,
  canRecount,
  write,
  onRecount,
}: {
  row: DayClose;
  canLock: boolean;
  canRecount: boolean;
  write: ReturnType<typeof useCloseChange>;
  onRecount: () => void;
}) {
  const locked = row.status === "locked";
  return (
    <Card pad className="gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <h2 className="text-base font-semibold text-foreground">{m.closing_recon_title()}</h2>
          <Badge tone={locked ? "success" : "info"}>
            {locked ? m.closing_locked_chip() : m.closing_step_diff()}
          </Badge>
        </div>
        {canRecount && (
          <Button
            type="button"
            variant="secondary"
            className="pointer-coarse:min-h-11"
            disabled={write.busy}
            onClick={onRecount}
          >
            <ArrowsCounterClockwiseIcon aria-hidden />
            {m.closing_count_recount()}
          </Button>
        )}
      </div>
      {hasReconciliation(row) ? (
        <ReconciliationSummary row={row} />
      ) : (
        <Notice title={m.closing_recon_withheld()} />
      )}
      {locked ? (
        <LockedResult reportNumber={row.reportNumber} />
      ) : (
        canLock && (
          <LockDayForm
            matches={
              hasReconciliation(row) &&
              row.differenceAmount === 0 &&
              !row.streams?.some((stream) => stream.differenceAmount !== 0)
            }
            write={write}
          />
        )
      )}
    </Card>
  );
}

function ReconciliationSummary({
  row,
}: {
  row: DayClose &
    Required<
      Pick<DayClose, "expectedAmount" | "countedAmount" | "openingAmount" | "differenceAmount">
    >;
}) {
  return (
    <>
      {row.streams && row.streams.length > 0 && (
        <h3 className="-mb-1 text-sm font-semibold text-foreground">
          {m.closing_stream_savings()}
        </h3>
      )}
      <dl className="grid gap-2 rounded-lg bg-subtle p-3.5 text-sm">
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <dt className="text-muted-foreground">{m.closing_recon_opening()}</dt>
          <dd className="font-medium text-foreground tabular">{formatRupiah(row.openingAmount)}</dd>
        </div>
        {row.lines?.map((line) => (
          <div key={line.kind} className="flex flex-wrap items-baseline justify-between gap-2">
            <dt className="text-muted-foreground">{labels[line.kind]()}</dt>
            <dd className="font-medium text-foreground tabular">{formatRupiah(line.amount)}</dd>
          </div>
        ))}
        <div className="mt-1 flex flex-wrap items-baseline justify-between gap-2 border-t pt-2">
          <dt className="font-medium text-foreground">{m.closing_recon_expected()}</dt>
          <dd className="font-semibold text-foreground tabular">
            {formatRupiah(row.expectedAmount)}
          </dd>
        </div>
        <div className="flex flex-wrap items-baseline justify-between gap-2">
          <dt className="font-medium text-foreground">{m.closing_recon_counted()}</dt>
          <dd className="font-semibold text-foreground tabular">
            {formatRupiah(row.countedAmount)}
          </dd>
        </div>
      </dl>

      <div
        className={cn(
          "rounded-lg px-3.5 py-2.5 text-sm",
          row.differenceAmount === 0
            ? "bg-success-soft text-success"
            : "bg-warning-soft text-warning",
        )}
      >
        <strong className="font-semibold">{cashDifference(row.differenceAmount)}</strong>
      </div>
      {row.streams && row.streams.length > 0 && <StreamResults streams={row.streams} />}
    </>
  );
}

function LockedResult({ reportNumber }: { reportNumber?: string }) {
  return (
    <div className="grid gap-3">
      <Notice tone="success" title={m.closing_locked_chip()}>
        {reportNumber}
      </Notice>
      <div>
        <Button variant="secondary" className="pointer-coarse:min-h-11" asChild>
          <Link to="/bookkeeping/reports" search={true}>
            {m.nav_reports()}
            <ArrowRightIcon aria-hidden />
          </Link>
        </Button>
      </div>
    </div>
  );
}

function LockDayForm({
  matches,
  write,
}: {
  matches: boolean;
  write: ReturnType<typeof useCloseChange>;
}) {
  const [note, setNote] = useState("");
  return (
    <form
      className="grid gap-3 border-t pt-4"
      onSubmit={(e) => {
        e.preventDefault();
        write.lock(note.trim());
      }}
    >
      <Field
        label={m.closing_review_note()}
        hint={matches ? undefined : m.closing_lock_note_hint()}
      >
        <Input
          required={!matches}
          minLength={10}
          maxLength={500}
          disabled={write.busy}
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
      </Field>
      <div>
        <Button
          variant="primary"
          type="submit"
          className="pointer-coarse:min-h-11"
          disabled={write.busy || needsNote(matches, note)}
        >
          <LockSimpleIcon aria-hidden />
          {m.closing_finish_lock()}
        </Button>
      </div>
    </form>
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
    <div className="flex items-center gap-3 rounded-lg py-2 text-sm hover:bg-subtle sm:px-2">
      <span
        aria-hidden
        className={cn(
          "relative shrink-0 overflow-hidden shadow-raised",
          d.form === "coin" ? "mx-1.5 size-5 rounded-full" : "h-5 w-8 rounded-chip",
          DENOM_COLOR[d.value] ?? "bg-border-strong",
        )}
      >
        <span className="absolute inset-y-1 right-1 w-1.5 rounded-full bg-white/30" />
      </span>
      <label htmlFor={key} className="min-w-0 flex-1 font-medium text-foreground">
        <span className="block whitespace-nowrap tabular">{formatRupiah(d.value)}</span>
        <span className="block font-normal text-muted-foreground">
          {d.form === "note" ? m.closing_count_unit_note() : m.closing_count_unit_coin()}
          {d.quantity > 0 && (
            <span className="tabular sm:hidden"> · {formatRupiah(d.subtotal)}</span>
          )}
        </span>
      </label>
      <Input
        id={key}
        aria-label={label}
        type="number"
        inputMode="numeric"
        min={0}
        max={100000}
        step={1}
        placeholder="0"
        className="w-24 shrink-0 text-right tabular pointer-coarse:min-h-11"
        value={d.quantity || ""}
        onChange={(event) => {
          const n = Number(event.target.value);
          if (Number.isInteger(n) && n >= 0 && n <= 100000) onQuantity(n);
        }}
      />
      <span className="hidden w-28 text-right font-medium text-foreground tabular sm:block">
        {formatRupiah(d.subtotal)}
      </span>
    </div>
  );
}

function BlindCount({
  choices,
  streams,
  write,
  recount,
  onCancel,
}: {
  choices: Denomination[];
  streams: SafeStream[];
  write: ReturnType<typeof useCloseChange>;
  recount: boolean;
  onCancel: () => void;
}) {
  const [counts, setCounts] = useState<Record<string, number>>({});
  const [amounts, setAmounts] = useState<StreamAmounts>({});
  const count = physicalCount(choices, counts);
  return (
    <Card pad>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          write.count(
            count.items.map(({ form, value, quantity }) => ({ form, value, quantity })),
            streams.length > 0
              ? streams.map((stream) => ({ stream, countedAmount: amounts[stream] ?? 0 }))
              : undefined,
          );
        }}
      >
        <fieldset disabled={write.busy} className="grid min-w-0 gap-3">
          <div className="flex flex-wrap items-center justify-between gap-2 pb-1">
            <legend className="text-base font-semibold text-foreground">
              {recount ? m.closing_count_recount() : m.closing_recon_blind_title()}
            </legend>
            <Badge tone="neutral">
              <EyeSlashIcon aria-hidden className="size-3.5" />
              {m.handover_blind()}
            </Badge>
          </div>
          <div className="divide-y">
            {count.items.map((d) => (
              <CountRow
                key={denominationKey(d)}
                d={d}
                onQuantity={(quantity) => setCounts({ ...counts, [denominationKey(d)]: quantity })}
              />
            ))}
          </div>
          <output className="flex flex-wrap items-center justify-between gap-2 border-t pt-3 text-base font-semibold text-foreground tabular">
            {streams.length > 0 ? m.closing_count_savings() : m.closing_count_total()}{" "}
            <span>{formatRupiah(count.total)}</span>
          </output>
          {streams.length > 0 && (
            <StreamFields streams={streams} amounts={amounts} onChange={setAmounts} />
          )}
          <div className="flex flex-wrap items-center gap-2 pt-1">
            <Button type="submit" variant="primary" className="pointer-coarse:min-h-11">
              {recount ? <ArrowsCounterClockwiseIcon aria-hidden /> : <ScalesIcon aria-hidden />}
              {recount ? m.closing_count_recount() : m.closing_count_save()}
            </Button>
            {recount && (
              <Button
                type="button"
                variant="secondary"
                className="pointer-coarse:min-h-11"
                onClick={onCancel}
              >
                {m.account_cancel()}
              </Button>
            )}
          </div>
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
    <Card pad className="grid gap-3">
      {rows.length > 0 && <Notice tone="warning" title={m.closing_returned_hint()} />}
      <ul className="divide-y text-sm">
        {rows.map((row) => (
          <li
            key={row.id}
            className="flex flex-wrap items-center justify-between gap-2 py-2 first:pt-0 last:pb-0"
          >
            <Link
              to="/savings/handovers"
              search={true}
              className="font-medium text-primary underline underline-offset-2"
            >
              {row.classNames?.join(", ") || row.holderName || m.cash_ref({ id: row.id })}
            </Link>
            <span className="text-muted-foreground tabular">
              {row.expectedAmount !== undefined
                ? formatRupiah(row.expectedAmount)
                : m.savings_movement_pending()}
            </span>
          </li>
        ))}
      </ul>
      {query.hasNextPage && (
        <div>
          <Button
            variant="secondary"
            className="pointer-coarse:min-h-11"
            disabled={query.isFetchingNextPage}
            onClick={() => void query.fetchNextPage()}
          >
            {m.kit_page_next()}
          </Button>
        </div>
      )}
    </Card>
  );
}
