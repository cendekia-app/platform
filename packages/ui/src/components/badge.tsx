import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

const badgeVariants = cva(
  "inline-flex h-6 shrink-0 items-center gap-1 rounded-full px-2.5 text-xs font-medium whitespace-nowrap tabular-nums [&_svg]:pointer-events-none [&_svg]:size-3.5",
  {
    variants: {
      tone: {
        neutral: "bg-muted text-foreground",
        success: "bg-success-soft text-success-ink",
        warning: "bg-warning-soft text-warning-ink",
        danger: "bg-destructive-soft text-destructive-ink",
      },
    },
    defaultVariants: { tone: "neutral" },
  },
);

type BadgeProps = ComponentProps<"span"> & VariantProps<typeof badgeVariants>;

/** A status chip: the soft fill and ink text of its tone, always with a word, never a button. */
export function Badge({ className, tone, ...props }: BadgeProps) {
  return <span data-slot="badge" className={cn(badgeVariants({ tone, className }))} {...props} />;
}

/**
 * A count beside a navigation item: quiet by default, the text colour on the page in view, and orange when the work
 * is urgent. The urgent number is dark ink, not white, so it reads at 4.5:1 on the orange in both themes.
 */
export function Count({
  className,
  active,
  urgent,
  ...props
}: ComponentProps<"span"> & { active?: boolean; urgent?: boolean }) {
  return (
    <span
      data-slot="count"
      className={cn(
        "inline-flex h-5 min-w-5 items-center justify-center rounded-full text-xs leading-none font-medium tabular-nums",
        urgent
          ? "bg-tone-orange px-1.5 text-ink"
          : active
            ? "px-1 text-foreground"
            : "px-1 text-muted-foreground",
        className,
      )}
      {...props}
    />
  );
}
