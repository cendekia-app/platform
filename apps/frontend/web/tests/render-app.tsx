import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, RouterProvider } from "@tanstack/react-router";
import { render } from "@testing-library/react";

import type { Repositories } from "~/api/repositories";
import { createAppRouter } from "~/app/router";
import { RepositoriesProvider } from "~/providers/repositories";

/** The whole app (shell, routes and pages) at `url`, on its own query client and an in-memory history. */
export function renderApp(
  url: string,
  repositories: Repositories,
  configureClient?: (client: QueryClient) => void,
) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  configureClient?.(client);
  const history = createMemoryHistory({ initialEntries: [url] });
  const router = createAppRouter(client, history);
  const { unmount } = render(
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={repositories}>
        <RouterProvider router={router} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return { router, history, client, unmount };
}
