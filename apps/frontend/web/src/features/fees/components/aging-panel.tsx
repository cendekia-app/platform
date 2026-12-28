import type { FeeAging, FeeAgingOriginSummary } from "@cendekia/api-client/finance";
import { formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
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
            <FigureStrip
              items={[
                {
                  label: m.fee_aging_total(),
                  value: formatRupiah(report.total),
                  foot: m.fee_as_of({ date: dayText(report.asOf) }),
                },
                {
                  label: m.fee_aging_late(),
                  value: formatRupiah(total(late(report))),
                  warn: total(late(report)) > 0,
                  foot: m.fee_aging_late_foot({
                    count: formatNumber(
                      late(report).reduce((all, row) => all + row.invoiceCount, 0),
                    ),
                  }),
                },
                ...(report.openingArrears.invoiceCount > 0
                  ? [
                      {
                        label: m.fee_aging_opening(),
                        value: formatRupiah(report.openingArrears.total),
                        foot: m.fee_aging_late_foot({
                          count: formatNumber(report.openingArrears.invoiceCount),
                        }),
                      },
                    ]
                  : []),
              ]}
            />
            <Reconciliation state={report.reconciliation} through={report.reconciledThrough} />
            <div className="grid gap-3 @5xl:grid-cols-2">
              <Ages title={m.fee_aging_running()} part={report.currentBills} />
              {report.openingArrears.invoiceCount > 0 && (
                <Ages title={m.fee_aging_opening()} part={report.openingArrears} />
              )}
            </div>
          </>
        )}
      </ListState>
      <h2 className="mt-3 text-base font-semibold">{m.fee_aging_top()}</h2>
      <InvoicesPanel unit={unit} can={can} only="overdue" />
    </>
  );
}

function Ages({ title, part }: { title: string; part: FeeAgingOriginSummary }) {
  const most = Math.max(...part.buckets.map(({ amount }) => amount), 1);
  return (
    <Card pad className="gap-4 only:@5xl:col-span-2">
      <div className="flex items-baseline justify-between gap-3">
        <h2 className="text-base font-semibold">{title}</h2>
        <span className="font-semibold tabular">{formatRupiah(part.total)}</span>
      </div>
      <ul className="flex flex-col gap-4">
        {part.buckets.map(({ bucket, amount, invoiceCount }) => (
          <li key={bucket} className="flex flex-col gap-1.5 text-sm">
            <span className="flex items-baseline justify-between gap-3">
              <span>{buckets[bucket]()}</span>
              <span className="flex shrink-0 items-baseline gap-3 tabular">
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
    </Card>
  );
}
