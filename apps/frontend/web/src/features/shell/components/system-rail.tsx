import { m } from "@cendekia/i18n/messages";
import { BrandMark } from "@cendekia/ui/components/brand-mark";
import { Tooltip } from "@cendekia/ui/components/tooltip";
import { cn } from "@cendekia/ui/lib/utils";
import { HouseIcon, type Icon } from "@phosphor-icons/react";
import type { ReactNode } from "react";

import { useShell } from "../hooks/use-shell";
import { type SystemKey, systems as catalogue } from "../model/catalogue";
import type { LockedSystem } from "../model/locked-systems";
import type { NavItem, NavSystem } from "../model/navigation";
import { titleCase } from "../model/title-case";
import { LockedSystemButton } from "./locked-system-button";
import { NavLink } from "./nav-link";

/** The rail's own first entry: Beranda, which holds the dashboard; every other entry is a catalogue system. */
export type RailKey = SystemKey | "home";

type SystemRailProps = {
  systems: readonly NavSystem[];
  locked: readonly LockedSystem[];
  selected: RailKey;
  currentRoute: string;
  onSelect: (key: RailKey) => void;
  /** Folded to the rail: the systems the person may open, then the chosen system's pages as icons. */
  collapsed: boolean;
  pages: readonly NavItem[];
  onNavigate?: () => void;
};

type Zone = NavSystem["zone"];

/**
 * The system rail: one icon per system, no labels; the name shows in a tooltip and as the panel title, so the eye
 * reads the icon column as a list of places, never as a second menu. Order: Beranda, master data, the school's
 * systems, then administration pinned to the bottom. Systems the person cannot open stay in it with a lock, after
 * the open ones of their zone, so people see the whole platform. Folded, the chosen system's pages follow as icons.
 */
export function SystemRail({
  systems,
  locked,
  selected,
  currentRoute,
  onSelect,
  collapsed,
  pages,
  onNavigate,
}: SystemRailProps) {
  const { counts } = useShell();
  const block = (key: RailKey, label: string, icon: Icon) => (
    <SystemButton
      key={key}
      label={label}
      icon={icon}
      active={key === selected}
      onSelect={() => onSelect(key)}
    />
  );
  const home = block("home", m.nav_home(), HouseIcon);
  const open = (zone: Zone) =>
    systems.filter((s) => s.zone === zone).map((s) => block(s.key, titleCase(s.label()), s.icon));
  // Open systems first, in catalogue order, then the locked ones, so what the person can use sits at the top.
  const lockedIn = (zone: Zone) =>
    catalogue
      .filter((s) => s.zone === zone)
      .flatMap((s) => locked.filter((l) => l.key === s.key))
      .map((l) => <LockedSystemButton key={l.key} lock={l} />);
  const zone = (z: Zone): ReactNode[] => [...open(z), ...lockedIn(z)];
  const rule = <span className="my-2 h-px w-6 shrink-0 bg-border" aria-hidden />;

  if (collapsed)
    return (
      <div className="flex min-h-0 w-full shrink-0 flex-col items-center pb-2">
        <div className="flex h-header shrink-0 items-center text-primary">
          <BrandMark className="h-6" />
        </div>
        <div className="scrollbar-none flex min-h-0 flex-col items-center gap-1 overflow-y-auto">
          <nav aria-label={m.shell_systems()} className="flex flex-col items-center gap-1">
            {home}
            {(["core", "modules", "admin"] as const).flatMap(open)}
          </nav>
          {rule}
          {pages.map((item) => (
            <NavLink
              key={item.route}
              item={item}
              active={item.route === currentRoute}
              count={counts[item.route]}
              collapsed
              onNavigate={onNavigate}
            />
          ))}
        </div>
      </div>
    );

  const modules = zone("modules");
  const admin = zone("admin");
  return (
    <div className="flex min-h-0 w-16 shrink-0 flex-col items-center pb-2">
      <div className="flex h-header shrink-0 items-center text-primary">
        <BrandMark className="h-6" />
      </div>
      <nav
        aria-label={m.shell_systems()}
        className="scrollbar-none flex min-h-0 w-full flex-1 flex-col items-center gap-0.5 overflow-y-auto"
      >
        {home}
        {zone("core")}
        {modules.length > 0 && rule}
        {modules}
        {admin.length > 0 && <span className="mt-auto" aria-hidden />}
        {admin.length > 0 && rule}
        {admin}
      </nav>
    </div>
  );
}

function SystemButton(props: { label: string; icon: Icon; active: boolean; onSelect: () => void }) {
  const { label, icon: Glyph, active, onSelect } = props;
  return (
    <Tooltip content={label} side="right">
      <button
        type="button"
        onClick={onSelect}
        aria-label={label}
        aria-current={active ? "true" : undefined}
        className={cn(
          "group relative grid size-9 shrink-0 place-items-center rounded-lg transition-colors duration-200 outline-none focus-visible:ring-2 focus-visible:ring-ring pointer-coarse:size-11",
          active ? "bg-card shadow-raised" : "hover:bg-canvas-hover",
        )}
      >
        {active && (
          <span
            className="absolute top-1/2 -left-3 h-5 w-1 -translate-y-1/2 rounded-r-full bg-primary"
            aria-hidden
          />
        )}
        <Glyph
          aria-hidden
          weight={active ? "duotone" : "regular"}
          className={cn(
            "relative size-5 transition-colors",
            active ? "text-primary" : "text-faint-foreground group-hover:text-muted-foreground",
          )}
        />
      </button>
    </Tooltip>
  );
}
