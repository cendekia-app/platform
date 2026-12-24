import type { Deposit, JuzExam, JuzState } from "@cendekia/api-client/tahfizh";
import { formatNumber } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";

/** What was recited and how, in the same words for teachers and families. */
export const kindName: Record<Deposit["kind"], () => string> = {
  new: m.hafalan_kind_new,
  revision: m.hafalan_kind_revision,
  earlier: m.hafalan_kind_earlier,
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

/** "Juz 30", or "Juz 29–30". */
export const examText = ({ firstJuz, lastJuz }: Pick<JuzExam, "firstJuz" | "lastJuz">) =>
  m.hafalan_juz_number({
    number:
      firstJuz === lastJuz
        ? formatNumber(firstJuz)
        : `${formatNumber(firstJuz)}–${formatNumber(lastJuz)}`,
  });
