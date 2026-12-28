import { m } from "@cendekia/i18n/messages";
import { CheckIcon } from "@heroicons/react/16/solid";
import type { ReactNode } from "react";

import { cn } from "../lib/utils";
import { Button } from "./button";

export type WizardStep = { key: string; label: string };

/** Where a person is in a task of several steps. A step already done can be opened again. */
export function StepTrail({
  steps,
  current,
  onStep,
  className,
}: {
  steps: readonly WizardStep[];
  current: number;
  onStep: (index: number) => void;
  className?: string;
}) {
  return (
    <ol className={cn("flex items-center gap-2", className)}>
      {steps.map((s, i) => {
        const done = i < current;
        const now = i === current;
        const reachable = i <= current;
        return (
          <li
            key={s.key}
            // The step at hand takes the width of its name first; the others share what is left.
            className={cn(
              "flex min-w-0 items-center gap-2 last:flex-none",
              now ? "flex-auto" : "flex-1",
            )}
          >
            <button
              type="button"
              disabled={!reachable}
              onClick={() => reachable && onStep(i)}
              aria-current={now ? "step" : undefined}
              className="flex min-h-6 min-w-0 items-center gap-2 rounded-md text-left text-sm outline-none focus-visible:shadow-focus disabled:cursor-default"
            >
              <span
                aria-hidden
                className={cn(
                  "grid size-6 shrink-0 place-items-center rounded-md text-xs font-semibold tabular",
                  done && "bg-primary text-primary-foreground",
                  now && "bg-primary-soft text-primary-ink ring-1 ring-primary",
                  !done && !now && "bg-muted text-muted-foreground",
                )}
              >
                {done ? <CheckIcon className="size-3.5" aria-hidden /> : i + 1}
              </span>
              {!now && <span className="sr-only @md:hidden">{s.label}</span>}
              <span
                className={cn(
                  "truncate",
                  now ? "font-medium text-foreground" : "hidden text-muted-foreground @md:inline",
                )}
              >
                {s.label}
              </span>
            </button>
            {i < steps.length - 1 && (
              <span
                aria-hidden
                className={cn("h-px min-w-4 flex-1", done ? "bg-primary" : "bg-border")}
              />
            )}
          </li>
        );
      })}
    </ol>
  );
}

/**
 * Numbered multi-step form. The caller owns the step index and the values so input survives a failed save and a
 * step back. `canNext` gates the forward button per step; the last step's button is `finishLabel`.
 */
export function Wizard({
  steps,
  current,
  onStep,
  canNext = true,
  busy = false,
  finishLabel = m.wizard_save(),
  onFinish,
  children,
  className,
}: {
  steps: WizardStep[];
  current: number;
  onStep: (index: number) => void;
  canNext?: boolean;
  busy?: boolean;
  finishLabel?: string;
  onFinish: () => void;
  children: ReactNode;
  className?: string;
}) {
  const last = current === steps.length - 1;
  return (
    <div className={cn("flex flex-col gap-5", className)}>
      <StepTrail steps={steps} current={current} onStep={onStep} />
      <div>{children}</div>
      <div className="flex items-center justify-between gap-2 border-t pt-4">
        <Button
          type="button"
          variant="ghost"
          disabled={current === 0}
          onClick={() => onStep(current - 1)}
        >
          {m.wizard_back()}
        </Button>
        <span className="text-xs text-muted-foreground tabular">
          {m.wizard_step({ step: current + 1, total: steps.length })}
        </span>
        {last ? (
          <Button
            type="button"
            variant="primary"
            loading={busy}
            disabled={!canNext}
            onClick={onFinish}
          >
            {finishLabel}
          </Button>
        ) : (
          <Button
            type="button"
            variant="primary"
            disabled={!canNext}
            onClick={() => onStep(current + 1)}
          >
            {m.wizard_next()}
          </Button>
        )}
      </div>
    </div>
  );
}

/** Review list shown on a wizard's last step: every value named once, before the save. */
export function ReviewList({ items }: { items: { label: string; value: ReactNode }[] }) {
  return (
    <dl className="flex flex-col divide-y rounded-lg bg-subtle px-4">
      {items.map((i) => (
        <div key={i.label} className="flex items-baseline justify-between gap-4 py-2.5 text-sm">
          <dt className="text-muted-foreground">{i.label}</dt>
          <dd className="text-right font-medium tabular">{i.value}</dd>
        </div>
      ))}
    </dl>
  );
}
