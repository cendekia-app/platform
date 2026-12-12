import { m } from "@cendekia/i18n/messages";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { GraduationCapIcon, HouseIcon, type Icon } from "@phosphor-icons/react";
import { Link } from "@tanstack/react-router";

import type { ShellRoute } from "../hooks/use-shell";
import type { SystemKey } from "../model/catalogue";
import type { RoutedNavSystem } from "../model/routed-navigation";

type SystemRailProps = {
  systems: readonly RoutedNavSystem<ShellRoute>[];
  selected: SystemKey | undefined;
  onSelect: (key: SystemKey) => void;
  /** Called when the person follows the Beranda link, so the mobile sheet can close; picking a system keeps it open. */
  onNavigate?: () => void;
};

const tile =
  "group relative grid size-9 shrink-0 place-items-center rounded-md outline-none transition-control hover:bg-canvas-hover focus-visible:outline-2 focus-visible:outline-ring";
const activeTile = "bg-card shadow-raised hover:bg-card";

/**
 * One icon per system, named in a tooltip and as the sidebar title: Beranda, the master data, the school's modules,
 * then administration at the bottom. The system in view sits on a raised tile with a short blue mark.
 */
export function SystemRail({ systems, selected, onSelect, onNavigate }: SystemRailProps) {
  const zone = (z: RoutedNavSystem<ShellRoute>["zone"]) => systems.filter((s) => s.zone === z);
  const button = (system: RoutedNavSystem<ShellRoute>) => (
    <RailButton
      key={system.key}
      label={system.label()}
      icon={system.icon}
      active={system.key === selected}
      onClick={() => onSelect(system.key)}
    />
  );
  const rule = <span className="my-2 h-px w-6 shrink-0 bg-border" aria-hidden />;
  const modules = zone("modules");
  const admin = zone("admin");

  return (
    <div className="flex w-16 shrink-0 flex-col items-center">
      <div className="flex h-header shrink-0 items-center text-primary">
        <GraduationCapIcon weight="fill" className="size-7" aria-hidden />
        <span className="sr-only">{m.app_name()}</span>
      </div>
      <nav
        aria-label={m.shell_systems()}
        className="flex min-h-0 w-full flex-1 flex-col items-center gap-0.5 overflow-y-auto pb-2"
      >
        <Tooltip content={m.nav_home()} side="right">
          <Link
            to="/"
            search
            onClick={onNavigate}
            aria-label={m.nav_home()}
            className={cn(tile, "aria-[current=page]:bg-card aria-[current=page]:shadow-raised")}
          >
            {({ isActive }) => <RailGlyph icon={HouseIcon} active={isActive} />}
          </Link>
        </Tooltip>
        {zone("core").map(button)}
        {modules.length > 0 && rule}
        {modules.map(button)}
        {admin.length > 0 && <span className="mt-auto" aria-hidden />}
        {admin.length > 0 && rule}
        {admin.map(button)}
      </nav>
    </div>
  );
}

function RailButton(props: { label: string; icon: Icon; active: boolean; onClick: () => void }) {
  return (
    <Tooltip content={props.label} side="right">
      <button
        type="button"
        aria-label={props.label}
        aria-current={props.active ? "true" : undefined}
        onClick={props.onClick}
        className={cn(tile, props.active && activeTile)}
      >
        <RailGlyph icon={props.icon} active={props.active} />
      </button>
    </Tooltip>
  );
}

/** The system's glyph: duotone in brand blue with a short mark on the left when active, so it reads in grayscale. */
function RailGlyph({ icon: Glyph, active }: { icon: Icon; active: boolean }) {
  return (
    <>
      {active && (
        <span className="absolute top-2 -left-3.5 h-5 w-1 rounded-r-full bg-primary" aria-hidden />
      )}
      <Glyph
        aria-hidden
        weight={active ? "duotone" : "regular"}
        className={cn(
          "size-5 transition-control",
          active ? "text-primary" : "text-faint-foreground group-hover:text-muted-foreground",
        )}
      />
    </>
  );
}
