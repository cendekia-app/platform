import { OrgAvatar } from "@cendekia/ui/components/avatar";
import { Badge, type BadgeTone } from "@cendekia/ui/components/badge";
import { Facts } from "@cendekia/ui/components/tag";
import { ArrowRightIcon } from "@heroicons/react/20/solid";
import type { ReactNode } from "react";

import { RouteLink } from "./route-link";

type ArrowRowProps = {
  /** An institution's mark, or a short code (a day of the month) on a raised tile. */
  lead: { org: string } | { code: string | number };
  eyebrow?: ReactNode;
  title: ReactNode;
  status?: { label: string; tone: BadgeTone };
  meta?: ReactNode;
  valueLabel?: ReactNode;
  value?: ReactNode;
  route: string;
};

function Lead({ lead }: Pick<ArrowRowProps, "lead">) {
  if ("org" in lead) return <OrgAvatar name={lead.org} size="xl" />;
  return (
    <span className="grid size-11 shrink-0 place-items-center rounded-md bg-card text-sm font-semibold text-foreground tabular shadow-raised">
      {lead.code}
    </span>
  );
}

/** List row that opens a page, with a trailing arrow that fills on hover. */
export function ArrowRow({
  lead,
  eyebrow,
  title,
  status,
  meta,
  valueLabel,
  value,
  route,
}: ArrowRowProps) {
  return (
    <li className="border-b border-border/70 last:border-b-0">
      <RouteLink
        route={route}
        className="group flex w-full items-center gap-3.5 px-3 py-3 text-left text-sm outline-none hover:bg-subtle/70 focus-visible:ring-2 focus-visible:ring-ring"
      >
        <Lead lead={lead} />
        <span className="min-w-0 flex-1">
          {eyebrow && (
            <span className="block truncate text-xs text-faint-foreground">
              <Facts>{eyebrow}</Facts>
            </span>
          )}
          <span className="block truncate font-medium">{title}</span>
          {status && (
            <span className="block truncate text-muted-foreground">
              <Badge tone={status.tone}>{status.label}</Badge>
            </span>
          )}
          {meta && (
            <span className="block truncate text-muted-foreground">
              <Facts>{meta}</Facts>
            </span>
          )}
        </span>
        {value && (
          <span className="text-right">
            {valueLabel && (
              <span className="block text-xs text-faint-foreground">{valueLabel}</span>
            )}
            <span className="block font-semibold tabular">{value}</span>
          </span>
        )}
        <span className="grid size-8 shrink-0 place-items-center rounded-sm text-faint-foreground transition-colors group-hover:bg-primary group-hover:text-primary-foreground">
          <ArrowRightIcon aria-hidden className="size-4" />
        </span>
      </RouteLink>
    </li>
  );
}
