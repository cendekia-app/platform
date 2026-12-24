import { formatMonthYear, formatNumber, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** One amount of an invoice from Cendekia, as the billing API sends it. */
export type SubscriptionLine = {
  kind: "usage" | "floor" | "onboarding";
  unitId?: string;
  unitName?: string;
  month?: string;
  days?: number;
  studentDays?: number;
  rate?: number;
  multiplierBp?: number;
  amount: number;
};

type LineText = { key: string; title: string; note: string; amount: number };
type LineGroup = { key: string; name: string; amount: number; lines: LineText[] };

const monthText = (month: string) => formatMonthYear(new Date(month), { timeZone: "UTC" });

/** "September 2026", or the first and last month of a longer period. */
export const invoiceMonths = ({ fromMonth, toMonth }: { fromMonth: string; toMonth: string }) =>
  fromMonth === toMonth
    ? monthText(fromMonth)
    : m.sub_inv_months_range({ from: monthText(fromMonth), to: monthText(toMonth) });

/** Day 0 of the next month is the last day of this one. */
const daysIn = (month: string) => {
  const first = new Date(month);
  return new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)).getUTCDate();
};

/** How an amount came about, so a school can work it out again (spec 0051 BR-001). */
function calculation({
  month = "",
  days = 0,
  studentDays = 0,
  rate = 0,
  multiplierBp = 10_000,
}: SubscriptionLine) {
  const factor = multiplierBp === 10_000 ? "" : ` × ${formatNumber(multiplierBp / 10_000, 4)}`;
  const calc = m.sub_inv_calc({
    students: formatNumber(days ? studentDays / days : 0),
    rate: formatRupiah(rate) + factor,
  });
  const all = daysIn(month);
  return days === all ? calc : m.sub_inv_calc_days({ calc, days, all });
}

function describe(line: SubscriptionLine, index: number): LineText {
  const { kind, month = "", amount } = line;
  const text = {
    usage: () => ({ title: monthText(month), note: calculation(line) }),
    floor: () => ({
      title: m.sub_inv_floor({ month: monthText(month) }),
      note: m.sub_inv_floor_hint(),
    }),
    onboarding: () => ({ title: m.sub_inv_onboarding(), note: m.sub_inv_onboarding_hint() }),
  }[kind]();
  return { key: String(index), amount, ...text };
}

/** The lines of an invoice per school with the school's sum; an amount for the whole foundation stands alone. */
export function invoiceGroups(lines: readonly SubscriptionLine[]): LineGroup[] {
  const groups = new Map<string, LineGroup>();
  lines.forEach((line, index) => {
    const key = line.unitId ?? "";
    const group = groups.get(key) ?? { key, name: line.unitName ?? "", amount: 0, lines: [] };
    group.amount += line.amount;
    group.lines.push(describe(line, index));
    groups.set(key, group);
  });
  return [...groups.values()];
}

/** The prices of a plan, as the billing API sends them. */
export type PlanPrice = {
  ratePerStudentMonth: number;
  termMultiplierBp: number;
  unitFloorMonth: number;
};

/** What one school costs for a whole month with a steady number of students: the rule of an invoice (0051 BR-001, BR-002). */
export function estimateMonth(plan: PlanPrice, students: number): number {
  const product =
    BigInt(students) * BigInt(plan.ratePerStudentMonth) * BigInt(plan.termMultiplierBp);
  return Math.max(Number((product * 2n + 10_000n) / 20_000n), plan.unitFloorMonth);
}
