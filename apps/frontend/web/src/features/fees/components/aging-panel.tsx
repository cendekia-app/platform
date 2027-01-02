import type { FeeAging, FeeAgingOriginSummary } from "@cendekia/api-client/finance";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { BanknotesIcon, ChevronDownIcon } from "@heroicons/react/24/outline";
import { useQuery } from "@tanstack/react-query";
import type { CSSProperties } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";

import { aging } from "../hooks/fees-api";
import type { Access } from "../model/access";
import { dayText } from "../model/periods";
import { buckets } from "../model/words";
import { InvoicesPanel } from "./invoices-panel";
import { Reconciliation } from "./reconciliation";

const late = ({ buckets: rows }: Pick<FeeAging, "buckets">) =>
  rows.filter(({ bucket }) => bucket !== "current");
const total = (rows: { amount: number }[]) => rows.reduce((all, { amount }) => all + amount, 0);

/** How old the unpaid money is, with this year's bills apart from what came over from the old books. */
export function AgingPanel({ unit, can }: { unit: string; can: Access }) {
  const query = useQuery({
    queryKey: ["fees", unit, "aging"],
    queryFn: () => aging(unit),
    gcTime: 0,
  });
  return (
    <>
      <ListState query={query} explain={errorMessage}>
        {(report) => (
          <>
            <AgingSummary report={report} />
            <Reconciliation state={report.reconciliation} through={report.reconciledThrough} />
          </>
        )}
      </ListState>
      <h2 className={query.isSuccess ? "sr-only" : "text-base font-semibold"}>
        {m.fee_aging_top()}
      </h2>
      <InvoicesPanel unit={unit} can={can} only="overdue" />
    </>
  );
}

function AgingSummary({ report }: { report: FeeAging }) {
  const overdue = late(report);
  const amount = total(overdue);
  const count = overdue.reduce((all, row) => all + row.invoiceCount, 0);
  const opening = report.openingArrears;
  return (
    <Card className="wrap-anywhere">
      <div className="flex flex-wrap items-center gap-4 p-4">
        <div className="flex min-w-0 flex-1 basis-56 items-center gap-3">
          <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-kpi-tile text-white">
            <BanknotesIcon aria-hidden className="size-5" />
          </span>
          <div className="min-w-0">
            <div className="flex flex-wrap items-baseline gap-x-2 text-sm">
              <h2 className="font-medium">{m.fee_aging_late()}</h2>
              <span className="text-muted-foreground">
                {m.fee_aging_late_foot({ count: formatNumber(count) })}
              </span>
            </div>
            <strong className="text-2xl tracking-tight tabular">{formatRupiah(amount)}</strong>
          </div>
        </div>
        <dl className="grid min-w-0 flex-1 basis-64 gap-1.5 text-sm">
          <div className="flex flex-wrap justify-between gap-x-2">
            <dt className="text-muted-foreground">{m.fee_aging_total()}</dt>
            <dd className="font-semibold tabular">{formatRupiah(report.total)}</dd>
          </div>
          {opening.invoiceCount > 0 && (
            <div className="flex flex-wrap justify-between gap-x-2">
              <dt className="text-muted-foreground">
                {m.fee_aging_opening()} ·{" "}
                {m.fee_aging_late_foot({ count: formatNumber(opening.invoiceCount) })}
              </dt>
              <dd className="font-semibold tabular">{formatRupiah(opening.total)}</dd>
            </div>
          )}
        </dl>
      </div>
      <details className="group border-t">
        <summary className="flex min-h-11 cursor-pointer list-none flex-wrap items-center justify-between gap-x-2 px-4 py-2 text-sm outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-inset">
          <span className="flex items-center gap-1 font-medium text-primary-ink">
            {m.fee_aging()}
            <ChevronDownIcon aria-hidden className="size-4 shrink-0 group-open:rotate-180" />
          </span>
          <time dateTime={report.asOf} className="text-muted-foreground">
            {m.fee_as_of({ date: dayText(report.asOf) })}
          </time>
        </summary>
        <div className="grid gap-5 border-t p-4 @5xl:grid-cols-2">
          <Ages title={m.fee_aging_running()} part={report.currentBills} />
          {opening.invoiceCount > 0 && <Ages title={m.fee_aging_opening()} part={opening} />}
        </div>
      </details>
    </Card>
  );
}

function Ages({ title, part }: { title: string; part: FeeAgingOriginSummary }) {
  const most = Math.max(...part.buckets.map(({ amount }) => amount), 1);
  return (
    <section className="grid min-w-0 gap-4 only:@5xl:col-span-2">
      <div className="flex flex-wrap items-baseline justify-between gap-3">
        <h2 className="text-base font-semibold">{title}</h2>
        <span className="font-semibold tabular">{formatRupiah(part.total)}</span>
      </div>
      <ul className="flex flex-col gap-4">
        {part.buckets.map(({ bucket, amount, invoiceCount }) => (
          <li key={bucket} className="flex flex-col gap-1.5 text-sm">
            <span className="flex flex-wrap items-baseline justify-between gap-x-3">
              <span>{buckets[bucket]()}</span>
              <span className="flex flex-wrap items-baseline gap-x-3 tabular">
                <span className="text-xs text-muted-foreground">
                  {m.fee_aging_late_foot({ count: formatNumber(invoiceCount) })}
                </span>
                <span className="font-medium">{formatRupiah(amount)}</span>
              </span>
            </span>
            <span aria-hidden className="h-2 overflow-hidden rounded-full bg-muted">
              <span
                className={
                  bucket === "current"
                    ? "block h-full w-(--share) rounded-full bg-primary"
                    : "block h-full w-(--share) rounded-full bg-warning"
                }
                style={{ "--share": `${(amount / most) * 100}%` } as CSSProperties}
              />
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
