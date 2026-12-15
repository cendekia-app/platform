import { m } from "@cendekia/i18n/messages";

export type PeriodKey = "today" | "7d" | "30d" | "month" | "semester" | "year" | "custom";

/** The range every figure on a dashboard follows, and whether charts draw the period before beside it. */
export type Period = { key: PeriodKey; from?: string; to?: string; compare: boolean };

/** The presets in the picker's order, each with its label. */
export const PERIODS: readonly { key: PeriodKey; label: () => string }[] = [
  { key: "today", label: m.period_today },
  { key: "7d", label: m.period_7d },
  { key: "30d", label: m.period_30d },
  { key: "month", label: m.period_month },
  { key: "semester", label: m.period_semester },
  { key: "year", label: m.period_year },
  { key: "custom", label: m.period_custom },
];

const SHORT_MONTHS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "Mei",
  "Jun",
  "Jul",
  "Agu",
  "Sep",
  "Okt",
  "Nov",
  "Des",
];

function day(iso: string) {
  const [y = 0, mo = 1, d = 1] = iso.split("-").map(Number);
  return { y, text: `${d} ${SHORT_MONTHS[mo - 1]}` };
}

/** The label a picker shows for a period; a custom range reads "3 Nov – 9 Des 2026". */
export function periodLabel(p: Period): string {
  if (p.key !== "custom") return PERIODS.find((x) => x.key === p.key)?.label() ?? "";
  if (!p.from || !p.to) return m.period_custom();
  const a = day(p.from);
  const b = day(p.to);
  return a.y === b.y ? `${a.text} – ${b.text} ${b.y}` : `${a.text} ${a.y} – ${b.text} ${b.y}`;
}

/** A custom range is usable when both ends are set and the start is not after the end. */
export const validRange = (from?: string, to?: string) => !!from && !!to && from <= to;

/** The next pick in a range: a first click (or a click after a full range) starts over; a second closes it. */
export function pickRangeDay(from: string, to: string, d: string): { from: string; to: string } {
  if (!from || to) return { from: d, to: "" };
  return d < from ? { from: d, to: from } : { from, to: d };
}

/** The greeting for the hour of the day, in the person's local time. */
export function greetingFor(hour: number, name: string): string {
  if (hour < 11) return m.dashboard_greeting_morning({ name });
  if (hour < 15) return m.dashboard_greeting_midday({ name });
  if (hour < 18) return m.dashboard_greeting_afternoon({ name });
  return m.dashboard_greeting_evening({ name });
}

/** First name for the greeting, skipping honorifics such as "Hj." */
export const firstName = (person: string) =>
  person.split(" ").find((w) => w && !w.endsWith(".")) ?? person;
