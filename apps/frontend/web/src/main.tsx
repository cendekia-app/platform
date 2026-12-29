import "./entry-invitation";
import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "~/app/globals.css";

import { queryClient } from "~/api/query-client";
import type { Repositories } from "~/api/repositories";
import { router } from "~/app/router";
import { reporter } from "~/lib/reporter";
import { Providers } from "~/providers/app-providers";

reporter.install(window);

// The composition root: the API adapters, or in mock mode the fake API and the demo adapters on seeded data. The
// check reads the build-time value, so a real build leaves the mocks out (see VITE_API_MOCK in lib/env.ts).
let repositories: Repositories | undefined;
if (import.meta.env.VITE_API_MOCK === "true") {
  const [{ worker, scenarioHandlers }, { startDemo }] = await Promise.all([
    import("../mocks/browser"),
    import("../mocks/demo/repositories"),
  ]);
  await worker.start({ quiet: true, onUnhandledFrame: "bypass" });
  const demo = startDemo(() => void queryClient.invalidateQueries());
  worker.use(...scenarioHandlers(demo.store, demo.repositories.settings));
  repositories = demo.repositories;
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
