import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/** One placeholder shape; size it like the content it stands in for so nothing jumps when data arrives. */
export function Skeleton({ className, ...props }: ComponentProps<"span">) {
  return (
    <span
      data-slot="skeleton"
      aria-hidden="true"
      className={cn("block animate-shimmer rounded-md bg-shimmer", className)}
      {...props}
    />
  );
}

type SkeletonGroupProps = ComponentProps<"output"> & {
  /** What screen readers hear while the shapes show. */
  label?: string;
};

/** Wraps the skeletons of one loading view in the final layout and announces it as loading. */
export function SkeletonGroup({ label = "Memuat", className, ...props }: SkeletonGroupProps) {
  return (
    <output
      data-slot="skeleton-group"
      aria-label={label}
      aria-busy="true"
      className={cn("block", className)}
      {...props}
    />
  );
}
