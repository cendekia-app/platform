import type { ExamItemFacts } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";

const levels: Record<ExamItemFacts["level"], () => string> = {
  easy: m.exm_level_easy,
  medium: m.exm_level_medium,
  hard: m.exm_level_hard,
};
export const levelName = (level: ExamItemFacts["level"]) => levels[level]();

/** What a teacher may want to change about a question; nothing when it did its work. */
export function advice({ weak, separation, options }: ExamItemFacts): string[] {
  const idle = options.filter((option) => option.idle).map(({ letter }) => letter);
  return [
    weak &&
      (separation !== undefined && separation < 0 ? m.exm_advice_reverse() : m.exm_advice_weak()),
    idle.length > 0 && m.exm_advice_idle({ letters: idle.join(", ") }),
  ].filter((line) => line !== false);
}
