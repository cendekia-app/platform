import type { StudentExamQuestion } from "@cendekia/api-client/exam";
import { formatNumber } from "@cendekia/i18n";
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
  /** The question on the screen, if one is. */
  index?: number;
  onPick: (index: number) => void;
}) {
  return (
    <ol className="grid grid-cols-[repeat(auto-fill,minmax(2.75rem,1fr))] gap-2">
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
                "relative grid h-11 w-full place-items-center rounded-md text-sm font-semibold tabular shadow-control outline-none focus-visible:shadow-focus",
                answered ? "bg-primary text-primary-foreground" : "bg-card",
                i === index && "ring-2 ring-primary ring-offset-2 ring-offset-card",
              )}
            >
              {i + 1}
              {doubted && (
                <FlagIcon
                  aria-hidden
                  weight="fill"
                  className="absolute -top-1.5 -right-1 size-4 text-warning"
                />
              )}
            </button>
          </li>
        );
      })}
    </ol>
  );
}

/** What the looks of the numbers mean, with how many there are of each. */
export function NumberLegend({
  total,
  open,
  unsure,
}: {
  total: number;
  open: number;
  unsure: number;
}) {
  const lines = [
    { swatch: "bg-primary", label: m.exr_answered(), count: total - open },
    { swatch: "bg-card shadow-control", label: m.exr_open(), count: open },
  ];
  return (
    <dl className="flex flex-col gap-1.5 text-sm">
      {lines.map(({ swatch, label, count }) => (
        <div key={label} className="flex items-center gap-2">
          <span aria-hidden className={cn("size-4 rounded-xs", swatch)} />
          <dt className="flex-1 text-muted-foreground first-letter:uppercase">{label}</dt>
          <dd className="font-medium tabular">{formatNumber(count)}</dd>
        </div>
      ))}
      <div className="flex items-center gap-2">
        <FlagIcon aria-hidden weight="fill" className="size-4 text-warning" />
        <dt className="flex-1 text-muted-foreground">{m.exr_unsure()}</dt>
        <dd className="font-medium tabular">{formatNumber(unsure)}</dd>
      </div>
    </dl>
  );
}

/** How far the exam is at a glance, one piece per question. The numbers say the same to a screen reader. */
export function NumberStrip({
  questions,
  open,
  unsure,
  index,
}: Pick<Parameters<typeof NumberGrid>[0], "questions" | "open" | "unsure" | "index">) {
  return (
    <div aria-hidden className="flex h-1 shrink-0 gap-px bg-card">
      {questions.map(({ id }, i) => (
        <span
          key={id}
          className={cn(
            "flex-1 bg-border transition-colors motion-reduce:transition-none",
            !open.includes(i + 1) && "bg-primary",
            unsure.includes(id) && "bg-warning",
            i === index && open.includes(i + 1) && !unsure.includes(id) && "bg-border-strong",
          )}
        />
      ))}
    </div>
  );
}
