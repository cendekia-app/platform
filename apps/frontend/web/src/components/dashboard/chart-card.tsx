import { m } from "@cendekia/i18n/messages";
import { getLocale } from "@cendekia/i18n/runtime";
import { buttonVariants } from "@cendekia/ui/components/button";
import { signed } from "@cendekia/ui/components/trend-pill";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import type { PagePath } from "~/lib/page-path";

import type { Icon } from "./icon";
import { Money } from "./money";
import { RouteLink } from "./route-link";

type ChangeUnit = "percent" | "percentage-points";

function changeLabel(value: number, unit: ChangeUnit) {
  if (unit === "percent") return `${signed(value)}%`;
  const change = signed(value, getLocale());
  return Math.abs(value) === 1
    ? m.dashboard_delta_percentage_point({ value: change })
    : m.dashboard_delta_percentage_points({ value: change });
}

/** Change against the previous period as a phrase: signed number in success or danger ink, the period in muted. */
function Delta({ value, unit }: { value: number; unit: ChangeUnit }) {
  return (
    <span className="text-sm">
      <span
        className={cn(
          "font-semibold tabular",
          value >= 0 ? "text-success-ink" : "text-destructive-ink",
        )}
      >
        {changeLabel(value, unit)}
      </span>
      <span className="ml-1.5 text-faint-foreground">{m.dashboard_from_prior()}</span>
    </span>
  );
}

/** The headline: a large figure, a smaller word ("November", "3 lembaga"), or a short rupiah amount. */
type Headline = { figure?: string | number; word?: string; money?: number };

function HeadlineValue({ figure, word, money }: Headline) {
  if (money !== undefined) return <Money value={money} size="xl" compact />;
  if (word !== undefined)
    return <span className="text-xl font-semibold tracking-tight tabular">{word}</span>;
  return <span className="text-3xl font-semibold tracking-display tabular">{figure}</span>;
}

type ChartCardProps = Headline & {
  icon?: Icon;
  title: string;
  change?: number | null;
  /** Percent for a relative change, percentage points for the difference between rates. */
  changeUnit?: ChangeUnit;
  /** The full list behind the card, opened by "Semua"; a card with it runs its list to the edges. */
  all?: PagePath;
  children: ReactNode;
  className?: string;
};

/**
 * Card frame for charts and lists. With an icon: a neutral raised tile (Sakola v1 style, no colour) beside the title
 * and headline figure; without one it is a plain titled card.
 */
export function ChartCard({
  icon: Glyph,
  title,
  change,
  changeUnit = "percent",
  all,
  children,
  className,
  ...headline
}: ChartCardProps) {
  const hasChange = change !== undefined && change !== null;
  const shown = Object.values(headline).some((v) => v !== undefined) || hasChange;
  const pad = !all;
  return (
    <section
      className={cn(
        "@container flex min-w-0 flex-col rounded-xl bg-card shadow-card",
        pad && "p-5",
        className,
      )}
    >
      <div className={cn("flex flex-wrap items-center gap-3", !pad && "px-5 pt-5")}>
        {Glyph && (
          <span className="grid size-10 shrink-0 place-items-center rounded-lg bg-card text-foreground shadow-raised">
            <Glyph aria-hidden className="size-5" />
          </span>
        )}
        <div className="min-w-0 flex-1 basis-48">
          <h2
            className={cn(
              "tracking-snug",
              Glyph && shown ? "text-sm text-muted-foreground" : "text-md font-semibold",
            )}
          >
            {title}
          </h2>
          {shown && (
            <div className="mt-0.5 flex flex-wrap items-baseline gap-x-2.5 gap-y-1">
              <HeadlineValue {...headline} />
              {hasChange && <Delta value={change} unit={changeUnit} />}
            </div>
          )}
        </div>
        {all && (
          <RouteLink route={all} className={buttonVariants({ variant: "ghost", size: "xs" })}>
            {m.dashboard_all()}
          </RouteLink>
        )}
      </div>
      <div className={cn("mt-4 flex min-w-0 flex-1 flex-col", !pad && "pb-2")}>
        {all ? <ul className="px-2">{children}</ul> : children}
      </div>
    </section>
  );
}
