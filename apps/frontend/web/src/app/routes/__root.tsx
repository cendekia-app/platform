import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, Outlet } from "@tanstack/react-router";
import { NuqsAdapter } from "nuqs/adapters/tanstack-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { RouteError } from "~/components/states/route-error";
import { AppShell } from "~/features/shell";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: () => (
    <NuqsAdapter>
      <AppShell>
        <Outlet />
      </AppShell>
    </NuqsAdapter>
  ),
  errorComponent: RouteError,
  notFoundComponent: NotFoundScreen,
});
