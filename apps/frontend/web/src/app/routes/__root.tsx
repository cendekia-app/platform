import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, Outlet, useRouterState } from "@tanstack/react-router";
import { NuqsAdapter } from "nuqs/adapters/tanstack-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { RouteError } from "~/components/states/route-error";
import { LockedBanner } from "~/features/cash-closing";
import { PortalFrame } from "~/features/family-portal";
import { PendingDepositsProvider } from "~/features/savings";
import { AppShell, useIsReleased } from "~/features/shell";
import { isExamPath, isPortalPath } from "~/lib/portal-paths";

import { Devtools } from "../devtools";

function SavingsBanner() {
  const path = useRouterState({ select: (state) => state.location.pathname });
  const closes = useIsReleased("finance.day_close");
  return closes &&
    import.meta.env.VITE_API_MOCK !== "true" &&
    /^\/(?:finance\/savings|(?:family-|student-|class-)?savings|teller-desk)(?:\/|$)/.test(path) ? (
    <LockedBanner />
  ) : null;
}

/** A guardian's own pages stand outside the staff shell: no unit, no roles, no staff data in memory. */
function Frame() {
  const path = useRouterState({ select: (state) => state.location.pathname });
  if (isExamPath(path)) return <Outlet />;
  if (isPortalPath(path))
    return (
      <PortalFrame>
        <Outlet />
      </PortalFrame>
    );
  return (
    // Unconfirmed deposits sit above the shell, so a loading or refusal screen never drops them.
    <PendingDepositsProvider>
      <AppShell>
        <SavingsBanner />
        <Outlet />
      </AppShell>
    </PendingDepositsProvider>
  );
}

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: () => (
    <NuqsAdapter>
      <Frame />
      <Devtools />
    </NuqsAdapter>
  ),
  errorComponent: RouteError,
  notFoundComponent: NotFoundScreen,
});
