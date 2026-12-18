import type { QueryClient } from "@tanstack/react-query";
import { createRootRouteWithContext, Outlet } from "@tanstack/react-router";
import { NuqsAdapter } from "nuqs/adapters/tanstack-router";

import { NotFoundScreen } from "~/components/states/not-found-screen";
import { RouteError } from "~/components/states/route-error";
import { PendingDepositsProvider } from "~/features/savings";
import { AppShell } from "~/features/shell";

import { Devtools } from "../devtools";

export const Route = createRootRouteWithContext<{ queryClient: QueryClient }>()({
  component: () => (
    <NuqsAdapter>
      {/* Unconfirmed deposits sit above the shell, so a loading or refusal screen never drops them. */}
      <PendingDepositsProvider>
        <AppShell>
          <Outlet />
        </AppShell>
      </PendingDepositsProvider>
      <Devtools />
    </NuqsAdapter>
  ),
  errorComponent: RouteError,
  notFoundComponent: NotFoundScreen,
});
