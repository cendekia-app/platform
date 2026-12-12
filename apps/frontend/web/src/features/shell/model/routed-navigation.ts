import type { NavGroup, NavItem, NavSystem } from "./navigation";

/** A navigation item whose page is in the router, so its route is one the router accepts. */
export type RoutedNavItem<R extends string> = Omit<NavItem, "route"> & { route: R };
type RoutedNavGroup<R extends string> = Omit<NavGroup, "items"> & {
  items: RoutedNavItem<R>[];
};
export type RoutedNavSystem<R extends string> = Omit<NavSystem, "groups"> & {
  groups: RoutedNavGroup<R>[];
};

/**
 * The navigation without the pages the router has no route for yet, so the shell never links to the 404 screen. A
 * group or system left empty drops out too. `routes` comes from the generated route tree.
 */
export function keepRouted<R extends string>(
  navigation: readonly NavSystem[],
  routes: ReadonlySet<R>,
): RoutedNavSystem<R>[] {
  const routed = (item: NavItem): item is RoutedNavItem<R> =>
    (routes as ReadonlySet<string>).has(item.route);
  return navigation.flatMap((system) => {
    const groups = system.groups.flatMap((group) => {
      const items = group.items.filter(routed);
      return items.length > 0 ? [{ ...group, items }] : [];
    });
    return groups.length > 0 ? [{ ...system, groups }] : [];
  });
}

/** The system whose sidebar lists `route`, if any. */
export function systemOf<R extends string>(
  navigation: readonly RoutedNavSystem<R>[],
  route: string,
): RoutedNavSystem<R> | undefined {
  return navigation.find((s) => s.groups.some((g) => g.items.some((i) => i.route === route)));
}
