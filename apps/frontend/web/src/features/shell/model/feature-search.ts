import type { NavGlyph, NavItem } from "./navigation";

/** One page the command palette offers: its label, its icon and the place (Beranda or a system) it sits in. */
type FeatureMatch = {
  route: string;
  label: string;
  icon: NavGlyph;
  system: string;
};

/** A place in the rail with its pages: Beranda, or a system. */
type Place = { label: () => string; groups: readonly { items: readonly NavItem[] }[] };

const fold = (text: string) =>
  text.normalize("NFD").replace(/\p{M}/gu, "").toLocaleLowerCase("id-ID").trim();

/** Whether `text` holds every word of `query`, case and accents ignored; an empty query matches everything. */
export function matchesQuery(text: string, query: string): boolean {
  const folded = fold(text);
  return fold(query)
    .split(/\s+/)
    .filter(Boolean)
    .every((word) => folded.includes(word));
}

/**
 * The pages a person may open whose label or system holds every word of `query`, case and accents ignored, in
 * navigation order. An empty query lists every page.
 */
export function searchFeatures(places: readonly Place[], query: string): FeatureMatch[] {
  return places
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
    .filter((match) => matchesQuery(`${match.label} ${match.system}`, query));
}
