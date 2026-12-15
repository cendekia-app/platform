import { sections } from "./catalogue";
import { isEntitled } from "./entitlements";
import { isReleased } from "./flags";
import { topicModules } from "./home-navigation";
import { type NavigationContext, navigationFor } from "./navigation";

/** Whether a route opens, or which status screen stands in for it (spec 0031 FR-006). */
export type RouteAccess = "open" | "module-not-active" | "forbidden" | "not-found";

/**
 * What the shell shows at `route`. A page the navigation lists opens. Otherwise: no section that offers it is
 * entitled, 403 `module-not-active`; its flow is not released for the unit, 404, so an unfinished page never reveals
 * itself; the person has no lens on it, 403 `forbidden`. A Beranda topic dashboard opens while one of its modules is
 * bought and is 403 `module-not-active` otherwise; any other route outside the catalogue opens.
 */
export function routeAccess(route: string, context: NavigationContext): RouteAccess {
  const topic = topicModules(route);
  if (topic)
    return topic.some((ref) => isEntitled(context.entitlements, ref))
      ? "open"
      : "module-not-active";
  const offers = sections.filter((s) => s.features.some((f) => f.route === route));
  if (offers.length === 0) return "open";
  const listed = navigationFor(context).some((s) =>
    s.groups.some((g) => g.items.some((i) => i.route === route)),
  );
  if (listed) return "open";
  const entitled = offers.filter((s) => isEntitled(context.entitlements, s));
  if (entitled.length === 0) return "module-not-active";
  const released = entitled.some((s) =>
    s.features.some((f) => f.route === route && isReleased(context.flags, f.flag)),
  );
  return released ? "forbidden" : "not-found";
}

/** True when the shell decides whether `route` opens: a catalogue page or a Beranda topic dashboard. */
export const isGatedRoute = (route: string) =>
  sections.some((s) => s.features.some((f) => f.route === route)) ||
  topicModules(route) !== undefined;
