import type { FeeMonthlySummary } from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Card } from "@cendekia/ui/components/card";
import { DataList, type DataColumn } from "@cendekia/ui/components/data-list";
import { FigureStrip } from "@cendekia/ui/components/figure-strip";
import { Notice } from "@cendekia/ui/components/notice";
import { Select } from "@cendekia/ui/components/select";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { errorMessage } from "~/api/errors";
import { ListState } from "~/components/directory/directory-card";
import { Facts } from "~/components/display/fact-list";

import { aging, monthly } from "../hooks/fees-api";
import { dayText, monthsBetween, monthText } from "../model/periods";
import { channels, kinds } from "../model/words";
import { Reconciliation } from "./reconciliation";

const columns: DataColumn[] = [
  { label: m.fee_type(), main: true },
  { label: m.fee_summary_new(), width: "w-32", align: "right", hide: "@xl" },
  { label: m.fee_summary_collected(), width: "w-32", align: "right", strong: true },
];
const minus = (amount: number) => (amount > 0 ? `−${formatRupiah(amount)}` : formatRupiah(0));

/** One month of fees: what families owed at its start, what changed, and what they owed at its end. */
export function SummaryPanel({ unit }: { unit: string }) {
  const [now] = useState(() => formatIsoDate(new Date()));
  const [month, setMonth] = useState(() => now.slice(0, 7));
  const query = useQuery({
    queryKey: ["fees", unit, "monthly", month],
    queryFn: () => monthly(unit, month),
    gcTime: 0,
  });
  // Closing the last day of a month moves new bills to the next one, so the list reaches as far as the books do.
  const through = useQuery({
    queryKey: ["fees", unit, "aging"],
    queryFn: () => aging(unit),
    select: ({ asOf }) => asOf,
    gcTime: 0,
  });
  const months = monthsBetween(
    `${Number(now.slice(0, 4)) - 1}${now.slice(4)}`,
    through.data ?? now,
  ).toReversed();
  return (
    <>
      <Select
        aria-label={m.fee_period_month()}
        className="w-full sm:w-52"
        value={month}
        onValueChange={setMonth}
        options={months.map((value) => ({ value, label: monthText(value) }))}
      />
      <ListState query={query} explain={errorMessage}>
        {(row) => <Month row={row} />}
      </ListState>
    </>
  );
}

function Month({ row }: { row: FeeMonthlySummary }) {
  const byKind = row.byKind.filter(
    ({ billedAmount, collectedAmount, creditedAmount }) =>
      billedAmount || collectedAmount || creditedAmount,
  );
  return (
    <>
      <FigureStrip
        items={[
          {
            label: m.fee_summary_collected(),
            value: formatRupiah(row.collectionsTotal),
            foot: m.fee_summary_payments({
              count: row.byChannel.reduce((all, { paymentCount }) => all + paymentCount, 0),
            }),
          },
          {
            label: m.fee_summary_new(),
            value: formatRupiah(row.newBillsNet),
            foot: monthText(row.month),
          },
          {
            label: m.fee_summary_closing(),
            value: formatRupiah(row.closingReceivable),
            foot: m.fee_as_of({ date: dayText(row.throughOn) }),
          },
        ]}
      />
      <Reconciliation state={row.reconciliation} difference={row.reconciliationDifference} />
      {row.unclosedSchoolDays.length > 0 && (
        <Notice
          tone="warning"
          title={m.fee_summary_unclosed({ count: row.unclosedSchoolDays.length })}
        />
      )}
      <div className="grid items-start gap-3 @5xl:grid-cols-2">
        <Card pad className="gap-1">
          <h2 className="text-base font-semibold">{m.fee_summary_flow()}</h2>
          <Facts
            items={[
              { label: m.fee_summary_opening(), value: formatRupiah(row.openingReceivable) },
              { label: m.fee_summary_new(), value: formatRupiah(row.newBillsNet) },
              { label: m.fee_summary_arrears(), value: formatRupiah(row.openingArrearsAdded) },
              { label: m.fee_summary_reversals(), value: formatRupiah(row.reversalsAndRefunds) },
              { label: m.fee_summary_collected(), value: minus(row.collectionsTotal) },
              { label: m.fee_summary_credits(), value: minus(row.creditsTotal) },
              {
                label: m.fee_summary_closing(),
                value: formatRupiah(row.closingReceivable),
                strong: true,
              },
            ]}
          />
        </Card>
        <div className="grid gap-3">
          <Card pad className="gap-1">
            <h2 className="text-base font-semibold">{m.fee_summary_channel()}</h2>
            <Facts
              items={row.byChannel.map(({ channel, amount }) => ({
                label: channels[channel](),
                value: formatRupiah(amount),
              }))}
            />
          </Card>
          <Card pad className="gap-1">
            <h2 className="text-base font-semibold">{m.fee_summary_voluntary()}</h2>
            <p className="text-sm text-muted-foreground">{m.fee_summary_voluntary_note()}</p>
            <strong className="mt-1 text-lg font-semibold tabular">
              {formatRupiah(row.voluntaryContributionsTotal)}
            </strong>
          </Card>
        </div>
      </div>
      <Card>
        <h2 className="border-b px-4 py-3 text-base font-semibold">{m.fee_summary_kind()}</h2>
        <DataList
          columns={columns}
          rows={byKind.map(({ kind, billedAmount, collectedAmount }) => ({
            key: kind,
            cells: [kinds[kind](), formatRupiah(billedAmount), formatRupiah(collectedAmount)],
          }))}
          empty={m.fee_summary_empty()}
        />
      </Card>
    </>
  );
}
