import type {
  BookPage,
  ChildTahfizh,
  Deposit,
  DepositText,
  Goal,
  JuzState,
  ReadingBook,
  ReadingPlace,
  TahfizhExam,
} from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

import { passageText, spanText } from "./mushaf";

/** What was recited and how, in the same words for teachers and families. */
export const kindName: Record<Deposit["kind"], () => string> = {
  new: m.hafalan_kind_new,
  revision: m.hafalan_kind_revision,
  earlier: m.hafalan_kind_earlier,
  reading: m.hafalan_kind_reading,
};
export const fluencyName: Record<Deposit["fluency"], () => string> = {
  fluent: m.hafalan_fluent,
  hesitant: m.hafalan_hesitant,
  repeat: m.hafalan_repeat,
};

type Known = Pick<JuzState, "memorised" | "size">;

/** Whole percents of a juz: 100 only when nothing is missing, and never 0 once a verse is known. */
export function sharePercent({ memorised, size }: Known): number {
  if (memorised === 0) return 0;
  return Math.max(1, Math.floor((memorised / size) * 100));
}

/** The thirty bars in words: which juz are complete and which have begun. Undefined when there are none. */
export function juzInWords(juz: readonly JuzState[]) {
  const list = (items: readonly string[]) => (items.length > 0 ? items.join(", ") : undefined);
  const begun = juz.filter(({ memorised }) => memorised > 0);
  return {
    done: list(
      begun
        .filter(({ memorised, size }) => memorised === size)
        .map((state) => formatNumber(state.juz)),
    ),
    partial: list(
      begun
        .filter(({ memorised, size }) => memorised < size)
        .map((state) => `${formatNumber(state.juz)} (${formatNumber(sharePercent(state))}%)`),
    ),
  };
}

type Books = readonly ReadingBook[];
export const bookName = (id: string, books: Books) =>
  books.find((one) => one.id === id)?.name ?? "";

const range = (first: number, last: number) =>
  first === last ? formatNumber(first) : `${formatNumber(first)}–${formatNumber(last)}`;

/** What was heard: "Al-Mulk 1–11", or "Jilid 3, hal. 37–38". */
export function heardText({ verses, pages }: Pick<DepositText, "verses" | "pages">, books: Books) {
  if (pages)
    return m.hafalan_page({
      book: bookName(pages.bookId, books),
      page: range(pages.first, pages.last),
    });
  return verses ? passageText(verses.first, verses.last) : "";
}

/** "Juz 29–30", or the book whose test it was. */
export const examText = ({ juz, bookId }: Pick<TahfizhExam, "juz" | "bookId">, books: Books) =>
  juz
    ? m.hafalan_juz_number({ number: range(juz.first, juz.last) })
    : m.hafalan_book_test({ book: bookName(bookId ?? "", books) });

const pageText = ({ bookId, page }: BookPage, books: Books) =>
  m.hafalan_page({ book: bookName(bookId, books), page: formatNumber(page) });

/** Where a pupil goes on reading, or the book they are ready to be tested on. */
export function readOnText({ page, verse, testDue }: ReadingPlace, books: Books) {
  if (!page) return verse ? passageText(verse, verse) : "";
  return testDue
    ? m.hafalan_read_test({ book: bookName(page.bookId, books) })
    : pageText(page, books);
}

/** Whether reading is worth a line: somebody heard the pupil read, or tested them on a book. */
export const readsHere = ({ lastRead, exams }: Pick<ChildTahfizh, "lastRead" | "exams">) =>
  lastRead !== undefined || exams.some(({ bookId }) => bookId !== undefined);

/** A goal, a line for each part, with how far the pupil is. `day` writes the last day; without it the line has none. */
export function goalFacts(goal: Goal | undefined, books: Books, day?: (iso: string) => string) {
  if (!goal) return [];
  const { learn, read, by, known, size } = goal;
  const line = (label: string, text: string) => ({
    label,
    value: day ? m.hafalan_goal_until({ goal: text, date: day(by) }) : text,
  });
  const percent = formatNumber(sharePercent({ memorised: known, size }));
  return [
    learn &&
      line(
        m.hafalan_goal_learn(),
        m.hafalan_goal_known({ passage: spanText(learn.first, learn.last), percent }),
      ),
    read && line(m.hafalan_goal_read(), pageText(read, books)),
  ].filter((fact) => fact !== undefined);
}
