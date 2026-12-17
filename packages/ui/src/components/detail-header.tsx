import type { ReactNode } from "react";

import { cn } from "../lib/utils";

/**
 * Identity block at the top of a detail page or sheet: a visual (avatar or icon tile), the name with its status
 * badge, facts as tags under it, one large figure when the record has one (a balance), and the record's actions.
 */
export function DetailHeader({
  visual,
  title,
  status,
  facts,
  figure,
  figureLabel,
  actions,
  className,
}: {
  visual?: ReactNode;
  title: ReactNode;
  status?: ReactNode;
  facts?: ReactNode;
  figure?: ReactNode;
  figureLabel?: ReactNode;
  actions?: ReactNode;
  className?: string;
}) {
  return (
    <div className={cn("flex flex-col gap-4 @2xl:flex-row @2xl:items-center", className)}>
      <div className="flex min-w-0 flex-1 items-center gap-4">
        {visual}
        <div className="min-w-0">
          <div className="flex flex-wrap items-center gap-2">
            <h1 className="truncate text-xl font-semibold tracking-tight">{title}</h1>
            {status}
          </div>
          {facts && <div className="mt-1.5 flex flex-wrap items-center gap-1">{facts}</div>}
        </div>
      </div>
      {figure !== undefined && (
        <div className="@2xl:text-right">
          {figureLabel && <div className="text-xs text-muted-foreground">{figureLabel}</div>}
          <div className="text-2xl font-semibold tracking-tight tabular">{figure}</div>
        </div>
      )}
      {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
    </div>
  );
}

/** Label / value pairs in two columns, for the Ringkasan tab of a detail page. */
export function FactGrid({
  items,
  className,
}: {
  items: { label: string; value: ReactNode }[];
  className?: string;
}) {
  return (
    <dl className={cn("grid grid-cols-1 gap-x-8 gap-y-3 @lg:grid-cols-2", className)}>
      {items.map((i) => (
        <div
          key={i.label}
          className="flex items-baseline justify-between gap-4 border-b border-dashed pb-2 text-sm"
        >
          <dt className="text-muted-foreground">{i.label}</dt>
          <dd className="text-right font-medium tabular">{i.value}</dd>
        </div>
      ))}
    </dl>
  );
}
