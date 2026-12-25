import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { FlagIcon } from "@phosphor-icons/react";

/** Every question by its number: what is answered, what is still open, and what the student doubts. */
export function NumberGrid({
  questions,
  open,
  unsure,
  index,
  onPick,
}: {
  questions: readonly StudentExamQuestion[];
  open: readonly number[];
  unsure: readonly string[];
  index: number;
  onPick: (index: number) => void;
}) {
  return (
    <ol className="grid grid-cols-5 gap-2 sm:grid-cols-6">
      {questions.map(({ id }, i) => {
        const answered = !open.includes(i + 1);
        const doubted = unsure.includes(id);
        return (
          <li key={id}>
            <button
              type="button"
              aria-current={i === index ? "step" : undefined}
              aria-label={[
                m.exm_number_of({ number: i + 1 }),
                answered ? m.exr_answered() : m.exr_open(),
                doubted && m.exr_unsure(),
              ]
                .filter(Boolean)
                .join(", ")}
              onClick={() => onPick(i)}
              className={cn(
                "relative grid h-12 w-full place-items-center rounded-md text-sm font-semibold tabular shadow-control outline-none focus-visible:shadow-focus",
                answered ? "bg-primary-soft text-primary-ink" : "bg-card",
                i === index && "ring-2 ring-primary",
              )}
            >
              {i + 1}
              {doubted && (
                <FlagIcon
                  aria-hidden
                  weight="fill"
                  className="absolute top-1 right-1 size-3 text-warning"
                />
              )}
            </button>
          </li>
        );
      })}
    </ol>
  );
}
