import type { PrivacyNotice } from "@cendekia/api-client/privacy";

export type NoticeState = "current" | "next" | "past";

/** The versions the school shows: one is in force today, later ones wait for their day, the rest were replaced. */
export function noticeStates(
  notices: readonly Pick<PrivacyNotice, "id" | "version" | "effectiveFrom">[],
  today: string,
): Map<string, NoticeState> {
  const started = notices
    .filter((row) => row.effectiveFrom <= today)
    .toSorted((a, b) => b.effectiveFrom.localeCompare(a.effectiveFrom) || b.version - a.version);
  return new Map(
    notices.map((row) => [
      row.id,
      row.effectiveFrom > today ? "next" : row.id === started[0]?.id ? "current" : "past",
    ]),
  );
}
