import type {
  PayContributions,
  PayRun,
  PayRunSummary,
  PaySlip,
  PaySlipLine,
} from "@cendekia/api-client/payroll";
import { formatCalendarMonth } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import type { ExportTable } from "~/lib/spreadsheet";

import { percent } from "./words";

const step = (month: string, count: number) => {
  const next = new Date(`${month}-01T00:00:00Z`);
  next.setUTCMonth(next.getUTCMonth() + count);
  return next.toISOString().slice(0, 7);
};

/** The months somebody can open now: after the last one that stands, up to the month after this one. */
export function openMonths(runs: readonly PayRunSummary[], today: string): string[] {
  const last = runs
    .filter(({ state }) => state !== "void")
    .map(({ month }) => month)
    .toSorted()
    .at(-1);
  const latest = step(today.slice(0, 7), 1);
  const out: string[] = [];
  // A school that starts may still enter the months of this year it paid outside Cendekia.
  let month = last ? step(last, 1) : `${today.slice(0, 4)}-01`;
  while (month <= latest) {
    out.push(month);
    month = step(month, 1);
  }
  return out;
}

/** Whether an earlier month of the year still has to be finished before another can start. */
export const unfinished = (runs: readonly PayRunSummary[]) =>
  runs.find(({ state }) => state === "draft" || state === "submitted");

export const earns = ({ kind }: Pick<PaySlipLine, "kind">) =>
  kind !== "deduction" && kind !== "zakat";
export const workPart = (side: PayContributions) =>
  side.accident + side.death + side.oldAge + side.pension;
/** What BPJS gets for one person, from the school and from their pay. */
export const premiums = ({ employer, worker }: Pick<PaySlip, "employer" | "worker">) =>
  employer.health + worker.health + workPart(employer) + workPart(worker);
/** What leaves the pay before it reaches the person. Tax that comes back makes it smaller. */
export const takenOff = (slip: Pick<PaySlip, "earnings" | "net">) => slip.earnings - slip.net;
export const moved = (slip: PaySlip) =>
  slip.netLastMonth === undefined ? undefined : slip.net - slip.netLastMonth;

export function matching(slips: readonly PaySlip[], search: string) {
  const wanted = search.trim().toLocaleLowerCase("id-ID");
  return slips.filter(({ name }) => name.toLocaleLowerCase("id-ID").includes(wanted));
}

export const payTable = (run: Pick<PayRun, "slips">): ExportTable => ({
  header: [m.pay_name(), m.pay_earnings(), m.pay_taken_off(), m.pay_net()],
  rows: run.slips.map((slip) => [slip.name, slip.earnings, takenOff(slip), slip.net]),
});

/** The rate of the month, or that the whole year was calculated. */
export const rateText = (slip: Pick<PaySlip, "year" | "taxRate">) =>
  slip.year ? m.pay_tax_year() : percent(slip.taxRate);

/** Columns in the order of the monthly template of Coretax, without the identity numbers Cendekia does not keep. */
export const taxTable = (run: Pick<PayRun, "month" | "slips">): ExportTable => ({
  header: [
    m.pay_name(),
    m.pay_period(),
    m.pay_tax_status(),
    m.pay_employment_tax(),
    m.pay_gross(),
    m.pay_rate(),
    m.pay_tax(),
  ],
  rows: run.slips.map((slip) => [
    slip.name,
    formatCalendarMonth(run.month),
    slip.terms.taxStatus,
    slip.terms.permanent ? m.pay_permanent() : m.pay_not_permanent(),
    slip.taxGross,
    rateText(slip),
    slip.tax,
  ]),
});

export const bpjsTable = (run: Pick<PayRun, "slips">): ExportTable => ({
  header: [
    m.pay_name(),
    m.pay_wage(),
    m.pay_col_health_school(),
    m.pay_col_health_staff(),
    m.pay_col_accident(),
    m.pay_col_death(),
    m.pay_col_old_age_school(),
    m.pay_col_old_age_staff(),
    m.pay_col_pension_school(),
    m.pay_col_pension_staff(),
  ],
  rows: run.slips.map(({ name, wage, employer, worker }) => [
    name,
    wage,
    employer.health,
    worker.health,
    employer.accident,
    employer.death,
    employer.oldAge,
    worker.oldAge,
    employer.pension,
    worker.pension,
  ]),
});
