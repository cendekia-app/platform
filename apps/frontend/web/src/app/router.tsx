import type { QueryClient } from "@tanstack/react-query";
import { createRouter, type RouterHistory } from "@tanstack/react-router";

import { queryClient } from "~/api/query-client";
import { NotFoundScreen } from "~/components/states/not-found-screen";
import { RouteError } from "~/components/states/route-error";

import { routeTree } from "./route-tree.gen";

/** The app's router on `history` (the browser's unless given), so tests can start it at any address. */
export function createAppRouter(client: QueryClient, history?: RouterHistory) {
  return createRouter({
    routeTree,
    history,
    context: { queryClient: client },
    defaultPreload: "intent",
    scrollRestoration: true,
    // Every page fails or misses inside the shell, so the navigation stays (spec 0031 UX-004).
    defaultErrorComponent: RouteError,
    defaultNotFoundComponent: NotFoundScreen,
  });
}

export const router = createAppRouter(queryClient);

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
