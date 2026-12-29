import type { PagePath } from "~/lib/page-path";

import type { NavGlyph, NavItem } from "./navigation";

/** One page the command palette offers: its label, its icon and the place (Beranda or a system) it sits in. */
type FeatureMatch = {
  route: PagePath;
  label: string;
  icon: NavGlyph;
  system: string;
  /** The catalogue group gives pages with the same label distinct names in the palette. */
  group?: string;
};

/** A place in the rail with its pages: Beranda, or a system. */
type Place = {
  label: () => string;
  groups: readonly { label?: (() => string) | null; items: readonly NavItem[] }[];
};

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
 * Find pages in navigation order, matching by their title or system. When titles collide, include the group in
 * both display and matching, even if the query narrows the results to just one of those pages.
 */
export function searchFeatures(places: readonly Place[], query: string): FeatureMatch[] {
  const candidates = places.flatMap((place) => {
    const system = place.label();
    return place.groups.flatMap((section) => {
      const group = section.label?.();
      return section.items.map((item) => ({
        route: item.route,
        label: item.label(),
        icon: item.icon,
        system,
        group,
      }));
    });
  });
  const seen = new Set<string>();
  const repeated = new Set<string>();
  for (const { label } of candidates) {
    const key = fold(label);
    if (seen.has(key)) repeated.add(key);
    seen.add(key);
  }
  const matches: FeatureMatch[] = [];
  for (const candidate of candidates) {
    const { label, system } = candidate;
    if (!repeated.has(fold(label))) candidate.group = undefined;
    if (matchesQuery(`${label} ${system} ${candidate.group ?? ""}`, query)) matches.push(candidate);
  }
  return matches;
}
