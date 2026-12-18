import type { NavigationContext } from "./navigation";
import { routeAccess } from "./route-access";
import type { WorkspaceUnit } from "./shell-repository";

export type SwitchIntent = { route: string; unit: string; phase: "check" | "home" };

export type SwitchContext = {
  data: NavigationContext | undefined;
  fetchStatus: "fetching" | "paused" | "idle";
  isSuccess: boolean;
};

type Destination = {
  unit: string | null;
  units: readonly WorkspaceUnit[] | undefined;
  context: SwitchContext;
};

/** Advance an explicit switch only after its destination has settled; keep a fallback until the shell finishes it. */
export function nextIntent(
  intent: SwitchIntent | null,
  route: string,
  destinationReady: boolean,
  { unit, units, context }: Destination,
): SwitchIntent | null {
  if (!intent || !units?.some((entry) => entry.id === intent.unit)) return null;
  if (intent.phase === "home")
    return intent.route === route || (route === "/" && unit === intent.unit) ? intent : null;
  if (intent.route !== route) return null;
  if (!destinationReady || !context.isSuccess || context.fetchStatus !== "idle" || !context.data)
    return intent;
  return routeAccess(route, context.data) === "open" ? null : { ...intent, phase: "home" };
}
