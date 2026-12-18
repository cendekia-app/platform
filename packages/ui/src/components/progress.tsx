import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

const progressVariants = cva(
  "block w-full appearance-none overflow-hidden rounded-full border-0 bg-muted indeterminate:bg-[repeating-linear-gradient(-45deg,var(--color-primary)_0_4px,var(--color-muted)_4px_8px)] [&::-moz-progress-bar]:rounded-full indeterminate:[&::-moz-progress-bar]:bg-transparent [&::-webkit-progress-bar]:bg-transparent [&::-webkit-progress-value]:rounded-full [&::-webkit-progress-value]:transition-[width] [&::-webkit-progress-value]:duration-300 [&::-webkit-progress-value]:ease-out-quint motion-reduce:[&::-webkit-progress-value]:transition-none",
  {
    variants: {
      tone: {
        primary: "[&::-moz-progress-bar]:bg-primary [&::-webkit-progress-value]:bg-primary",
        success: "[&::-moz-progress-bar]:bg-success [&::-webkit-progress-value]:bg-success",
        warning: "[&::-moz-progress-bar]:bg-warning [&::-webkit-progress-value]:bg-warning",
        danger: "[&::-moz-progress-bar]:bg-destructive [&::-webkit-progress-value]:bg-destructive",
        "pocket-1": "[&::-moz-progress-bar]:bg-pocket-1 [&::-webkit-progress-value]:bg-pocket-1",
        "pocket-2": "[&::-moz-progress-bar]:bg-pocket-2 [&::-webkit-progress-value]:bg-pocket-2",
        "pocket-3": "[&::-moz-progress-bar]:bg-pocket-3 [&::-webkit-progress-value]:bg-pocket-3",
        "pocket-4": "[&::-moz-progress-bar]:bg-pocket-4 [&::-webkit-progress-value]:bg-pocket-4",
      },
      size: {
        sm: "h-1",
        md: "h-1.5",
      },
    },
    defaultVariants: { tone: "primary", size: "md" },
  },
);

export type ProgressTone = NonNullable<VariantProps<typeof progressVariants>["tone"]>;

type ProgressProps = Omit<ComponentProps<"progress">, "children"> &
  VariantProps<typeof progressVariants>;

/** A thin bar for how far something has got; name it with `aria-label` or `aria-labelledby`. */
export function Progress({ className, tone, size, max = 100, ...props }: ProgressProps) {
  return (
    <progress
      data-slot="progress"
      max={max}
      className={cn(progressVariants({ tone, size, className }))}
      {...props}
    />
  );
}
