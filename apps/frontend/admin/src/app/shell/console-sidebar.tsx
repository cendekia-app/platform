import { m } from "@cendekia/i18n/messages";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { Link, useRouterState } from "@tanstack/react-router";

import { entryOf, navigation } from "../navigation";
import { AccountMenu } from "./account-menu";

type SidebarProps = { collapsed?: boolean; onNavigate?: () => void; className?: string };

/** The console's menu, drawn like the school app's: flat on the canvas, the open page raised on a white pill. */
export function ConsoleSidebar({ collapsed = false, onNavigate, className }: SidebarProps) {
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const current = entryOf(pathname)?.item.path;
  return (
    <aside
      className={cn(
        "flex h-full shrink-0 flex-col pb-3",
        collapsed ? "w-rail" : "w-sidebar-narrow",
        className,
      )}
    >
      <div
        className={cn("flex h-header shrink-0 items-center gap-3", collapsed ? "px-4.5" : "px-5")}
      >
        <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-primary-layered text-primary-foreground shadow-primary">
          <BrandMark className="h-4.5" />
        </span>
        {!collapsed && (
          <span className="grid min-w-0">
            <span className="truncate text-base font-semibold tracking-snug">Cendekia</span>
            <span className="truncate text-xs text-faint-foreground">{m.console_title()}</span>
          </span>
        )}
      </div>
      <nav
        aria-label={m.console_title()}
        className="scrollbar-none flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-3 pt-2 pb-2"
      >
        {navigation.map((group) => (
          <section key={group.label()} aria-label={group.label()} className="flex flex-col">
            {!collapsed && group.items.length > 1 && (
              <h2 className="mb-0.5 flex h-6 items-center px-2.5 text-xs font-medium text-faint-foreground">
                {group.label()}
              </h2>
            )}
            <ul className={cn("flex flex-col gap-0.5", collapsed && "items-center")}>
              {group.items.map((item) => (
                <li key={item.path} className={cn(!collapsed && "w-full")}>
                  <NavItem
                    item={item}
                    active={item.path === current}
                    collapsed={collapsed}
                    onNavigate={onNavigate}
                  />
                </li>
              ))}
            </ul>
          </section>
        ))}
      </nav>
      <AccountMenu collapsed={collapsed} />
      <p className={cn("px-5 pt-2 text-xs text-faint-foreground", collapsed && "sr-only")}>
        {m.app_version({ version: import.meta.env.VITE_APP_VERSION })}
      </p>
    </aside>
  );
}

type Item = (typeof navigation)[number]["items"][number];

function NavItem({
  item,
  active,
  collapsed,
  onNavigate,
}: {
  item: Item;
  active: boolean;
  collapsed: boolean;
  onNavigate?: () => void;
}) {
  const Glyph = item.icon;
  const link = (
    <Link
      to={item.path}
      onClick={onNavigate}
      aria-current={active ? "page" : undefined}
      aria-label={collapsed ? item.label() : undefined}
      className={cn(
        "group flex shrink-0 items-center rounded-lg text-sm text-muted-foreground transition-colors outline-none hover:bg-canvas-hover hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring",
        active && "bg-card font-medium text-foreground shadow-raised hover:bg-card",
        collapsed
          ? "h-9 w-10 justify-center pointer-coarse:size-11"
          : "h-9 w-full gap-2.5 px-2.5 pointer-coarse:h-11",
      )}
    >
      <Glyph
        aria-hidden
        className={cn(
          "size-4.5 shrink-0 transition-colors",
          active ? "text-primary" : "text-faint-foreground group-hover:text-muted-foreground",
        )}
      />
      {!collapsed && <span className="flex-1 truncate">{item.label()}</span>}
    </Link>
  );
  return collapsed ? (
    <Tooltip content={item.label()} side="right">
      {link}
    </Tooltip>
  ) : (
    link
  );
}
