import { cva, type VariantProps } from "class-variance-authority";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/**
 * Status chip. Semantic rule for the whole app (prototype, 8 Dec 2026):
 * - settled states (success = posted, done; info = new, in progress; neutral = draft, inactive) are a calm outlined
 *   pill where colour lives only in the dot;
 * - states that ask someone to act (warning = waiting for a decision or due soon; danger = blocked, mismatch, failed)
 *   get a soft fill and ink text, so the one row that needs a person stands out even in black and white.
 */
const badgeVariants = cva(
  "inline-flex h-5.5 shrink-0 items-center gap-1.5 rounded-full bg-card px-2 text-xs leading-none font-medium whitespace-nowrap text-foreground tabular ring-hairline [&_svg]:pointer-events-none [&_svg]:size-3",
  {
    variants: {
      tone: {
        neutral: "text-muted-foreground",
        info: "",
        success: "",
        warning: "bg-warning-soft text-warning-ink ring-0",
        danger: "bg-destructive-soft text-destructive-ink ring-0",
      },
    },
    defaultVariants: { tone: "neutral" },
  },
);

export type BadgeTone = NonNullable<VariantProps<typeof badgeVariants>["tone"]>;

const DOT: Record<BadgeTone, string> = {
  neutral: "bg-faint-foreground",
  info: "bg-primary",
  success: "bg-success",
  warning: "bg-warning",
  danger: "bg-destructive",
};

type BadgeProps = ComponentProps<"span"> &
  VariantProps<typeof badgeVariants> & {
    /** Words that may break over lines in a narrow card. */
    wrap?: boolean;
  };

/** A status chip with a word, never a button; every tone but neutral carries its dot. */
export function Badge({ className, tone = "neutral", wrap, children, ...props }: BadgeProps) {
  const t = tone ?? "neutral";
  return (
    <span
      data-slot="badge"
      className={cn(
        badgeVariants({ tone: t }),
        wrap && "h-auto max-w-full py-1 whitespace-normal",
        className,
      )}
      {...props}
    >
      {t !== "neutral" && <span aria-hidden className={cn("size-1.5 rounded-full", DOT[t])} />}
      {children}
    </span>
  );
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
