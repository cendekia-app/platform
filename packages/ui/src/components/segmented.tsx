import * as motion from "motion/react-m";
import { useId } from "react";

import { spring } from "../lib/motion";
import { cn } from "../lib/utils";

export type SegmentedOption<T extends string> = {
  value: T;
  label: React.ReactNode;
  count?: number;
};

/** Grey track, white raised thumb that slides between options (Halo Board/List, Mebius Week/Month). */
export function Segmented<T extends string>({
  options,
  value,
  onChange,
  size = "sm",
  fill,
  className,
}: {
  options: SegmentedOption<T>[];
  /** Stretches to its container with equal segments: phone view switches. */
  fill?: boolean;
  value: T;
  onChange: (value: T) => void;
  size?: "xs" | "sm";
  className?: string;
}) {
  const id = useId();
  return (
    <div
      role="tablist"
      className={cn(
        "ring-hairline inline-flex max-w-full shrink-0 scrollbar-none items-center overflow-x-auto rounded-md bg-muted p-0.5",
        fill && "flex w-full",
        className,
      )}
    >
      {options.map((o) => {
        const active = o.value === value;
        return (
          <button
            key={o.value}
            role="tab"
            aria-selected={active}
            onClick={() => onChange(o.value)}
            className={cn(
              "relative inline-flex items-center gap-1.5 rounded-sm font-medium whitespace-nowrap transition-colors outline-none focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-ring [&_svg]:size-3.5",
              size === "xs" ? "h-7 px-2.5 text-xs" : "h-8 px-3 text-sm",
              fill && "flex-1 justify-center px-2",
              active ? "text-foreground" : "text-muted-foreground hover:text-foreground",
            )}
          >
            {active && (
              <motion.span
                layoutId={`seg-${id}`}
                transition={spring}
                className="absolute inset-0 rounded-sm bg-card shadow-raised"
              />
            )}
            <span className="relative z-10 inline-flex items-center gap-1.5">
              {o.label}
              {o.count !== undefined && (
                <span className="tabular text-xs text-muted-foreground">{o.count}</span>
              )}
            </span>
          </button>
        );
      })}
    </div>
  );
}
