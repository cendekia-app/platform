import { m } from "@cendekia/i18n/messages";
import { Progress } from "@cendekia/ui/components/progress";
import { TrendPill } from "@cendekia/ui/components/trend-pill";
import { cn } from "@cendekia/ui/lib/utils";
import { ArrowRightIcon } from "@heroicons/react/20/solid";

import type { PagePath } from "~/lib/page-path";

import type { Icon } from "./icon";
import { Money } from "./money";
import { RouteLink } from "./route-link";

/** A labelled figure in a card's footer: a count or word, or a rupiah amount. */
type Fact = { label: string } & ({ value: string | number } | { money: number });

export type StatCardProps = {
  icon: Icon;
  title: string;
  /** The figure, or `money` for a rupiah amount shown short ("Rp 186,9 jt"). */
  value?: string | number;
  money?: number;
  of?: string;
  change?: number | null;
  good?: "up" | "down";
  /** One line of context for the footer when the card has no facts. */
  note?: string;
  facts?: Fact[];
  /** The page the card opens. */
  route?: PagePath;
  meter?: number;
};

function Facts({ facts }: { facts: Fact[] }) {
  return (
    <span
      className={cn(
        // A narrow card (two to a phone row) stacks the facts; a wider one sets them side by side.
        "mx-2 mt-auto mb-2 grid grid-cols-1 rounded-xl bg-subtle text-xs @3xs:text-sm",
        facts.length > 1 && "@3xs:grid-cols-2",
      )}
    >
      {facts.map((f, i) => (
        <span
          key={f.label}
          className={cn(
            "flex min-w-0 flex-col gap-0.5 px-2.5 py-1.5 @3xs:px-3 @3xs:py-2",
            i > 0 && "border-t border-border @3xs:border-t-0 @3xs:border-l",
          )}
        >
          <span className="text-xs wrap-anywhere text-muted-foreground">{f.label}</span>
          <span className="truncate font-semibold tabular">
            {"money" in f ? <Money value={f.money} compact /> : f.value}
          </span>
        </span>
      ))}
    </span>
  );
}

function Footer({ note, linked }: { note: string | undefined; linked: boolean }) {
  return (
    <span className="mt-auto flex min-h-9 items-center gap-2 border-t border-border/70 px-4 py-2 text-xs @3xs:min-h-11 @3xs:px-5 @3xs:py-2.5 @3xs:text-sm">
      <span className="min-w-0 flex-1 wrap-anywhere text-muted-foreground">{note}</span>
      {linked && (
        <ArrowRightIcon
          aria-hidden
          className="size-4 shrink-0 text-faint-foreground transition-transform duration-200 group-hover:translate-x-0.5 group-hover:text-primary"
        />
      )}
    </span>
  );
}

function Figure({ value, money, of }: Pick<StatCardProps, "value" | "money" | "of">) {
  return (
    <span className="flex min-w-0 flex-wrap items-baseline gap-x-1.5 gap-y-1">
      <span
        className={cn(
          "max-w-full text-lg leading-none font-semibold tracking-tight tabular @3xs:text-3xl",
          money === undefined ? "wrap-anywhere" : "truncate",
        )}
      >
        {money === undefined ? value : <Money value={money} size="lg" compact />}
      </span>
      {of && (
        <span className="min-w-0 text-xs wrap-anywhere text-faint-foreground tabular @3xs:text-sm">
          {of}
        </span>
      )}
    </span>
  );
}

/**
 * KPI card. The tile sits beside the figure unless a change pill needs the top row. Below them are
 * an optional meter and a footer that always exists, so a row of cards lines up: facts in a quiet inset under the
 * figure, or one line of context with an arrow when the card opens a page.
 */
export function StatCard({
  icon: Glyph,
  title,
  value,
  money,
  of,
  change,
  good,
  note,
  facts,
  route,
  meter,
}: StatCardProps) {
  const hasChange = change !== undefined && change !== null;
  const body = (
    <>
      <span
        className={cn(
          "grid gap-3 p-4 @3xs:p-5 @3xs:pb-4",
          !hasChange && "@3xs:grid-cols-[auto_minmax(0,1fr)] @3xs:items-center",
        )}
      >
        <span className="flex min-w-0 flex-wrap items-start justify-between gap-x-3 gap-y-2">
          <span className="grid size-8 shrink-0 place-items-center rounded-md bg-card text-foreground shadow-control @3xs:size-10">
            <Glyph aria-hidden className="size-4 @3xs:size-5" />
          </span>
          {hasChange && (
            <span
              className={cn(
                "ml-auto flex max-w-full min-w-0 flex-col items-end gap-1 wrap-anywhere",
                // The existing trend pill can wrap its arrow and value when its usual inline layout won't fit.
                "[&>span:first-child]:h-auto [&>span:first-child]:min-h-6 [&>span:first-child]:max-w-full [&>span:first-child]:flex-wrap [&>span:first-child]:justify-end @max-[6rem]:[&>span:first-child]:px-1",
              )}
            >
              <TrendPill value={change} good={good} />
              {/* The footer names the baseline; with facts in its place, the pill names it. */}
              {facts && (
                <span className="text-right text-xs text-faint-foreground">
                  {m.dashboard_vs_prior()}
                </span>
              )}
            </span>
          )}
        </span>
        <span className="flex min-w-0 flex-col gap-1">
          <span className="text-md font-semibold tracking-snug wrap-anywhere text-muted-foreground">
            {title}
          </span>
          <Figure value={value} money={money} of={of} />
        </span>
        {meter !== undefined && (
          <Progress className="col-span-full" value={meter} aria-label={title} />
        )}
      </span>
      {facts ? (
        <Facts facts={facts} />
      ) : (
        <Footer note={note ?? (hasChange ? m.dashboard_vs_prior() : undefined)} linked={!!route} />
      )}
    </>
  );
  const cls =
    "group @container flex flex-col overflow-hidden rounded-xl bg-card text-left shadow-card";
  return route ? (
    <RouteLink
      route={route}
      className={cn(
        cls,
        "transition duration-200 outline-none hover:-translate-y-0.5 hover:shadow-raised focus-visible:ring-2 focus-visible:ring-ring",
      )}
    >
      {body}
    </RouteLink>
  ) : (
    <div className={cls}>{body}</div>
  );
}
