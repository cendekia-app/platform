import { Tooltip as TooltipPrimitive } from "radix-ui";
import type { ReactNode } from "react";

import { cn } from "../lib/utils";

type TooltipProps = {
  /** The short label; it becomes the trigger's accessible description. */
  content: ReactNode;
  /** A quieter second line under the label, such as why a control is locked. */
  detail?: string;
  /** A key hint shown after the label, such as "/" or "Ctrl K". */
  shortcut?: string;
  side?: "top" | "right" | "bottom" | "left";
  /** One focusable element, such as an icon Button with its own `aria-label`. */
  children: ReactNode;
  className?: string;
};

/** A short label on hover and keyboard focus; Escape hides it. Never the only place information appears. */
export function Tooltip({
  content,
  detail,
  shortcut,
  side = "top",
  children,
  className,
}: TooltipProps) {
  return (
    <TooltipPrimitive.Provider delayDuration={250}>
      <TooltipPrimitive.Root>
        <TooltipPrimitive.Trigger asChild>{children}</TooltipPrimitive.Trigger>
        <TooltipPrimitive.Portal>
          <TooltipPrimitive.Content
            data-slot="tooltip-content"
            side={side}
            sideOffset={6}
            collisionPadding={8}
            className={cn(
              "z-50 flex max-w-64 origin-(--radix-tooltip-content-transform-origin) items-center gap-2 rounded-md bg-ink px-2 py-1 text-xs font-medium text-ink-foreground shadow-pop ease-out-quint data-[state=closed]:animate-out data-[state=closed]:duration-100 data-[state=closed]:fade-out-0 data-[state=delayed-open]:animate-in data-[state=delayed-open]:duration-150 data-[state=delayed-open]:fade-in-0 data-[state=delayed-open]:zoom-in-95",
              className,
            )}
          >
            {detail ? (
              <span className="flex flex-col">
                <span>{content}</span>
                <span className="font-normal text-ink-foreground/70">{detail}</span>
              </span>
            ) : (
              content
            )}
            {shortcut && (
              <kbd className="rounded-xs bg-ink-foreground/15 px-1 font-sans text-ink-foreground">
                {shortcut}
              </kbd>
            )}
            <TooltipPrimitive.Arrow className="fill-ink" width={10} height={5} />
          </TooltipPrimitive.Content>
        </TooltipPrimitive.Portal>
      </TooltipPrimitive.Root>
    </TooltipPrimitive.Provider>
  );
}
