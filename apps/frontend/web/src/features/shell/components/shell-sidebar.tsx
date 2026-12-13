import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { SquaresFourIcon } from "@phosphor-icons/react";
import { useNavigate } from "@tanstack/react-router";

import { useCurrentRoute } from "../hooks/use-current-route";
import { type ShellRoute, useShell } from "../hooks/use-shell";
import type { RoutedNavItem } from "../model/routed-navigation";
import { systemOf } from "../model/routed-navigation";
import { PlanCard } from "./plan-card";
import { type PanelGroup, SystemPanel } from "./system-panel";
import { type RailKey, SystemRail } from "./system-rail";
import { UserMenu } from "./user-menu";

type ShellSidebarProps = {
  className?: string;
  /** Folded to the rail; only the wide-screen sidebar folds, never the sheet. */
  collapsed?: boolean;
  /** Called when the person follows a page link or picks a system, so the mobile sheet can close. */
  onNavigate?: () => void;
};

/** Beranda's page: the dashboard, the one shared page with a route so far. */
const dashboard: RoutedNavItem<ShellRoute> = {
  route: "/",
  label: m.shell_dashboard,
  icon: SquaresFourIcon,
  lenses: [],
};
const homeGroups: readonly PanelGroup[] = [{ id: "home", label: null, items: [dashboard] }];

/**
 * Sidebar on the tray, in three parts that never move: the system rail, the chosen system's panel and the person at
 * the bottom, with the foundation's trial above them. Beranda holds the dashboard, so a system panel opens straight
 * on its modules. Picking a system opens its first page, as in the prototype; the rail follows the page in view.
 */
export function ShellSidebar({ className, collapsed = false, onNavigate }: ShellSidebarProps) {
  const { navigation, locked } = useShell();
  const route = useCurrentRoute();
  const navigate = useNavigate();
  const systems = navigation ?? [];
  const system = systemOf(systems, route);
  const selected: RailKey = system?.key ?? "home";
  const groups: readonly PanelGroup[] = system?.groups ?? homeGroups;
  const pages = groups.flatMap((g) => g.items);

  const select = (key: RailKey) => {
    const first =
      key === "home" ? dashboard : systems.find((s) => s.key === key)?.groups[0]?.items[0];
    if (!first) return;
    onNavigate?.();
    void navigate({ to: first.route, search: true });
  };

  return (
    <aside
      className={cn(
        "flex h-full shrink-0 flex-col pb-3 transition-all duration-300 ease-out-quint",
        collapsed ? "w-rail" : "w-sidebar",
        className,
      )}
    >
      <div className="flex min-h-0 flex-1">
        <SystemRail
          systems={systems}
          locked={locked}
          selected={selected}
          onSelect={select}
          collapsed={collapsed}
          pages={pages}
          onNavigate={onNavigate}
        />
        {!collapsed && (
          <SystemPanel
            title={system?.label() ?? m.nav_home()}
            groups={groups}
            onNavigate={onNavigate}
          />
        )}
      </div>
      <div className={cn("flex flex-col gap-2 pt-2", collapsed ? "items-center" : "px-3")}>
        {!collapsed && <PlanCard />}
        <UserMenu collapsed={collapsed} />
      </div>
    </aside>
  );
}
