import { useLocation, useRouter, useRouterState } from "@tanstack/react-router";
import { useCallback, useEffect, useState } from "react";

import { routeOfPath } from "../model/page-label";
import { isGatedRoute, routeAccess } from "../model/route-access";
import type { WorkspaceUnit } from "../model/shell-repository";
import { nextIntent, type SwitchContext, type SwitchIntent } from "../model/workspace-switch";

type WorkspaceSwitchOptions = {
  unit: string | null;
  units: readonly WorkspaceUnit[] | undefined;
  context: SwitchContext & { isError: boolean };
  pushUnit: (unit: string | null, options: { history: "push" }) => Promise<unknown>;
};

/** Reuse the shell's per-unit read; only an explicit switch away from an open route may fall back to Beranda. */
export function useWorkspaceSwitch({ unit, units, context, pushUnit }: WorkspaceSwitchOptions) {
  const router = useRouter();
  const { pathname, searchStr } = useLocation();
  const route = routeOfPath(pathname);
  const resolvedPath = useRouterState({ select: (state) => state.resolvedLocation?.pathname });
  const [saved, setIntent] = useState<SwitchIntent | null>(null);
  const arrived = unit === saved?.unit && new URLSearchParams(searchStr).get("unit") === unit;
  const intent = nextIntent(saved, route, arrived, { unit, units, context });
  // Settle before rendering children so neither an old page nor a status screen flickers in.
  if (intent !== saved) setIntent(intent);
  const focusBeranda = intent?.phase === "home" && route === "/" && resolvedPath === "/";
  const finishBeranda = useCallback(() => setIntent(null), [setIntent]);

  useEffect(
    () =>
      router.history.subscribe(({ action }) => {
        if (action.type === "BACK" || action.type === "FORWARD" || action.type === "GO")
          setIntent(null);
      }),
    [router.history],
  );

  useEffect(() => {
    if (intent?.phase !== "home" || intent.route !== route || !arrived) return;
    // Replace the entry just pushed by the switcher, not the old unit's page. Page-specific URL state ends here.
    void router.navigate({ to: "/", search: { unit: intent.unit }, hash: "", replace: true });
  }, [arrived, intent, route, router]);

  const checking = intent?.phase === "check";
  const switchTo = useCallback(
    async (next: string | null) => {
      if (next === unit) return;
      const wasOpen =
        isGatedRoute(route) &&
        context.isSuccess &&
        context.data &&
        routeAccess(route, context.data) === "open";
      // Keep the same origin during A → B → C while B is still loading. Direct URLs never create an intent.
      if (next && units?.some((entry) => entry.id === next) && (wasOpen || checking))
        setIntent({ route, unit: next, phase: "check" });
      else setIntent(null);
      await pushUnit(next, { history: "push" });
    },
    [checking, context.data, context.isSuccess, pushUnit, route, setIntent, unit, units],
  );

  // The address changes before the router has committed Beranda. Hold the old page through that transition.
  const switchRouteState =
    !intent || focusBeranda ? null : arrived && context.isError ? "error" : "loading";
  return { switchTo, switchRouteState, focusBeranda, finishBeranda } as const;
}
