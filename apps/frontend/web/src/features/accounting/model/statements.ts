import type {
  ActivityLine,
  BookAccountLine,
  CashFlowLineFlow,
  FinancialStatement,
  FinancialStatements,
} from "@cendekia/api-client/accounting";
import { formatDate } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { Period } from "~/lib/period";
import type { ExportTable } from "~/lib/spreadsheet";

import { monthDays } from "./months";
import { flowLabel, lineLabel } from "./words";

export type ReportKind = "position" | "activities" | "netAssets" | "cashFlows";
export const reportKinds: ReportKind[] = ["position", "activities", "netAssets", "cashFlows"];
export const reportTitle: Record<ReportKind, () => string> = {
  position: m.acc_position,
  activities: m.acc_activities,
  netAssets: m.acc_net_assets,
  cashFlows: m.acc_cash_flows,
};

/** The same names, short enough for tabs. */
export const reportTab: Record<ReportKind, () => string> = {
  position: m.acc_tab_position,
  activities: m.acc_tab_activities,
  netAssets: m.acc_tab_net_assets,
  cashFlows: m.acc_tab_cash_flows,
};

type Read = (statement: FinancialStatement) => number;
type Line = {
  label: string;
  level: "heading" | "line" | "subtotal" | "total";
  read?: Read;
  /** Stays even when it is zero in both periods. */
  always?: boolean;
};
export type ReportRow = {
  key: string;
  label: string;
  level: Line["level"];
  now?: number;
  before?: number;
};

const sum =
  (...reads: Read[]): Read =>
  (statement) =>
    reads.reduce((total, read) => total + read(statement), 0);
const minus =
  (read: Read): Read =>
  (statement) =>
    -read(statement);

const position =
  (line: BookAccountLine): Read =>
  (statement) =>
    statement.position.find((one) => one.line === line)?.amount ?? 0;
const activity =
  (line: BookAccountLine, column: keyof Pick<ActivityLine, "free" | "restricted">): Read =>
  (statement) =>
    statement.activities.find((one) => one.line === line)?.[column] ?? 0;
const flow =
  (name: CashFlowLineFlow): Read =>
  (statement) =>
    statement.cashFlows.find((one) => one.flow === name)?.amount ?? 0;

const heading = (label: string): Line => ({ label, level: "heading" });
const total = (label: string, read: Read, level: "subtotal" | "total" = "subtotal"): Line => ({
  label,
  level,
  read,
  always: true,
});
/** A heading, its lines and their sum; the lines and the sum come from the same list, so they always agree. */
function group(title: string, lines: { label: string; read: Read }[], sumLabel: string) {
  const read = sum(...lines.map((line) => line.read));
  const rows: Line[] = [
    heading(title),
    ...lines.map((line) => ({ ...line, level: "line" as const })),
    total(sumLabel, read),
  ];
  return { rows, read };
}

const positions = (...names: BookAccountLine[]) =>
  names.map((name) => ({ label: lineLabel[name](), read: position(name) }));
const earned = (column: "free" | "restricted") =>
  (["donation", "service", "investment_income", "other_income", "from_units"] as const).map(
    (name) => ({
      label: lineLabel[name](),
      read: activity(name, column),
    }),
  );
const spent = () =>
  (
    [
      "salaries",
      "professional",
      "administrative",
      "depreciation",
      "interest",
      "other_expense",
      "to_units",
    ] as const
  ).map((name) => ({ label: lineLabel[name](), read: minus(activity(name, "free")) }));
const flows = (...names: CashFlowLineFlow[]) =>
  names.map((name) => ({ label: flowLabel[name](), read: flow(name) }));

const freeEnd: Read = ({ netEnd }) => netEnd.free;
const restrictedEnd: Read = ({ netEnd }) => netEnd.restricted;

function positionLines(): Line[] {
  const current = group(
    m.acc_assets_current(),
    positions("cash", "receivable", "short_investment", "other_current"),
    m.acc_assets_current_total(),
  );
  const fixed = group(
    m.acc_assets_fixed(),
    positions("investment", "fixed"),
    m.acc_assets_fixed_total(),
  );
  const short = group(
    m.acc_debts_short(),
    positions("payable", "deferred", "savings"),
    m.acc_debts_short_total(),
  );
  const long = group(
    m.acc_debts_long(),
    positions("long_payable", "benefits"),
    m.acc_debts_long_total(),
  );
  const debts = sum(short.read, long.read);
  const net = sum(freeEnd, restrictedEnd);
  return [
    ...current.rows,
    ...fixed.rows,
    total(m.acc_assets_total(), sum(current.read, fixed.read), "total"),
    ...short.rows,
    ...long.rows,
    total(m.acc_debts_total(), debts),
    heading(m.acc_net_assets_heading()),
    { label: m.acc_free(), level: "line", read: freeEnd, always: true },
    { label: m.acc_restricted(), level: "line", read: restrictedEnd, always: true },
    total(m.acc_net_assets_total(), net),
    total(m.acc_claims_total(), sum(debts, net), "total"),
  ];
}

function activityLines(): Line[] {
  const free = group(m.acc_free_income(), earned("free"), m.acc_income_total());
  const costs = group(m.acc_costs(), spent(), m.acc_costs_total());
  const restricted = group(m.acc_restricted_income(), earned("restricted"), m.acc_income_total());
  const surplus = sum(free.read, costs.read);
  return [
    ...free.rows,
    ...costs.rows,
    total(m.acc_surplus_free(), surplus),
    ...restricted.rows,
    total(m.acc_surplus_restricted(), restricted.read),
    total(m.acc_activities_total(), sum(surplus, restricted.read), "total"),
  ];
}

const surplusOf = (column: "free" | "restricted"): Read =>
  sum(
    ...earned(column).map(({ read }) => read),
    ...(column === "free" ? spent().map(({ read }) => read) : []),
  );

function netAssetLines(): Line[] {
  const change = (column: "free" | "restricted", released: Read): Line[] => [
    {
      label: m.acc_start(),
      level: "line",
      read: ({ netStart }) => netStart[column],
      always: true,
    },
    { label: m.acc_opening_recorded(), level: "line", read: ({ adjusted }) => adjusted[column] },
    { label: m.acc_surplus(), level: "line", read: surplusOf(column), always: true },
    { label: m.acc_released(), level: "line", read: released },
    total(m.acc_end(), ({ netEnd }) => netEnd[column]),
  ];
  return [
    heading(m.acc_free()),
    ...change("free", ({ released }) => released),
    heading(m.acc_restricted()),
    ...change("restricted", ({ released }) => -released),
    total(m.acc_net_assets_total(), sum(freeEnd, restrictedEnd), "total"),
  ];
}

function cashFlowLines(): Line[] {
  const running = group(
    m.acc_running(),
    flows(
      "donors",
      "pupils",
      "returns",
      "other",
      "staff",
      "suppliers",
      "interest",
      "savings",
      "units",
    ),
    m.acc_running_total(),
  );
  const investing = group(
    m.acc_investing(),
    flows("assets", "investments"),
    m.acc_investing_total(),
  );
  const funding = group(m.acc_funding(), flows("loans"), m.acc_funding_total());
  return [
    ...running.rows,
    ...investing.rows,
    ...funding.rows,
    total(m.acc_cash_change(), sum(running.read, investing.read, funding.read)),
    { label: m.acc_cash_start(), level: "line", read: ({ cashStart }) => cashStart, always: true },
    total(m.acc_cash_end(), ({ cashEnd }) => cashEnd, "total"),
  ];
}

const layouts: Record<ReportKind, () => Line[]> = {
  position: positionLines,
  activities: activityLines,
  netAssets: netAssetLines,
  cashFlows: cashFlowLines,
};

/**
 * The rows of one statement, for the screen, the paper and the export alike. The captions follow ISAK 335 for entities
 * on the private entity standard; a line that is empty in every column is left out.
 */
export function reportColumns(
  kind: ReportKind,
  statements: readonly (FinancialStatement | undefined)[],
): (Pick<ReportRow, "key" | "label" | "level"> & { values: (number | undefined)[] })[] {
  return layouts[kind]().flatMap(({ label, level, read, always }, index) => {
    const values = statements.map((statement) => statement && read?.(statement));
    if (read && !always && !values.some(Boolean)) return [];
    return [{ key: `${index}`, label, level, values }];
  });
}

/** The rows of one school: this period and the year before. */
export const reportRows = (
  kind: ReportKind,
  { current, previous }: FinancialStatements,
): ReportRow[] =>
  reportColumns(kind, [current, previous]).map(({ key, label, level, values: [now, before] }) => ({
    key,
    label,
    level,
    now,
    before,
  }));

/** From the first day of a month to the last of another, or to today while that month still runs. */
export const reportPeriod = (first: string, last: string, today: string): Period => {
  const { to } = monthDays(last);
  return { from: monthDays(first).from, to: to < today ? to : today };
};

const day = (iso: string) => formatDate(new Date(iso));
/** A position stands on one day, the other statements cover a period. */
export const periodText = (kind: ReportKind, { from, to }: Period) =>
  kind === "position"
    ? m.acc_on_day({ day: day(to) })
    : m.acc_from_to({ from: day(from), to: day(to) });
export const columnTitle = (kind: ReportKind, { from, to }: Period) =>
  kind === "position" || from.slice(0, 4) === to.slice(0, 4)
    ? to.slice(0, 4)
    : `${from.slice(0, 4)}/${to.slice(0, 4)}`;

export const reportTable = (kind: ReportKind, statements: FinancialStatements): ExportTable => ({
  header: [
    reportTitle[kind](),
    periodText(kind, statements.current),
    ...(statements.previous ? [periodText(kind, statements.previous)] : []),
  ],
  rows: reportRows(kind, statements).map(({ label, now, before }) =>
    statements.previous ? [label, now ?? "", before ?? ""] : [label, now ?? ""],
  ),
});
