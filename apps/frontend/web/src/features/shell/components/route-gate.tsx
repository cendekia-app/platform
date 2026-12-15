import { m } from "@cendekia/i18n/messages";
import { Skeleton, SkeletonGroup } from "@cendekia/ui/components/skeleton";
import { useEffect, type ReactNode } from "react";

import { ErrorState } from "~/components/states/error-state";
import { ForbiddenScreen } from "~/components/states/forbidden-screen";
import { NotFoundScreen } from "~/components/states/not-found-screen";

import { useCurrentRoute } from "../hooks/use-current-route";
import { useShell } from "../hooks/use-shell";
import { pageLabel } from "../model/page-label";
import { isGatedRoute, routeAccess } from "../model/route-access";
import { titleCase } from "../model/title-case";

const productTitle = "Cendekia";

/** Fixed screen names only: a person, record, unit, or URL fragment never enters browser history. */
function tabLabel(route: string, homeLabel?: () => string) {
  if (route === "/") return (homeLabel ?? m.nav_home)();
  if (route === "/finance/savings") return m.savings_title();
  return pageLabel(route)?.();
}

/**
 * Renders the page only when the unit and the person may open it, and the status screen otherwise (spec 0031
 * FR-006). A catalogue page or a Beranda topic dashboard waits for the navigation, so it never shows for a frame before a refusal.
 */
export function RouteGate({ children }: { children: ReactNode }) {
  const { context, failed, home, retry } = useShell();
  const route = useCurrentRoute();

  const access = !isGatedRoute(route) ? "open" : context ? routeAccess(route, context) : "pending";
  const homeLabel = home[0]?.items.find((item) => item.route === "/")?.label;
  const label = access === "open" ? tabLabel(route, homeLabel) : undefined;
  const title = label ? `${titleCase(label)} | ${productTitle}` : productTitle;
  useEffect(() => {
    document.title = title;
    return () => {
      document.title = productTitle;
    };
  }, [title]);

  if (access === "pending") {
    if (failed) return <ErrorState onRetry={retry} />;
    return (
      <SkeletonGroup label={m.shell_nav_loading()} className="flex flex-col gap-4">
        <Skeleton className="h-7 w-48" />
        <Skeleton className="h-64 w-full rounded-xl" />
      </SkeletonGroup>
    );
  }
  if (access === "module-not-active") return <ForbiddenScreen reason="module-not-active" />;
  if (access === "forbidden") return <ForbiddenScreen reason="forbidden" />;
  if (access === "not-found") return <NotFoundScreen />;
  return children;
}
