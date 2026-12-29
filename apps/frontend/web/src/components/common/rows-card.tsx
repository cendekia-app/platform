import { buttonVariants } from "@cendekia/ui/components/button";
import { Card, CardHeader } from "@cendekia/ui/components/card";
import { ArrowRightIcon } from "@heroicons/react/20/solid";
import { useMemo, type ReactNode } from "react";

import { RouteLink } from "~/components/dashboard/route-link";
import type { PagePath } from "~/lib/page-path";

export type RowItem = {
  key?: string;
  lead: string;
  eyebrow?: ReactNode;
  title: ReactNode;
  meta?: ReactNode;
  value?: ReactNode;
  route?: PagePath;
  onClick?: () => void;
};

function RowBody({ row }: { row: RowItem }) {
  return (
    <>
      <span className="grid size-11 shrink-0 place-items-center rounded-md bg-card text-sm font-semibold text-foreground tabular shadow-raised">
        {row.lead}
      </span>
      <span className="min-w-0 flex-1">
        {row.eyebrow && (
          <span className="block truncate text-xs text-faint-foreground">{row.eyebrow}</span>
        )}
        <span className="block truncate font-medium text-foreground">{row.title}</span>
        {row.meta && (
          <span className="block truncate text-xs text-muted-foreground">{row.meta}</span>
        )}
      </span>
      {row.value && <span className="min-w-0 text-right font-semibold tabular">{row.value}</span>}
      <span className="grid size-8 shrink-0 place-items-center rounded-sm text-faint-foreground transition-colors group-hover:bg-primary group-hover:text-primary-foreground">
        <ArrowRightIcon aria-hidden="true" className="size-4" />
      </span>
    </>
  );
}

const rowClass =
  "group flex w-full items-center gap-3.5 px-3 py-3 text-left text-sm outline-none hover:bg-subtle/70 focus-visible:ring-2 focus-visible:ring-ring";

/**
 * A dashboard list in the treasurer's "Serah terima" style: a short code tile, the row's time or owner above its title,
 * a status beside it and a figure on the right; every row opens its page and the header links to the full list.
 */
export function RowsCard({
  icon,
  title,
  all,
  onAll,
  rows,
  className,
}: {
  icon?: ReactNode | false;
  title: string;
  all?: PagePath;
  onAll?: () => void;
  rows: RowItem[];
  className?: string;
}) {
  const allAction = useMemo(() => {
    if (all) {
      return (
        <RouteLink route={all} className={buttonVariants({ variant: "ghost", size: "xs" })}>
          Semua
        </RouteLink>
      );
    }
    if (onAll) {
      return (
        <button
          type="button"
          onClick={onAll}
          className={buttonVariants({ variant: "ghost", size: "xs" })}
        >
          Semua
        </button>
      );
    }
    return undefined;
  }, [all, onAll]);

  return (
    <Card className={className}>
      <CardHeader icon={icon} title={title} actions={allAction} />
      <ul className="px-2 pb-2">
        {rows.map((r, index) => (
          <li
            key={r.key ?? `${r.lead}-${String(index)}`}
            className="border-b border-border/70 last:border-b-0"
          >
            {r.route ? (
              <RouteLink route={r.route} className={rowClass}>
                <RowBody row={r} />
              </RouteLink>
            ) : (
              <button type="button" onClick={r.onClick} className={rowClass}>
                <RowBody row={r} />
              </button>
            )}
          </li>
        ))}
      </ul>
    </Card>
  );
}
