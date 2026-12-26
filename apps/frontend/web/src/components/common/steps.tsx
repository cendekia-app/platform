import { Facts } from "@cendekia/ui/components/tag";
import { cn } from "@cendekia/ui/lib/utils";
import { CheckIcon } from "@heroicons/react/20/solid";

export type Step = { label: string; sub?: string; state: "done" | "now" | "next" };

/**
 * A process as numbered steps: done ones carry a check, the current one is ringed and marked
 * `aria-current="step"`. `auto` runs across a wide container and stacks on a narrow one;
 * `vertical` always stacks.
 */
export function Steps({
  items,
  className,
  orientation = "auto",
}: {
  items: Step[];
  className?: string;
  orientation?: "auto" | "vertical";
}) {
  if (orientation === "vertical") {
    return (
      <ol className={cn("flex flex-col", className)}>
        {items.map((s, i) => {
          const last = i === items.length - 1;
          return (
            <li
              key={s.label}
              aria-current={s.state === "now" ? "step" : undefined}
              className={cn("relative flex gap-3", !last && "min-h-14 pb-3")}
            >
              {!last && (
                <span
                  aria-hidden
                  className={cn(
                    "absolute top-8.5 bottom-0.5 left-3.5 w-px rounded-full",
                    s.state === "done" ? "bg-primary" : "bg-border",
                  )}
                />
              )}
              <Dot state={s.state} n={i + 1} />
              <span className="min-w-0 pt-1">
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
  return (
    <ol className={cn("grid gap-3 @2xl:auto-cols-fr @2xl:grid-flow-col", className)}>
      {items.map((s, i) => (
        <li
          key={s.label}
          aria-current={s.state === "now" ? "step" : undefined}
          className="relative flex items-start gap-3 @2xl:flex-col"
        >
          {i < items.length - 1 && (
            <span
              aria-hidden
              className={cn(
                "absolute hidden h-px @2xl:top-3.5 @2xl:right-0 @2xl:left-9 @2xl:block",
                s.state === "done" ? "bg-primary" : "bg-border",
              )}
            />
          )}
          <Dot state={s.state} n={i + 1} />
          <span className="min-w-0">
            <span
              className={cn(
                "block text-sm font-medium",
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
      ))}
    </ol>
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
      {state === "done" ? <CheckIcon className="size-4" aria-hidden /> : n}
    </span>
  );
}
