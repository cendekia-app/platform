import { RouterProvider } from "@tanstack/react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "~/app/globals.css";

import { router } from "~/app/router";
import { env } from "~/lib/env";
import { reporter } from "~/lib/reporter";
import { Providers } from "~/providers/app-providers";

reporter.install(window);

// Loaded only when asked for, so the mocks never ship in a real build.
if (env.VITE_API_MOCK) {
  const { worker } = await import("../mocks/browser");
  await worker.start({ onUnhandledFrame: "bypass" });
}

const root = document.getElementById("root");
if (!root) throw new Error("#root not found");

createRoot(root).render(
  <StrictMode>
    <Providers>
      <RouterProvider router={router} />
    </Providers>
  </StrictMode>,
);
