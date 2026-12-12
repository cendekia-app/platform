import { cn } from "@cendekia/ui/lib/utils";
import { useState } from "react";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import type { SystemKey } from "../model/catalogue";
import { systemOf } from "../model/routed-navigation";
import { SystemPanel } from "./system-panel";
import { SystemRail } from "./system-rail";
import { UserMenu } from "./user-menu";

type ShellSidebarProps = {
  className?: string;
  /** Called when the person follows a page link, so the mobile sheet can close. */
  onNavigate?: () => void;
};

/**
 * The rail of systems, the chosen system's pages beside it and the person at the bottom. The sidebar shows the
 * system of the page in view until the person picks another in the rail.
 */
export function ShellSidebar({ className, onNavigate }: ShellSidebarProps) {
  const { navigation } = useShell();
  const route = useCurrentRoute();
  const [picked, setPicked] = useState<{ key: SystemKey; on: string }>();
  const systems = navigation ?? [];
  // The rail marks a system only when it holds the page in view or the person picked it; on Beranda the sidebar
  // still opens the first system, one click from its pages.
  const active =
    systems.find((s) => picked?.on === route && s.key === picked.key) ?? systemOf(systems, route);
  const shown = active ?? systems[0];

  return (
    <aside className={cn("flex h-full w-sidebar shrink-0 flex-col pb-3", className)}>
      <div className="flex min-h-0 flex-1">
        <SystemRail
          systems={systems}
          selected={active?.key}
          onSelect={(key) => setPicked({ key, on: route })}
          onNavigate={onNavigate}
        />
        <SystemPanel system={shown} onNavigate={onNavigate} />
      </div>
      <div className="px-3 pt-2">
        <UserMenu />
      </div>
    </aside>
  );
}
