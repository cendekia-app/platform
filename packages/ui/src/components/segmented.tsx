import * as motion from "motion/react-m";
import { type KeyboardEvent, type ReactNode, useId, useRef } from "react";

import { spring } from "../lib/motion";
import { cn } from "../lib/utils";

export type SegmentedOption<T extends string> = { value: T; label: ReactNode; count?: number };

/**
 * Grey track with a raised sliding thumb between options. Supports keyboard arrow navigation (Left/Right/Home/End)
 * per the WAI-ARIA tablist pattern and never submits an enclosing form.
 */
export function Segmented<T extends string>({
  options,
  value,
  onChange,
  size = "sm",
  fill,
  label,
  className,
}: {
  options: SegmentedOption<T>[];
  /** Stretches to its container with equal segments: phone view switches. */
  fill?: boolean;
  value: T;
  onChange: (value: T) => void;
  size?: "xs" | "sm";
  label?: string;
  className?: string;
}) {
  const id = useId();
  const refs = useRef<(HTMLButtonElement | null)[]>([]);

  const handleKeyDown = (event: KeyboardEvent<HTMLButtonElement>, index: number) => {
    if (options.length === 0) return;
    let nextIndex: number | null = null;
    if (event.key === "ArrowRight") nextIndex = (index + 1) % options.length;
    else if (event.key === "ArrowLeft") nextIndex = (index - 1 + options.length) % options.length;
    else if (event.key === "Home") nextIndex = 0;
    else if (event.key === "End") nextIndex = options.length - 1;
    if (nextIndex === null) return;
    event.preventDefault();
    const target = options[nextIndex];
    if (!target) return;
    onChange(target.value);
    refs.current[nextIndex]?.focus();
  };

  return (
    <div
      role="tablist"
      aria-label={label}
      className={cn(
        "scrollbar-none inline-flex max-w-full shrink-0 items-center overflow-x-auto rounded-md bg-muted p-0.5 ring-hairline",
        fill && "flex w-full",
        className,
      )}
    >
      {options.map((o, index) => {
        const active = o.value === value;
        return (
          <button
            key={o.value}
            ref={(el) => {
              refs.current[index] = el;
            }}
            type="button"
            role="tab"
            tabIndex={active ? 0 : -1}
            aria-selected={active}
            onClick={() => onChange(o.value)}
            onKeyDown={(e) => handleKeyDown(e, index)}
            className={cn(
              "relative inline-flex items-center justify-center gap-1 rounded-sm font-medium whitespace-nowrap transition-colors outline-none focus-visible:shadow-focus sm:gap-1.5",
              fill ? "min-w-0 flex-1" : "shrink-0",
              size === "xs"
                ? "h-7 px-2 text-xs sm:px-2.5 pointer-coarse:h-11 pointer-coarse:min-w-11"
                : "h-8 px-2 text-sm sm:px-3 pointer-coarse:h-11 pointer-coarse:min-w-11",
              active ? "text-foreground" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {active && (
              <motion.span
                layoutId={id}
                transition={spring}
                className="absolute inset-0 rounded-sm bg-card shadow-control"
              />
            )}
            <span className="relative flex items-center gap-1 sm:gap-1.5">
              {o.label}
              {o.count !== undefined && (
                <span
                  className={cn(
                    "rounded-full px-1.5 py-0.5 text-xs leading-none tabular",
                    active ? "bg-muted text-foreground" : "text-faint-foreground",
                  )}
                >
                  {o.count}
                </span>
              )}
            </span>
          </button>
        );
      })}
    </div>
  );
}
