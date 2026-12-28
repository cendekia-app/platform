import type { CoopProfitPart, CoopProfitPartForm } from "@cendekia/api-client/coop";
import { m } from "@cendekia/i18n/messages";

import { FormError } from "~/api/errors";

/** A line of the division while it is typed. The percentage stays text, so that "7," can be typed on the way to "7,5". */
export type PartLine = {
  key: string;
  kind: CoopProfitPartForm["kind"];
  name: string;
  percent: string;
};

const line = (kind: PartLine["kind"], name: string, percent = ""): PartLine => ({
  key: crypto.randomUUID(),
  kind,
  name,
  percent,
});

export const newFund = () => line("fund", "");

/** The parts most cooperatives have. The percentages are the meeting's, so none is suggested. */
export const firstLines = (): PartLine[] => [
  line("fund", m.cps_part_reserve()),
  line("savings", m.cps_part_savings()),
  line("purchases", m.cps_part_purchases()),
  line("fund", m.cps_part_officers()),
  line("fund", m.cps_part_education()),
  line("fund", m.cps_part_social()),
];

export const linesFrom = (parts: readonly CoopProfitPart[]) =>
  parts.map(({ kind, name, permille }) => line(kind, name, percentText(permille)));

/** 75 of a thousand is "7,5". */
export const percentText = (permille: number) => String(permille / 10).replace(".", ",");

/** Tenths of a percent, or nothing for a text that is no percentage. */
export function permilleOf(percent: string): number | undefined {
  const text = percent.trim().replace(",", ".");
  if (!/^\d{1,3}(\.\d)?$/.test(text)) return undefined;
  return Math.round(Number(text) * 10);
}

export const sumOf = (lines: readonly PartLine[]) =>
  lines.reduce((sum, { percent }) => sum + (permilleOf(percent) ?? 0), 0);

/** Lines without a percentage were not used. */
export function partsOf(lines: readonly PartLine[]): CoopProfitPartForm[] {
  const used = lines.filter(({ percent }) => percent.trim() && permilleOf(percent) !== 0);
  const parts = used.map(({ kind, name, percent }) => {
    const permille = permilleOf(percent);
    if (!name.trim()) throw new FormError(m.cps_part_no_name());
    if (permille === undefined) throw new FormError(m.cps_part_bad({ name }));
    return { kind, name: name.trim(), permille };
  });
  if (sumOf(used) !== 1000) throw new FormError(m.cps_part_sum({ sum: percentText(sumOf(used)) }));
  return parts;
}
