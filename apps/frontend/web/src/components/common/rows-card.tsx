import type { ReactNode } from "react";

import { ArrowRow } from "~/components/dashboard/arrow-row";
import { ChartCard } from "~/components/dashboard/chart-card";
import type { Icon } from "~/components/dashboard/icon";

export type RowItem = {
  lead: string | number;
  eyebrow?: ReactNode;
  title: ReactNode;
  meta?: ReactNode;
  value?: ReactNode;
  route: string;
};

/**
 * A dashboard list in the treasurer's "Serah terima" style: a short code tile, the row's time or
 * owner above its title, metadata beside it, and a figure on the right. Every row links to its
 * target route via `<RouteLink>`.
 */
export function RowsCard({
  icon,
  title,
  all,
  rows,
  className,
}: {
  icon?: Icon;
  title: string;
  all: string;
  rows: RowItem[];
  className?: string;
}) {
  return (
    <ChartCard className={className} pad={false} icon={icon} title={title} all={all}>
      {rows.map((r) => (
        <ArrowRow
          key={`${r.route}-${String(r.lead)}`}
          route={r.route}
          lead={{ code: r.lead }}
          eyebrow={r.eyebrow}
          title={r.title}
          meta={r.meta}
          value={r.value}
        />
      ))}
    </ChartCard>
  );
}
