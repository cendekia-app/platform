import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";

import type { PagePath } from "~/lib/page-path";

import { RouteLink } from "./route-link";

export type TimelineItem = {
  id: string;
  time: string;
  title: string;
  meta?: string;
  route: PagePath;
  count?: number;
};

/**
 * Work in order as a timeline: a rail of rings, each step a row with its time. The `current` step is filled and says
 * "Sekarang"; the rest wait their turn.
 */
export function Timeline({ items, current }: { items: TimelineItem[]; current?: string }) {
  return (
    <ol className="relative flex flex-col gap-2.5 pl-7">
      <span aria-hidden className="absolute top-3 bottom-3 left-2.25 w-px bg-border" />
      {items.map((it) => {
        const now = it.id === current;
        return (
          <li key={it.id} className="relative">
            <span
              aria-hidden
              className={cn(
                "absolute top-4 -left-7 grid size-4.5 place-items-center rounded-full bg-card ring-2",
                now ? "ring-primary" : "ring-faint-foreground/40",
              )}
            >
              {now && <span className="size-2 rounded-full bg-primary" />}
            </span>
            <RouteLink
              route={it.route}
              className={cn(
                "group flex w-full items-start gap-3 rounded-lg p-3 text-left text-sm transition-colors outline-none focus-visible:ring-2 focus-visible:ring-ring",
                now ? "bg-primary-soft" : "hover:bg-subtle",
              )}
            >
              <span className="min-w-0 flex-1">
                <span className="block font-medium">{it.title}</span>
                {it.meta && (
                  <span className="mt-0.5 block truncate text-muted-foreground">{it.meta}</span>
                )}
                {now && (
                  <span className="mt-2 inline-flex h-6 items-center gap-1.5 rounded-full px-2 text-xs font-medium text-primary-ink ring-1 ring-primary/40">
                    <span className="size-1.5 rounded-full bg-primary" />
                    {m.dashboard_now()}
                  </span>
                )}
              </span>
              <span className="shrink-0 py-0.5 text-xs text-muted-foreground tabular">
                {it.time}
              </span>
              {it.count !== undefined && (
                <span className="grid size-6 shrink-0 place-items-center rounded-full bg-primary-soft text-xs font-semibold text-primary-ink tabular">
                  {it.count}
                </span>
              )}
            </RouteLink>
          </li>
        );
      })}
    </ol>
  );
}
