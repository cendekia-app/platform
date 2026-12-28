import { cva, type VariantProps } from "class-variance-authority";
import { Slot } from "radix-ui";
import type { ComponentProps, MouseEvent } from "react";

import { cn } from "../lib/utils";

/**
 * The only colours a button takes:
 * - primary: the one main action of a page header, dialog or sheet; layered brand blue, at most one per view.
 * - secondary: every other action; card surface with a hairline.
 * - ghost: icon buttons, toolbars and row actions.
 * - danger: destructive actions; the confirm step lives in a dialog.
 * - link: inline text actions.
 *
 * Every button shows a 2 px focus ring for keyboard users only, nudges down 1 px on press, keeps a 44 by 44 px hit area on
 * touch screens without changing its drawn size, marks a toggle that is on (`aria-pressed`) with the soft brand fill,
 * and shows `loading` as a spinner over the kept label so the width never jumps.
 */
const buttonVariants = cva(
  "relative inline-flex shrink-0 items-center justify-center gap-1.5 font-medium whitespace-nowrap transition-control select-none active:translate-y-px disabled:pointer-events-none disabled:opacity-50 aria-busy:pointer-events-none not-aria-busy:aria-disabled:pointer-events-none not-aria-busy:aria-disabled:opacity-50 aria-pressed:bg-primary-soft aria-pressed:text-primary-ink aria-pressed:shadow-ring pointer-coarse:after:absolute pointer-coarse:after:top-1/2 pointer-coarse:after:left-1/2 pointer-coarse:after:h-11 pointer-coarse:after:w-full pointer-coarse:after:min-w-11 pointer-coarse:after:-translate-x-1/2 pointer-coarse:after:-translate-y-1/2 [&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        primary:
          "bg-primary-layered text-primary-foreground shadow-primary hover:brightness-105 [&_svg]:text-primary-foreground/85",
        secondary:
          "bg-card text-foreground shadow-control hover:bg-subtle hover:shadow-control-hover [&_svg]:text-muted-foreground",
        ghost: "text-muted-foreground hover:bg-muted hover:text-foreground",
        danger: "bg-card text-destructive-ink shadow-control hover:bg-destructive-soft",
        link: "text-foreground underline-offset-4 hover:underline [&_svg]:text-muted-foreground",
      },
      size: {
        xs: "h-7 rounded-sm px-2 text-xs",
        sm: "h-9 rounded-sm px-3 text-sm",
        md: "h-9 rounded-md px-3.5 text-sm",
        lg: "h-10 rounded-md px-4 text-base",
        icon: "size-9 rounded-sm",
        "icon-sm": "size-8 rounded-sm",
        /** A key of an on-screen keypad. */
        key: "h-16 rounded-md px-3 text-xl tabular",
      },
      pill: { true: "rounded-full" },
      /** A long label breaks over lines instead of running out of a narrow place. */
      wrap: { true: "h-auto min-h-9 max-w-full min-w-0 shrink py-1.5 whitespace-normal" },
    },
    compoundVariants: [{ variant: "link", className: "h-auto px-0" }],
    defaultVariants: { variant: "secondary", size: "sm" },
  },
);

type ButtonProps = ComponentProps<"button"> &
  VariantProps<typeof buttonVariants> & {
    /** Render as the child element (for example a Link) with button styles. */
    asChild?: boolean;
    /**
     * Ignore presses until the action settles; a native button also shows a spinner over its label. With asChild the
     * press is stopped before the child's onClick, but a child's own onClickCapture runs first and must guard itself.
     */
    loading?: boolean;
  };

export function Button({
  className,
  variant,
  size,
  pill,
  wrap,
  asChild = false,
  loading = false,
  type,
  children,
  onClick,
  ...props
}: ButtonProps) {
  const classes = cn(buttonVariants({ variant, size, pill, wrap }), className);
  const press: Pick<ButtonProps, "aria-busy" | "aria-disabled" | "onClick" | "onClickCapture"> =
    loading
      ? { "aria-busy": true, "aria-disabled": true, onClickCapture: blockActivation }
      : { onClick };
  if (asChild) {
    // The child decides its own element, so an explicit type passes through and no default is added.
    const childProps = { type, ...props, ...press };
    return (
      <Slot.Root data-slot="button" className={classes} {...childProps}>
        {children}
      </Slot.Root>
    );
  }
  return (
    <button data-slot="button" type={type ?? "button"} className={classes} {...props} {...press}>
      {loading ? (
        <>
          <span className="inline-flex items-center gap-1.5 opacity-0">{children}</span>
          <span className="absolute inset-0 grid place-items-center">
            <Spinner />
          </span>
        </>
      ) : (
        children
      )}
    </button>
  );
}

/**
 * Blocks a press while loading. A click, a key press and a form's implicit submission all reach the element as a
 * click. Stopping it in the capture phase runs before any handler, also a slotted child's own, and cancelling it
 * stops a submit or a navigation without `disabled`, which would drop focus.
 */
function blockActivation(event: MouseEvent<HTMLElement>) {
  event.preventDefault();
  event.stopPropagation();
}

/** A 16 px ring in the current text colour; still under reduced motion, where the kept label carries the state. */
export function Spinner() {
  return (
    <svg
      viewBox="0 0 16 16"
      fill="none"
      aria-hidden
      className="size-4 animate-spin motion-reduce:animate-none"
    >
      <circle cx="8" cy="8" r="6" stroke="currentColor" strokeOpacity="0.25" strokeWidth="2" />
      <path d="M14 8a6 6 0 0 0-6-6" stroke="currentColor" strokeWidth="2" strokeLinecap="round" />
    </svg>
  );
}

export { buttonVariants };
