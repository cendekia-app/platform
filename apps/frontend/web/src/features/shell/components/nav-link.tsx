import { m } from "@cendekia/i18n/messages";
import { Count } from "@cendekia/ui/components/badge";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { Link } from "@tanstack/react-router";

import type { NavItem } from "../model/navigation";
import type { WorkCounts } from "../model/shell-repository";
import { titleCase } from "../model/title-case";

type NavLinkProps = {
  item: Pick<NavItem, "route" | "label" | "icon">;
  /** The work waiting behind the page: a count beside the label, or a dot on the folded rail. */
  count?: WorkCounts[string];
  /** Folded to the rail: the icon alone, named in a tooltip. */
  collapsed?: boolean;
  onNavigate?: () => void;
};

/**
 * One page in the sidebar; the page in view sits on a raised card with its glyph in brand blue. The link goes through
 * the catch-all route, so a built page opens its own route and one not built yet opens the page that says so.
 */
export function NavLink({ item, count, collapsed = false, onNavigate }: NavLinkProps) {
  const Glyph = item.icon;
  const label = titleCase(item.label());
  const waiting = count && count.count > 0 ? count : undefined;
  const waitingText = waiting ? m.shell_waiting({ count: waiting.count }) : "";
  const link = (
    <Link
      to="/$"
      params={{ _splat: item.route.slice(1) }}
      search
      activeOptions={{ exact: true }}
      onClick={onNavigate}
      aria-label={collapsed ? [label, waitingText].filter(Boolean).join(", ") : undefined}
      className={cn(
        "group relative flex shrink-0 items-center rounded-lg text-sm text-muted-foreground transition-colors outline-none hover:bg-canvas-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring aria-[current=page]:bg-card aria-[current=page]:font-medium aria-[current=page]:text-foreground aria-[current=page]:shadow-raised",
        // Parents tap these, so a coarse pointer gets a 44 px target.
        collapsed
          ? "h-9 w-10 justify-center pointer-coarse:size-11"
          : "h-9 w-full gap-2.5 px-2.5 pointer-coarse:h-11",
      )}
    >
      {({ isActive }) => (
        <>
          <Glyph
            aria-hidden
            className={cn(
              "relative size-4.5 shrink-0 transition-colors",
              isActive ? "text-primary" : "text-faint-foreground group-hover:text-muted-foreground",
            )}
          />
          {!collapsed && <span className="relative flex-1 truncate text-left">{label}</span>}
          {!collapsed && waiting && (
            <>
              <Count className="relative" active={isActive} urgent={waiting.urgent} aria-hidden>
                {waiting.count}
              </Count>
              <span className="sr-only">{waitingText}</span>
            </>
          )}
          {collapsed && waiting && (
            <span
              aria-hidden
              className={cn(
                "absolute top-1.5 right-1.5 size-2 rounded-full ring-2 ring-canvas",
                waiting.urgent ? "bg-tone-orange" : "bg-primary",
              )}
            />
          )}
        </>
      )}
    </Link>
  );
  return collapsed ? (
    <Tooltip content={label} side="right">
      {link}
    </Tooltip>
  ) : (
    link
  );
}
