import type { DepositForm, ReadingPlace } from "@cendekia/api-client/tahfizh";

import { type Passage, startAt, typedVerses } from "./passage";

/** Stands for the Quran itself where a book is chosen. */
export const quran = "quran";

/** What a pupil read while it is typed: pages of a book, or verses of the Quran. */
export type ReadingDraft = {
  book: string;
  first: number | undefined;
  last: number | undefined;
  passage: Passage;
};

/** The form opens on the page or the verse where the pupil goes on. */
export const readFrom = ({ page, verse }: ReadingPlace): ReadingDraft => ({
  book: page?.bookId ?? quran,
  first: page?.page,
  last: page?.page,
  passage: startAt(verse),
});

export const readingOf = ({
  book,
  first = 0,
  last = 0,
  passage,
}: ReadingDraft): Pick<DepositForm, "pages" | "verses"> =>
  book === quran ? { verses: typedVerses(passage) } : { pages: { bookId: book, first, last } };
