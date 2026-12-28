import type { PupilTahfizh } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** Those nobody heard yet come first, then those who waited longest (0061 FR-004). */
export const waitedLongest = (pupils: readonly PupilTahfizh[]) =>
  pupils.toSorted(
    (a, b) =>
      (a.last?.heardOn ?? "").localeCompare(b.last?.heardOn ?? "") ||
      a.studentName.localeCompare(b.studentName, "id"),
  );

const dayLength = 24 * 60 * 60 * 1000;

export function agoText(day: string | undefined, today: string): string {
  if (!day) return m.thf_never();
  const days = Math.round((Date.parse(today) - Date.parse(day)) / dayLength);
  if (days <= 0) return m.thf_today();
  return days === 1 ? m.thf_yesterday() : m.thf_days_ago({ count: formatNumber(days) });
}

export const sumText = ({ completeJuz, verses }: Pick<PupilTahfizh, "completeJuz" | "verses">) =>
  m.thf_sum({ juz: formatNumber(completeJuz), verses: formatNumber(verses) });
