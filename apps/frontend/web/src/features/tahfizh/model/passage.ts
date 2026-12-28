import type { Verse } from "@cendekia/api-client/tahfizh";

import { surahOf } from "~/lib/mushaf";

/** How far back a deposit or an exam may lie (0061 BR-002). */
export const daysBack = 30;

/** A passage while it is typed: a verse may still be missing. */
export type Typed = { surah: number; ayah: number | undefined };
export type Passage = { first: Typed; last: Typed };

/** The form opens where new memorisation goes on, and expects the end in the same surah (0061 UX-001). */
export const startAt = (next: Verse | undefined): Passage => ({
  first: next ?? { surah: 1, ayah: 1 },
  last: { surah: next?.surah ?? 1, ayah: undefined },
});

/** Choosing where it starts moves the end along, so one surah is chosen once. */
export const startWith = (surah: number): Passage => ({
  first: { surah, ayah: 1 },
  last: { surah, ayah: undefined },
});

export const versesOf = (surah: number) => surahOf(surah)?.verses ?? 1;

export const isBackwards = (first: Verse, last: Verse) =>
  last.surah < first.surah || (last.surah === first.surah && last.ayah < first.ayah);
