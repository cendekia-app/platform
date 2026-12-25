import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/**
 * The primary action on a phone: full width, docked at the bottom of the page above the safe area, within reach of a
 * thumb. Place it last in the page. From `sm` up it is hidden, and the same action sits in the title bar.
 */
export function ActionDock({ className, ...props }: ComponentProps<"div">) {
  return (
    <div
      data-slot="action-dock"
      className={cn(
        "sticky bottom-0 z-20 mt-auto flex flex-col gap-2 border-t bg-card px-4 pt-3 pb-[max(0.75rem,env(safe-area-inset-bottom))] sm:hidden [&>*]:w-full",
        className,
      )}
      {...props}
    />
  );
}
