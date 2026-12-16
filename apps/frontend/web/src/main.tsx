import { onlineManager } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "~/app/globals.css";

import { queryClient } from "~/api/query-client";
import type { Repositories } from "~/api/repositories";
import { router } from "~/app/router";
import { savingsAccountsQueryKey } from "~/features/savings";
import { shellQueryKey } from "~/features/shell";
import { reporter } from "~/lib/reporter";
import { Providers } from "~/providers/app-providers";

import { getDemoDispatchRuntime } from "../mocks/demo/offline-dispatch-runtime";

reporter.install(window);

// The composition root: the API adapters, or in mock mode the fake API and the demo adapters on seeded data. The
// check reads the build-time value, so a real build leaves the mocks out (see VITE_API_MOCK in lib/env.ts).
let repositories: Repositories | undefined;
if (import.meta.env.VITE_API_MOCK === "true") {
  const demoRuntime = getDemoDispatchRuntime();
  const [{ worker }, { startDemo }] = await Promise.all([
    import("../mocks/browser"),
    import("../mocks/demo/repositories"),
  ]);
  await worker.start({ onUnhandledFrame: "bypass" });
  onlineManager.setOnline(navigator.onLine);
  // Mock scope and account reads never need a network. Real queries and all mutation defaults stay unchanged.
  queryClient.setQueryDefaults(shellQueryKey, { networkMode: "always" });
  queryClient.setQueryDefaults(savingsAccountsQueryKey, { networkMode: "always" });
  repositories = startDemo(() => void queryClient.invalidateQueries(), demoRuntime);
}

const root = document.getElementById("root");
if (!root) throw new Error("#root not found");

createRoot(root).render(
  <StrictMode>
    <Providers repositories={repositories}>
      <RouterProvider router={router} />
    </Providers>
  </StrictMode>,
);
