import { m } from "@cendekia/i18n/messages";
import { cn } from "@cendekia/ui/lib/utils";
import { useNavigate } from "@tanstack/react-router";

import { AppVersion } from "~/components/app-version";
import { usePageDestination } from "~/hooks";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import { systemOf } from "../model/navigation";
import { PlanCard } from "./plan-card";
import { SystemPanel } from "./system-panel";
import { type RailKey, SystemRail } from "./system-rail";
import { UserMenu } from "./user-menu";

type ShellSidebarProps = {
  className?: string;
  desktop?: boolean;
  /** Folded to the rail; only the wide-screen sidebar folds, never the sheet. */
  collapsed?: boolean;
  /** Called when the person follows a page link or picks a system, so the mobile sheet can close. */
  onNavigate?: () => void;
};

/**
 * Sidebar on the tray, in three parts that never move: the system rail, the chosen system's panel and the person at
 * the bottom, with the foundation's trial above them. Beranda holds the dashboards and the shared pages, so a system
 * panel opens straight on its modules. Picking a system opens its first page, as in the prototype; the rail follows the page in view.
 */
export function ShellSidebar({
  className,
  collapsed = false,
  desktop,
  onNavigate,
}: ShellSidebarProps) {
  const { navigation, home, locked } = useShell();
  const route = useCurrentRoute();
  const navigate = useNavigate();
  const destination = usePageDestination();
  const systems = navigation ?? [];
  const system = systemOf(systems, route);
  const selected: RailKey = system?.key ?? "home";
  const groups = system?.groups ?? home;
  const pages = groups.flatMap((g) => g.items);

  const select = (key: RailKey) => {
    const sections = key === "home" ? home : systems.find((s) => s.key === key)?.groups;
    const first = sections?.[0]?.items[0];
    if (!first) return;
    onNavigate?.();
    void navigate(destination(first.route));
  };

  return (
    <aside
      data-desktop-sidebar={desktop ? "" : undefined}
      className={cn(
        "flex h-full shrink-0 flex-col pb-3",
        desktop && (collapsed ? "w-rail" : "w-sidebar"),
        className,
      )}
    >
      <div className="flex min-h-0 flex-1">
        <SystemRail
          systems={systems}
          locked={locked}
          selected={selected}
          currentRoute={route}
          onSelect={select}
          collapsed={collapsed}
          pages={pages}
          onNavigate={onNavigate}
        />
        {!collapsed && (
          <SystemPanel
            title={system?.label() ?? m.nav_home()}
            groups={groups}
            currentRoute={route}
            onNavigate={onNavigate}
          />
        )}
      </div>
      <SidebarFoot collapsed={collapsed} desktop={desktop} onNavigate={onNavigate} />
    </aside>
  );
}

function SidebarFoot({
  collapsed,
  desktop,
  onNavigate,
}: Pick<ShellSidebarProps, "collapsed" | "desktop" | "onNavigate">) {
  return (
    <div className={cn("flex flex-col gap-2 pt-2", collapsed ? "items-center" : "px-3")}>
      {!collapsed && <PlanCard />}
      <UserMenu collapsed={collapsed} desktop={desktop} onNavigate={onNavigate} />
      <AppVersion className={collapsed ? "sr-only" : "px-2 pb-1"} />
    </div>
  );
}
