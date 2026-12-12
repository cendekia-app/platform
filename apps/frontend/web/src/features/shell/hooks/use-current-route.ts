import { useRouterState } from "@tanstack/react-router";

/**
 * The path of the route the router matched, as the route tree spells it. The router matches a URL whatever its case,
 * so `/Finance/Savings` opens the savings route; the shell looks pages up by this path and not by the URL, so every
 * spelling gets the same access check and the same place in the navigation.
 */
export function useCurrentRoute(): string {
  return useRouterState({ select: (s) => s.matches.at(-1)?.fullPath ?? s.location.pathname });
}
