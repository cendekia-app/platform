import { m } from "@cendekia/i18n/messages";
import { buttonVariants } from "@cendekia/ui/components/button";
import { cn } from "@cendekia/ui/lib/utils";
import type { ReactNode } from "react";

import type { Icon } from "./icon";
import { Money } from "./money";
import { RouteLink } from "./route-link";
import { signed } from "./trend-pill";

/** Change against the previous period as a phrase: signed number in success or danger ink, the period in muted. */
function Delta({ value }: { value: number }) {
  return (
    <span className="text-sm">
      <span
        className={cn(
          "font-semibold tabular",
          value >= 0 ? "text-success-ink" : "text-destructive-ink",
        )}
      >
        {signed(value)}%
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
  /** The full list behind the card, opened by "Semua"; a card with it runs its list to the edges. */
  all?: string;
  controls?: ReactNode;
  pad?: boolean;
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
  all,
  controls,
  pad: padProp,
  children,
  className,
  ...headline
}: ChartCardProps) {
  const hasChange = change !== undefined && change !== null;
  const shown = Object.values(headline).some((v) => v !== undefined) || hasChange;
  const pad = padProp ?? !all;
  const body = all && !controls ? <ul className="px-2">{children}</ul> : children;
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
        <div className="min-w-48 flex-1">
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
              {hasChange && <Delta value={change} />}
            </div>
          )}
        </div>
        <ChartCardActions controls={controls} all={all} />
      </div>
      <div className={cn("mt-4 flex min-w-0 flex-1 flex-col", !pad && "pb-2")}>{body}</div>
    </section>
  );
}

function ChartCardActions({ controls, all }: { controls?: ReactNode; all?: string }) {
  if (!controls && !all) return null;
  return (
    <div className="flex flex-wrap items-center gap-2">
      {controls}
      {all && (
        <RouteLink route={all} className={buttonVariants({ variant: "ghost", size: "xs" })}>
          {m.dashboard_all()}
        </RouteLink>
      )}
    </div>
  );
}
