import type { Icon } from "@phosphor-icons/react";

import type { RoutedNavSystem } from "./routed-navigation";

/** One page the command palette offers: its label, its icon and the system it sits in. */
export type FeatureMatch<R extends string> = {
  route: R;
  label: string;
  icon: Icon;
  system: string;
};

const fold = (text: string) =>
  text.normalize("NFD").replace(/\p{M}/gu, "").toLocaleLowerCase("id-ID").trim();

/**
 * The pages a person may open whose label or system holds every word of `query`, case and accents ignored, in
 * navigation order. An empty query lists every page.
 */
export function searchFeatures<R extends string>(
  navigation: readonly RoutedNavSystem<R>[],
  query: string,
): FeatureMatch<R>[] {
  const words = fold(query).split(/\s+/).filter(Boolean);
  return navigation
    .flatMap((system) =>
      system.groups.flatMap((group) =>
        group.items.map((item) => ({
          route: item.route,
          label: item.label(),
          icon: item.icon,
          system: system.label(),
        })),
      ),
    )
    .filter((match) => {
      const text = fold(`${match.label} ${match.system}`);
      return words.every((word) => text.includes(word));
    });
}
