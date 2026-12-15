import { m } from "@cendekia/i18n/messages";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import type { ReactNode } from "react";

import { ErrorState } from "~/components/states/error-state";
import { ForbiddenScreen } from "~/components/states/forbidden-screen";
import { NotFoundScreen } from "~/components/states/not-found-screen";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import { isGatedRoute, routeAccess } from "../model/route-access";

/**
 * Renders the page only when the unit and the person may open it, and the status screen otherwise (spec 0031
 * FR-006). A catalogue page or a Beranda topic dashboard waits for the navigation, so it never shows for a frame before a refusal.
 */
export function RouteGate({ children }: { children: ReactNode }) {
  const { context, failed, retry, switchRouteState } = useShell();
  const route = useCurrentRoute();

  if (!isGatedRoute(route)) return children;
  if (switchRouteState === "error" || (!switchRouteState && !context && failed))
    return <ErrorState onRetry={retry} />;
  if (switchRouteState === "loading" || !context) {
    return (
      <SkeletonGroup label={m.shell_nav_loading()} className="flex flex-col gap-4">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </SkeletonGroup>
    );
  }
  const access = routeAccess(route, context);
  if (access === "module-not-active") return <ForbiddenScreen reason="module-not-active" />;
  if (access === "forbidden") return <ForbiddenScreen reason="forbidden" />;
  if (access === "not-found") return <NotFoundScreen />;
  return children;
}
