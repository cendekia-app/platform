import { m } from "@cendekia/i18n/messages";
import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@phosphor-icons/react";

type Step = { label: string; sub?: string; state: "done" | "now" | "next" };

type StepsProps = { items: Step[]; orientation?: "auto" | "vertical"; className?: string };

/**
 * A process as numbered steps: done ones carry a check, the current one is ringed and says so to screen readers.
 * `auto` runs across a wide container and stacks on a narrow one; `vertical` always stacks, with a rail between
 * numbers that turns blue once a step is done.
 */
export function Steps({ items, orientation = "auto", className }: StepsProps) {
  const vertical = orientation === "vertical";
  return (
    <ol
      className={cn(
        vertical ? "flex flex-col" : "grid gap-3 @2xl:auto-cols-fr @2xl:grid-flow-col",
        className,
      )}
    >
      {items.map((s, i) => {
        const last = i === items.length - 1;
        return (
          <li
            key={s.label}
            aria-current={s.state === "now" ? "step" : undefined}
            className={cn(
              "relative flex gap-3",
              vertical ? !last && "min-h-14 pb-3" : "items-start @2xl:flex-col",
            )}
          >
            {!last && <Rail done={s.state === "done"} vertical={vertical} />}
            <Dot state={s.state} n={i + 1} />
            <span className={cn("min-w-0", vertical && "pt-1")}>
              <span
                className={cn(
                  "block text-sm leading-5 font-medium",
                  s.state === "next" && "text-muted-foreground",
                )}
              >
                {s.label}
              </span>
              {s.sub && (
                <span className="block text-xs text-muted-foreground">
                  <Facts>{s.sub}</Facts>
                </span>
              )}
            </span>
          </li>
        );
      })}
    </ol>
  );
}

function Rail({ done, vertical }: { done: boolean; vertical: boolean }) {
  return (
    <span
      aria-hidden
      className={cn(
        "absolute rounded-full",
        vertical
          ? "top-8.5 bottom-0.5 left-3.5 w-px"
          : "hidden h-px @2xl:top-3.5 @2xl:right-0 @2xl:left-9 @2xl:block",
        done ? "bg-primary" : "bg-border",
      )}
    />
  );
}

function Dot({ state, n }: { state: Step["state"]; n: number }) {
  return (
    <span
      className={cn(
        "relative z-10 grid size-7 shrink-0 place-items-center rounded-full text-xs font-semibold tabular",
        state === "done" && "bg-primary text-primary-foreground",
        state === "now" && "bg-primary-soft text-primary-ink ring-2 ring-primary",
        state === "next" && "bg-card text-muted-foreground ring-1 ring-border",
      )}
    >
      {state === "done" ? (
        <>
          <CheckIcon weight="bold" className="size-4" aria-hidden />
          <span className="sr-only">{m.steps_done({ n })}</span>
        </>
      ) : (
        n
      )}
    </span>
  );
}
