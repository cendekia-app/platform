import { ApiError } from "@cendekia/api-client";
import { getReconciliationSummary, type ReconciliationSummary } from "@cendekia/api-client/finance";
import { formatIsoDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { DatePicker } from "@cendekia/ui/components/date-picker";
import { EmptyState } from "@cendekia/ui/components/empty-state";
import { ErrorState } from "@cendekia/ui/components/error-state";
import { Block, Page, PageHeader } from "@cendekia/ui/components/page";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { cn } from "@cendekia/ui/lib/utils";
import { CaretRightIcon, CheckCircleIcon, ScalesIcon, WarningIcon } from "@phosphor-icons/react";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState, type ReactNode } from "react";

import { Money } from "~/components/dashboard/money";
import { useActiveUnit } from "~/hooks";

import { LedgerStatus } from "./ledger-status";
import { ReportDownload } from "./report-download";
import { CloseBadge, day, money, nextActor, Wait } from "./report-parts";

const scales = <ScalesIcon />;

function useCashStatus(date: string) {
  const [unit] = useActiveUnit();
  const query = useQuery({
    queryKey: ["cash-status", unit, date],
    queryFn: async () => {
      const result = await getReconciliationSummary({ date });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
    retry: (count, error) => !(error instanceof ApiError) && count < 2,
  });
  // No day has been locked yet: the normal state of a school in its first days, not a failure.
  const none = query.error instanceof ApiError && query.error.status === 409;
  return { query, none };
}

/** Cash against the books, in one card on the home page. Opens the full reconciliation. */
export function CashStatus() {
  const [today] = useState(() => formatIsoDate(new Date()));
  const { query, none } = useCashStatus(today);
  const status = query.data;
  if (!status && !none)
    return query.isError ? (
      <ErrorState title={m.sr_error()} onRetry={() => void query.refetch()} />
    ) : (
      <Skeleton className="h-36 rounded-xl" />
    );
  return (
    <Card>
      <CardHeader
        icon={scales}
        title={m.sr_recon()}
        actions={
          <Link
            to="/bookkeeping/reconciliation"
            search={true}
            className="inline-flex min-h-9 items-center gap-1 rounded-md px-1 text-sm font-medium text-primary outline-none hover:underline focus-visible:shadow-focus pointer-coarse:min-h-11"
          >
            {m.sr_open()}
            <CaretRightIcon aria-hidden className="size-4" />
          </Link>
        }
      />
      {status ? (
        <>
          <dl className="mx-2 grid grid-cols-2 gap-px overflow-hidden rounded-xl bg-border">
            <Difference label={m.sr_cash()} amount={status.physicalDifference} />
            <Difference label={m.sr_books()} amount={status.differenceAmount} />
          </dl>
          <p className="flex flex-wrap items-center gap-2 px-5 py-3 text-sm text-muted-foreground">
            <CloseBadge status={status.closeStatus} />
            <span>{m.sr_locked_through({ date: day(status.asOfDate) })}</span>
            {nextActor(status) && <span>{nextActor(status)}</span>}
          </p>
        </>
      ) : (
        <p className="px-5 pb-5 text-sm text-muted-foreground">{m.sr_missing()}</p>
      )}
    </Card>
  );
}

function Difference({ label, amount }: { label: string; amount?: number }) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5 bg-subtle px-3 py-2.5">
      <dt className="text-xs text-muted-foreground">{label}</dt>
      <dd className={cn("text-base font-semibold tabular", !!amount && "text-warning-ink")}>
        {amount === 0 ? m.reconciliation_balanced() : money(amount)}
      </dd>
    </div>
  );
}

/** What the school owes against what it holds, on the last locked day on or before the chosen date. */
export function LiveReconciliation({
  allowed,
  canExport = false,
}: {
  allowed: boolean;
  canExport?: boolean;
}) {
  const [today] = useState(() => formatIsoDate(new Date()));
  const [date, setDate] = useState(today);
  return (
    <Page>
      {allowed ? (
        <Reconciliation date={date} today={today} onDate={setDate} canExport={canExport} />
      ) : (
        <PageHeader title={m.nav_reconciliation()} />
      )}
    </Page>
  );
}

function Reconciliation({
  date,
  today,
  onDate,
  canExport,
}: {
  date: string;
  today: string;
  onDate: (date: string) => void;
  canExport: boolean;
}) {
  const { query, none } = useCashStatus(date);
  const status = query.data;
  const checks = <LedgerStatus detail allowed />;
  return (
    <>
      <PageHeader
        title={m.nav_reconciliation()}
        actions={
          <>
            <DatePicker
              label={m.sr_date()}
              className="min-w-48"
              today={today}
              max={today}
              value={date}
              onChange={onDate}
            />
            {canExport && status && (
              <ReportDownload
                label={`${m.sr_recon()} ${day(status.asOfDate)}`}
                source={{ request: { report: "reconciliation", date } }}
              />
            )}
          </>
        }
      />
      {status ? (
        <Balance status={status}>{checks}</Balance>
      ) : none ? (
        <Block>
          <Card>
            <EmptyState
              className="py-10"
              title={m.sr_missing()}
              description={m.sr_missing_next()}
            />
          </Card>
        </Block>
      ) : (
        <Wait query={query} />
      )}
      {!status && <Block>{checks}</Block>}
    </>
  );
}

function Balance({ status, children }: { status: ReconciliationSummary; children: ReactNode }) {
  const difference = status.differenceAmount;
  const balanced = difference === 0;
  const Icon = balanced ? CheckCircleIcon : WarningIcon;
  // The day close books any difference to the officer, so today's safe balance already matches the count; what the
  // records said when the safe was counted is the count without that difference.
  const recorded =
    status.physicalDifference === undefined
      ? status.safeBalance
      : status.safeCountedAmount - status.physicalDifference;
  const owed = status.studentSavingsTotal + status.purposePayableTotal + status.suspenseTotal;
  return (
    <>
      <Block>
        <output
          className={cn(
            "flex items-center gap-3 rounded-xl px-5 py-4",
            balanced
              ? "bg-success-soft text-success-ink"
              : "bg-destructive-soft text-destructive-ink",
          )}
        >
          <Icon aria-hidden weight="fill" className="size-6 shrink-0" />
          <span className="min-w-0 flex-1">
            <span className="block text-lg font-semibold">
              {balanced
                ? m.reconciliation_balanced()
                : m.reconciliation_mismatch({ amount: money(Math.abs(difference)) })}
            </span>
            <span className="block text-sm opacity-80">
              {m.reconciliation_basis({ date: day(status.asOfDate) })}
            </span>
          </span>
        </output>
      </Block>
      <Block className="grid items-start gap-3 @3xl:grid-cols-2">
        <Side
          title={m.reconciliation_owed_title()}
          rows={[
            [m.reconciliation_owed_savings(), status.studentSavingsTotal],
            [m.reconciliation_owed_payables(), status.purposePayableTotal],
            [m.sr_unidentified(), status.suspenseTotal],
          ]}
          total={[m.reconciliation_owed_total(), owed]}
        />
        <Side
          title={m.reconciliation_held_title()}
          rows={[
            [m.sr_safe(), status.safeBalance],
            ...status.bankBalances.map((bank): [string, number] => [bank.label, bank.balance]),
            [m.reconciliation_held_staff_cash(), status.staffCashTotal],
            [m.reconciliation_held_staff_receivables(), status.staffReceivableTotal],
          ]}
          total={[m.reconciliation_held_total(), owed + difference]}
        />
        <Side
          title={m.sr_safe_count()}
          rows={[
            [m.sr_safe_recorded(), recorded],
            [m.sr_counted(), status.safeCountedAmount],
          ]}
          total={[m.sr_cash(), status.physicalDifference]}
          warn={!!status.physicalDifference}
        />
        {children}
      </Block>
    </>
  );
}

function Side({
  title,
  rows,
  total,
  warn = false,
}: {
  title: string;
  rows: [string, number | undefined][];
  total: [string, number | undefined];
  warn?: boolean;
}) {
  return (
    <Card>
      <CardHeader title={title} />
      <dl className="px-5 pb-4 text-sm">
        {rows.map(([label, amount]) => (
          <div key={label} className="flex justify-between gap-4 border-b py-2.5">
            <dt className="min-w-0 text-muted-foreground">{label}</dt>
            <dd className="shrink-0 font-medium tabular">{money(amount)}</dd>
          </div>
        ))}
        <div className="flex items-baseline justify-between gap-4 pt-3">
          <dt className="font-semibold">{total[0]}</dt>
          <dd className={cn("shrink-0", warn && "text-warning-ink")}>
            {total[1] === undefined ? "—" : <Money value={total[1]} size="lg" />}
          </dd>
        </div>
      </dl>
    </Card>
  );
}
