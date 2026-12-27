import { Tabs as TabsPrimitive } from "radix-ui";
import type { ComponentProps } from "react";

import { cn } from "../lib/utils";

/** Section tabs for a page or a detail view; arrow keys move between tabs. */
export function Tabs({ className, ...props }: ComponentProps<typeof TabsPrimitive.Root>) {
  return (
    <TabsPrimitive.Root
      data-slot="tabs"
      className={cn("flex flex-col gap-4 data-[orientation=vertical]:flex-row", className)}
      {...props}
    />
  );
}

/** Space left beside the selected tab, so the edge of the next one shows there is more. */
const PEEK = 24;

/** Moves the row, never the page, until the selected tab is whole. */
function showSelected(list: HTMLElement) {
  const tab = list.querySelector('[role="tab"][data-state="active"]')?.getBoundingClientRect();
  if (!tab) return;
  const row = list.getBoundingClientRect();
  if (tab.left < row.left) list.scrollLeft += tab.left - row.left - PEEK;
  else if (tab.right > row.right) list.scrollLeft += tab.right - row.right + PEEK;
}

/** Keeps the selected tab in view, also when a link or the page selects it. */
function followSelected(list: HTMLElement | null) {
  if (!list) return undefined;
  showSelected(list);
  const changes = new MutationObserver(() => showSelected(list));
  changes.observe(list, { attributeFilter: ["data-state"], childList: true, subtree: true });
  return () => changes.disconnect();
}

/** The row of tabs, underlined by a hairline; a column with a hairline on its end side when vertical. */
export function TabsList({
  className,
  ...props
}: Omit<ComponentProps<typeof TabsPrimitive.List>, "ref">) {
  return (
    <TabsPrimitive.List
      ref={followSelected}
      data-slot="tabs-list"
      className={cn(
        "flex gap-4 overflow-x-auto border-b border-border data-[orientation=vertical]:flex-col data-[orientation=vertical]:gap-1 data-[orientation=vertical]:overflow-x-visible data-[orientation=vertical]:overflow-y-auto data-[orientation=vertical]:border-e data-[orientation=vertical]:border-b-0",
        className,
      )}
      {...props}
    />
  );
}

/** One tab; the selected tab is set in ink with a brand-blue underline, or an end-side bar when vertical. */
export function TabsTrigger({ className, ...props }: ComponentProps<typeof TabsPrimitive.Trigger>) {
  return (
    <TabsPrimitive.Trigger
      data-slot="tabs-trigger"
      className={cn(
        "relative inline-flex h-10 shrink-0 items-center gap-1.5 rounded-xs px-1 text-sm font-medium whitespace-nowrap text-muted-foreground transition-colors outline-none after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:rounded-full after:bg-primary after:opacity-0 after:transition-opacity hover:text-foreground focus-visible:text-foreground focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring focus-visible:outline-solid disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:text-muted-foreground data-[orientation=vertical]:pe-3 data-[orientation=vertical]:after:inset-x-auto data-[orientation=vertical]:after:inset-y-1 data-[orientation=vertical]:after:end-0 data-[orientation=vertical]:after:h-auto data-[orientation=vertical]:after:w-0.5 data-[state=active]:text-foreground data-[state=active]:after:opacity-100 [&_svg]:pointer-events-none [&_svg]:size-4",
        className,
      )}
      {...props}
    />
  );
}

/** The panel shown for the selected tab. */
export function TabsContent({ className, ...props }: ComponentProps<typeof TabsPrimitive.Content>) {
  return (
    <TabsPrimitive.Content
      data-slot="tabs-content"
      className={cn("rounded-sm outline-none focus-visible:shadow-focus", className)}
      {...props}
    />
  );
}
