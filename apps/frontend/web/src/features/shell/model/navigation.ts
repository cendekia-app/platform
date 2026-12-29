import type { ComponentType } from "react";

import type { PagePath } from "~/lib/page-path";

import { accountGroup } from "./account-navigation";
import {
  groupLabel,
  groupOrder,
  itemOrder,
  type Lens,
  lensOrder,
  sections,
  type System,
  systems,
  type SystemKey,
} from "./catalogue";
import { isEntitled, type UnitEntitlement } from "./entitlements";
import { isReleased, type UnitFlag } from "./flags";
import { type Access, lensesFor } from "./lenses";

/** Everything the navigation is read from: `listUnitEntitlements`, `listUnitFlags` and `getMyAccess`. */
export type NavigationContext = {
  entitlements: readonly UnitEntitlement[];
  flags: readonly UnitFlag[];
  access: Access;
  /** True in the office of a foundation and in the view of the whole foundation, not in a school. */
  office?: boolean;
};

/** A page's glyph: a catalogue page's Phosphor icon, or the Heroicons outline glyph of a Beranda page. */
export type NavGlyph = ComponentType<{ className?: string; "aria-hidden"?: boolean }>;

export type NavItem = { route: PagePath; label: () => string; icon: NavGlyph; lenses: Lens[] };
export type NavGroup = { id: string; label: () => string; items: NavItem[] };
export type NavSystem = System & { groups: NavGroup[] };

const rank = (order: readonly string[] | undefined, value: string) => {
  const i = order?.indexOf(value) ?? -1;
  return i < 0 ? Number.MAX_SAFE_INTEGER : i;
};

/** The group a page belongs to, made with its first page. */
function groupOf(
  groups: Map<SystemKey, NavGroup[]>,
  section: (typeof sections)[number],
  feature: (typeof sections)[number]["features"][number],
): NavGroup {
  const system = feature.place?.system ?? section.system;
  const id = feature.place?.group ?? section.id;
  const list = groups.get(system) ?? [];
  groups.set(system, list);
  let group = list.find((g) => g.id === id);
  if (!group) {
    group = {
      id,
      label: feature.place ? groupLabel[feature.place.group] : section.label,
      items: [],
    };
    list.push(group);
  }
  return group;
}

/**
 * The rail and sidebars a person sees: only features of entitled modules, released flows and pages the person has a
 * lens on. A system with nothing left drops out of the rail, except Pengaturan: everyone's own account opens it, so
 * every role keeps its settings in that one place. A page two sections share is listed once, in the first section that
 * offers it, with the lenses of both.
 */
export function navigationFor(context: NavigationContext): NavSystem[] {
  const groups = new Map<SystemKey, NavGroup[]>();
  const placed = new Map<string, NavItem>();

  for (const section of sections) {
    if (!isEntitled(context.entitlements, section)) continue;
    for (const feature of section.features) {
      if (!isReleased(context.flags, feature.flag)) continue;
      if (feature.office && !context.office) continue;
      const lenses = lensesFor(feature, context.access);
      if (lenses.length === 0) continue;

      const shared = placed.get(feature.route);
      if (shared) {
        shared.lenses = lensOrder.filter((l) => shared.lenses.includes(l) || lenses.includes(l));
        continue;
      }
      const item: NavItem = {
        route: feature.route,
        label: feature.label,
        icon: feature.icon,
        lenses,
      };
      placed.set(feature.route, item);

      groupOf(groups, section, feature).items.push(item);
    }
  }

  const settings = groups.get("settings") ?? [];
  groups.set("settings", settings);

  return systems.flatMap((system) => {
    const list = groups.get(system.key);
    if (!list) return [];
    const byGroup = groupOrder[system.key];
    const byItem = itemOrder[system.key];
    list.sort((a, b) => rank(byGroup, a.id) - rank(byGroup, b.id));
    for (const group of list)
      group.items.sort((a, b) => rank(byItem, a.route) - rank(byItem, b.route));
    if (system.key === "settings") list.unshift(accountGroup());
    return [{ ...system, groups: list }];
  });
}

/** The system whose sidebar lists `route`, if any. */
export function systemOf(navigation: readonly NavSystem[], route: string): NavSystem | undefined {
  return navigation.find((s) => s.groups.some((g) => g.items.some((i) => i.route === route)));
}
