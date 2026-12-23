import { ApiError } from "@cendekia/api-client";
import { Toaster } from "@cendekia/ui/components/toaster";
import { loadMotion } from "@cendekia/ui/lib/motion-features";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { LazyMotion, MotionConfig } from "motion/react";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "./app/globals.css";

import { router } from "./app/router";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2,
    },
  },
});

/**
 * The Cendekia team's internal console: foundations, licences, credits and support. A separate app from the school
 * app, so none of its code ships to schools; it gets its own staff sign-in before its first screen with data.
 */
const root = document.getElementById("root");
if (!root) throw new Error("#root not found");

createRoot(root).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <LazyMotion features={loadMotion} strict>
        <MotionConfig reducedMotion="user">
          <RouterProvider router={router} />
        </MotionConfig>
      </LazyMotion>
      <Toaster position="top-center" />
    </QueryClientProvider>
  </StrictMode>,
);
