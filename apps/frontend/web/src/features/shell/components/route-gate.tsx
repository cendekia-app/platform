import { m } from "@cendekia/i18n/messages";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useEffect, type ReactNode } from "react";

import { ErrorState } from "~/components/states/error-state";
import { ForbiddenScreen } from "~/components/states/forbidden-screen";
import { NotFoundScreen } from "~/components/states/not-found-screen";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import { tabLabel } from "../model/page-label";
import { isGatedRoute, routeAccess } from "../model/route-access";
import { titleCase } from "../model/title-case";

const productTitle = "Cendekia";

function documentTitleFor(
  route: string,
  access: string,
  homeLabel: (() => string) | undefined,
  homeReady: boolean,
): string {
  const label = access === "open" && homeReady ? tabLabel(route, homeLabel) : undefined;
  return label ? `${titleCase(label)} | ${productTitle}` : productTitle;
}

function resolveAccess(
  route: string,
  context: Parameters<typeof routeAccess>[1] | undefined,
  isPendingSwitch: boolean,
) {
  if (!isGatedRoute(route)) return "open";
  if (isPendingSwitch || !context) return "pending";
  return routeAccess(route, context);
}

function isPendingError(
  switchRouteState: string | null | undefined,
  context: unknown,
  failed: boolean,
): boolean {
  return switchRouteState === "error" || (!switchRouteState && !context && failed);
}

function isHomeReady(
  route: string,
  context: unknown,
  loading: boolean,
  failed: boolean,
  isPendingSwitch: boolean,
): boolean {
  return route !== "/" || (context !== undefined && !loading && !failed && !isPendingSwitch);
}

/**
 * Renders the page only when the unit and the person may open it, and the status screen otherwise (spec 0031
 * FR-006). A catalogue page or a Beranda topic dashboard waits for the navigation, so it never shows for a frame before a refusal.
 */
export function RouteGate({ children }: { children: ReactNode }) {
  const { context, failed, home, loading, retry, switchRouteState } = useShell();
  const route = useCurrentRoute();

  const isPendingSwitch = switchRouteState === "loading" || switchRouteState === "error";
  const access = resolveAccess(route, context, isPendingSwitch);
  const homeLabel = home[0]?.items.find((item) => item.route === "/")?.label;
  // Beranda can render its welcome before navigation. Its tab label still needs a resolved scope.
  const homeReady = isHomeReady(route, context, loading, failed, isPendingSwitch);
  const title = documentTitleFor(route, access, homeLabel, homeReady);
  useEffect(() => {
    document.title = title;
    return () => {
      document.title = productTitle;
    };
  }, [title]);

  if (access === "pending") {
    if (isPendingError(switchRouteState, context, failed)) return <ErrorState onRetry={retry} />;
    return (
      <SkeletonGroup label={m.shell_nav_loading()} className="flex flex-col gap-4">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </SkeletonGroup>
    );
  }
  if (access === "module-not-active" || access === "forbidden") {
    return <ForbiddenScreen reason={access} />;
  }
  if (access === "not-found") return <NotFoundScreen />;
  return children;
}
