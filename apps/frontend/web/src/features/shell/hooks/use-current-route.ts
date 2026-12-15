import { useRouterState } from "@tanstack/react-router";

import { routeOfPath } from "../model/page-label";

/**
 * The path of the page in view, as the menu spells it. The router matches a URL whatever its case, so
 * `/Finance/Savings` opens the savings route; the shell looks pages up by the matched route, or for a page that is not
 * built yet (the catch-all route) by the address in menu spelling, so every spelling gets the same access check and the
 * same place in the navigation.
 */
export function useCurrentRoute(): string {
  return useRouterState({
    select: (s) => {
      const matched = s.matches.at(-1)?.fullPath;
      return matched && !matched.endsWith("$") ? matched : routeOfPath(s.location.pathname);
    },
  });
}
