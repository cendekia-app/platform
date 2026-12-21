import { ApiError } from "@cendekia/api-client";
import {
  getReconciliationSummary,
  getWeeklyReport,
  listFoundationReport,
  listWeeklyReports,
} from "@cendekia/api-client/finance";
import { listMyUnits } from "@cendekia/api-client/org";
import { formatDate, formatIsoDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { useQuery } from "@tanstack/react-query";
import { useState } from "react";

import { Page } from "~/components/page/page";
import { useActiveUnit } from "~/hooks";

import type { Period } from "../model/report-period";
import { ReportDownload } from "./report-download";
import {
  Grid,
  movementHeaders,
  movements,
  roleLabel,
  stateLabel,
  usePageCursor,
  Wait,
} from "./report-parts";

function money(n?: number | null) {
  return n == null ? "—" : formatRupiah(n);
}
function day(date?: string | null) {
  return date ? formatDate(new Date(date)) : "—";
}

export function FoundationReport({ period }: { period: Period }) {
  const { cursor, pager } = usePageCursor();
  const query = useQuery({
    queryKey: ["foundation-report", period, cursor],
    queryFn: async () => {
      const units = await listMyUnits({ limit: 100 });
      if (units.status !== 200) throw new Error();
      const foundation = units.data.items.find((row) => row.roles.includes("foundation_board"))
        ?.unit.foundationId;
      if (!foundation) throw new Error();
      const headers = { "X-Foundation-ID": foundation };
      const report = await listFoundationReport({ ...period, cursor }, { headers });
      if (report.status !== 200 || report.data instanceof Blob) throw new Error();
      return { report: report.data, headers };
    },
  });
  if (!query.data) return <Wait query={query} />;
  const { report, headers } = query.data;
  return (
    <>
      {report.coverage !== "complete" && (
        <output>{report.coverage === "partial" ? m.sr_partial() : m.sr_missing()}</output>
      )}
      <Grid
        headers={[m.sr_unit(), m.sr_asof(), m.sr_cash(), m.sr_owner(), m.sr_closing()]}
        rows={report.items.map((row) => [
          row.unitName,
          <span key={row.unitId}>
            {stateLabel(row.closeStatus)} · {day(row.lockedThrough)}
          </span>,
          money(row.physicalDifference),
          roleLabel(row.responsibleRole),
          money(row.totals?.closingBalance),
        ])}
      />
      {pager(report.nextCursor)}
      {report.totals && <Grid headers={movementHeaders()} rows={[movements(report.totals)]} />}
      <ReportDownload
        label={m.sr_board()}
        source={{
          direct: async (format) => {
            const response = await listFoundationReport(period, {
              headers: {
                ...headers,
                Accept:
                  format === "pdf"
                    ? "application/pdf"
                    : "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
              },
            });
            if (response.status !== 200 || !(response.data instanceof Blob)) throw new Error();
            return response.data;
          },
        }}
      />
    </>
  );
}

export function CashStatus({
  detail = false,
  canExport = false,
}: {
  detail?: boolean;
  canExport?: boolean;
}) {
  const [unit] = useActiveUnit();
  const [today] = useState(() => formatIsoDate(new Date()));
  const [date, setDate] = useState(today);
  const query = useQuery({
    queryKey: ["cash-status", unit, date],
    enabled: !!date && date <= today,
    queryFn: async () => {
      const res = await getReconciliationSummary({ date });
      if (res.status !== 200) throw new Error();
      return res.data;
    },
  });
  const c = query.data;
  return (
    <section className="grid min-w-0 gap-3 rounded-xl border bg-card p-4">
      <h2 className="font-semibold">{m.sr_recon()}</h2>
      {detail && (
        <label className="text-sm">
          {m.sr_date()}{" "}
          <input
            type="date"
            className="rounded-lg border p-2"
            max={today}
            value={date}
            onChange={(e) => setDate(e.target.value)}
          />
        </label>
      )}
      {!date || date > today ? (
        <p role="alert">{m.sr_invalid()}</p>
      ) : !c ? (
        query.error instanceof ApiError && query.error.status === 409 ? (
          <output>
            {m.sr_missing()} · {m.sr_owner()} {m.sr_treasurer()}
          </output>
        ) : (
          <Wait query={query} />
        )
      ) : (
        <>
          <p className="text-sm">
            {stateLabel(c.closeStatus)} · {m.sr_asof()} {day(c.asOfDate)} · {m.sr_owner()}:{" "}
            {roleLabel(c.responsibleRole)}
          </p>
          <Grid
            headers={[m.sr_cash(), m.sr_books()]}
            rows={[
              [
                money(c.physicalDifference),
                c.differenceAmount === 0 ? m.reconciliation_balanced() : money(c.differenceAmount),
              ],
            ]}
          />
          {detail && (
            <Grid
              headers={[m.sr_kind(), m.sr_amount()]}
              rows={[
                [m.sr_savings(), money(c.studentSavingsTotal)],
                [m.sr_payable(), money(c.purposePayableTotal)],
                [m.sr_suspense(), money(c.suspenseTotal)],
                [m.sr_safe(), money(c.safeBalance)],
                [m.sr_counted(), money(c.safeCountedAmount)],
                ...c.bankBalances.map((b) => [b.label, money(b.balance)]),
                [m.sr_staff(), money(c.staffCashTotal)],
                [m.sr_debt(), money(c.staffReceivableTotal)],
              ]}
            />
          )}
          {canExport && (
            <ReportDownload
              key={date}
              label={m.sr_recon() + " · " + day(c.asOfDate)}
              source={{ request: { report: "reconciliation", date } }}
            />
          )}
        </>
      )}
    </section>
  );
}
export function LiveWeekly() {
  const [unit] = useActiveUnit();
  const [selected, setSelected] = useState("");
  const { cursor, pager } = usePageCursor();
  const query = useQuery({
    queryKey: ["weeks", unit, cursor],
    queryFn: async () => {
      const res = await listWeeklyReports({ cursor });
      if (res.status !== 200) throw new Error();
      return res.data;
    },
  });
  const weeks = query.data?.items ?? [];
  const id = weeks.find((w) => w.id === selected)?.id ?? weeks[0]?.id;
  const week = useQuery({
    queryKey: ["week", unit, id],
    enabled: !!id,
    queryFn: async () => {
      if (!id) throw new Error();
      const res = await getWeeklyReport(id);
      if (res.status !== 200 || res.data instanceof Blob) throw new Error();
      return res.data;
    },
  });
  const w = week.data;
  return (
    <Page>
      <h1 className="text-xl font-semibold">{m.sr_weekly()}</h1>
      {!query.data ? (
        <Wait query={query} />
      ) : !id ? (
        <p>{m.sr_empty()}</p>
      ) : (
        <>
          <select
            aria-label={m.sr_weekly()}
            className="rounded-lg border bg-card p-2"
            value={id}
            onChange={(e) => setSelected(e.target.value)}
          >
            {weeks.map((item) => (
              <option key={item.id} value={item.id}>
                {day(item.weekStart)} – {day(item.weekEnd)}
              </option>
            ))}
          </select>
          {pager(query.data.nextCursor)}
          {!w ? (
            <Wait query={week} />
          ) : (
            <>
              <Grid
                headers={[
                  m.sr_name(),
                  m.sr_reversal(),
                  m.sr_correction(),
                  m.sr_dispute(),
                  m.sr_late(),
                  m.sr_short(),
                  m.sr_over(),
                  m.sr_pin(),
                  m.sr_rejected(),
                ]}
                rows={w.staff.map((s) => [
                  s.staffName,
                  s.reversalCount,
                  s.correctionCount,
                  [s.disputedAsHolderCount ?? "—", s.disputedAsCounterCount ?? "—"].join(" / "),
                  s.lateHandoverCount,
                  s.shortageCount,
                  s.surplusCount,
                  s.pinFailureCount,
                  s.declinedOrExpiredDeductionCount,
                ])}
              />
              <Grid
                headers={[
                  m.sr_name(),
                  m.sr_reversal(),
                  m.sr_correction() + " +",
                  m.sr_correction() + " −",
                  m.sr_short(),
                  m.sr_over(),
                ]}
                rows={w.staff.map((s) => [
                  s.staffName,
                  money(s.reversalAmount),
                  money(s.correctionUpAmount),
                  money(s.correctionDownAmount),
                  money(s.shortageAmount),
                  money(s.surplusAmount),
                ])}
              />
              <ReportDownload
                key={id}
                pdfOnly
                label={m.sr_weekly() + " · " + day(w.weekStart)}
                source={{
                  direct: async () => {
                    const res = await getWeeklyReport(id, {
                      headers: { Accept: "application/pdf" },
                    });
                    if (res.status !== 200 || !(res.data instanceof Blob)) throw new Error();
                    return res.data;
                  },
                }}
              />
            </>
          )}
        </>
      )}
    </Page>
  );
}
