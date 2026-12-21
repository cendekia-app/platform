import {
  getStudentStatement,
  listAccountStatement,
  listClassGroupReport,
  listDormantAccounts,
  listUnitReport,
} from "@cendekia/api-client/finance";
import { formatIsoDate, formatRupiah, formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useState } from "react";

import { Page } from "~/components/page/page";
import { useActiveUnit, useClassScope } from "~/hooks";

import { validPeriod, type Period } from "../model/report-period";
import { FoundationReport } from "./oversight";
import { ReportDownload } from "./report-download";
import { Grid, movementHeaders, movements, usePageCursor, Wait } from "./report-parts";

type Params = { period: Period; unit: string; canExport: boolean };
function Statement({ accountId, period, unit, canExport }: Params & { accountId: string }) {
  const { cursor, pager } = usePageCursor();
  const query = useQuery({
    queryKey: ["statement", unit, period, accountId, cursor],
    queryFn: async () => {
      const [summary, page] = await Promise.all([
        getStudentStatement(accountId, period),
        listAccountStatement(accountId, { ...period, cursor }),
      ]);
      if (summary.status !== 200 || page.status !== 200) throw new Error();
      return { summary: summary.data, page: page.data };
    },
  });
  if (!query.data) return <Wait query={query} />;
  const { summary, page } = query.data;
  const kinds = {
    deposit: m.sr_deposit(),
    deposit_correction: m.sr_correction(),
    withdrawal: m.sr_withdrawal(),
    deduction: m.sr_deduction(),
    payout: m.sr_payout(),
    reversal: m.sr_reversal(),
  };
  return (
    <>
      <h2 className="font-semibold">{summary.studentName}</h2>
      <Grid headers={movementHeaders()} rows={[movements(summary.totals)]} />
      <Grid
        headers={[m.sr_date(), m.sr_kind(), m.sr_amount(), m.sr_balance()]}
        rows={page.items.map((l) => [
          formatDate(new Date(l.postingDate)),
          l.purposeName ?? kinds[l.kind],
          formatRupiah(l.amount),
          formatRupiah(l.balanceAfter),
        ])}
      />
      {pager(page.nextCursor)}
      {canExport && (
        <ReportDownload
          label={summary.studentName}
          source={{ request: { report: "student_statement", accountId, ...period } }}
        />
      )}
    </>
  );
}
function Summary(props: Params & { group?: string; label: string }) {
  const { unit, period, canExport, group, label } = props;
  const { cursor, pager } = usePageCursor();
  const [child, setChild] = useState<{ id: string; name: string }>();
  const query = useQuery({
    queryKey: ["savings-summary", unit, group, period, cursor],
    queryFn: async () => {
      const result = group
        ? await listClassGroupReport(group, { ...period, cursor })
        : await listUnitReport({ ...period, cursor });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
  });
  if (child)
    return (
      <>
        <Button variant="secondary" onClick={() => setChild(undefined)}>
          {m.sr_back()}
        </Button>
        {group ? (
          <Statement {...props} accountId={child.id} />
        ) : (
          <Summary {...props} group={child.id} label={child.name} />
        )}
      </>
    );
  if (!query.data) return <Wait query={query} />;
  const { totals, items, nextCursor } = query.data;
  return (
    <>
      <h2 className="font-semibold">{label}</h2>
      <Grid headers={movementHeaders()} rows={[movements(totals)]} />
      <Grid
        headers={[m.sr_name(), ...movementHeaders()]}
        rows={items.map((row) => {
          const target =
            "accountId" in row
              ? { id: row.accountId, name: row.studentName }
              : { id: row.classGroupId, name: row.classGroupName };
          const cells: React.ReactNode[] = movements(row.totals);
          cells.unshift(
            <button
              className="font-medium text-primary underline"
              key={target.id}
              onClick={() => setChild(target)}
            >
              {target.name}
            </button>,
          );
          return cells;
        })}
      />
      {pager(nextCursor)}
      {canExport && (
        <ReportDownload
          label={label}
          source={{
            request: group
              ? { report: "class_group", classGroupId: group, ...period }
              : { report: "unit", ...period },
          }}
        />
      )}
    </>
  );
}
function Dormant({ unit, canExport }: Params) {
  const { cursor, pager } = usePageCursor();
  const query = useQuery({
    queryKey: ["dormant", unit, cursor],
    queryFn: async () => {
      const result = await listDormantAccounts({ cursor });
      if (result.status !== 200) throw new Error();
      return result.data;
    },
  });
  if (!query.data) return <Wait query={query} />;
  return (
    <>
      <Grid
        headers={[m.sr_name(), m.sr_balance(), m.sr_date(), m.sr_days()]}
        rows={query.data.items.map((a) => [
          a.studentName,
          formatRupiah(a.balance),
          a.lastMovementDate ? formatDate(new Date(a.lastMovementDate)) : "—",
          a.inactiveDays,
        ])}
      />
      {pager(query.data.nextCursor)}
      {canExport && (
        <ReportDownload
          label={m.sr_dormant()}
          source={{ request: { report: "dormant_accounts" } }}
        />
      )}
    </>
  );
}
export function LiveReports({
  canExport,
  recap = false,
  label,
  board = false,
}: {
  canExport: boolean;
  recap?: boolean;
  label: string;
  board?: boolean;
}) {
  const [unit] = useActiveUnit();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [from, setFrom] = useState(today.slice(0, 8) + "01");
  const [to, setTo] = useState(today);
  const [dormant, setDormant] = useState(false);
  const period = { from, to };
  const props = { period, unit: unit ?? "", canExport };
  const title = recap ? m.sr_group() : board ? m.sr_board() : m.sr_unit();
  return (
    <Page>
      <h1 className="text-xl font-semibold">{title}</h1>
      {!recap && !board && (
        <div className="flex flex-wrap items-center gap-4">
          <Button variant="secondary" onClick={() => setDormant(!dormant)}>
            {dormant ? title : m.sr_dormant()}
          </Button>
          <Link className="text-sm underline" to="/bookkeeping/ledger">
            {m.sr_ledger()}
          </Link>
        </div>
      )}
      {dormant ? (
        <>
          <h2>{m.sr_dormant()}</h2>
          <Dormant {...props} />
        </>
      ) : (
        <>
          <div className="flex flex-wrap gap-4 text-sm">
            {(
              [
                [m.sr_from(), from, setFrom],
                [m.sr_to(), to, setTo],
              ] as const
            ).map(([name, date, set]) => (
              <label key={name} className="grid gap-1">
                {name}
                <input
                  type="date"
                  value={date}
                  max={today}
                  className="rounded-lg border bg-background p-2"
                  onChange={(e) => set(e.target.value)}
                />
              </label>
            ))}
          </div>
          <PeriodReport {...props} today={today} board={board} recap={recap} label={label} />
        </>
      )}
    </Page>
  );
}

function PeriodReport({
  today,
  board,
  recap,
  label,
  ...props
}: Params & { today: string; board: boolean; recap: boolean; label: string }) {
  const scope = useClassScope();
  const group = scope.resolvedClassGroupId ?? scope.classGroupId;
  const { period, unit } = props;
  if (!validPeriod(period, today)) return <p role="alert">{m.sr_invalid()}</p>;
  const key = unit + period.from + period.to;
  if (board) return <FoundationReport key={key} period={period} />;
  if (recap && !group) return <p>{m.sr_class()}</p>;
  return (
    <Summary
      key={key + group}
      {...props}
      group={recap ? (group ?? undefined) : undefined}
      label={recap ? (scope.className ?? m.sr_group()) : label}
    />
  );
}
