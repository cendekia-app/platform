import type { Verse, VerseRange } from "@cendekia/api-client/tahfizh";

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

/** From one surah to another, both whole: how a school writes a goal. */
export const wholeSurahs = (first: number, last: number): Passage => ({
  first: { surah: first, ayah: 1 },
  last: { surah: last, ayah: versesOf(last) },
});

/** The passage once the form has checked that no verse is missing. */
export const typedVerses = ({ first, last }: Passage): VerseRange => ({
  first: { surah: first.surah, ayah: first.ayah ?? 0 },
  last: { surah: last.surah, ayah: last.ayah ?? 0 },
});

export const versesOf = (surah: number) => surahOf(surah)?.verses ?? 1;

export const isBackwards = ({ first, last }: VerseRange) =>
  last.surah < first.surah || (last.surah === first.surah && last.ayah < first.ayah);
