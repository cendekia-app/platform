import { configureApi } from "@cendekia/api-client";
import { Toaster } from "@cendekia/ui/components/toaster";
import { loadMotion } from "@cendekia/ui/lib/motion-features";
import { getToken } from "@clerk/react";
import { RouterProvider } from "@tanstack/react-router";
import { LazyMotion, MotionConfig } from "motion/react";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";

import "./app/globals.css";

import { router } from "./app/router";
import { Session } from "./app/session/session";
import { env } from "./lib/env";

configureApi({ baseUrl: env.apiUrl, ...(env.clerkKey && { getToken: () => getToken() }) });

/**
 * The Cendekia team's internal console: foundations, licences, credits and support. A separate app from the school
 * app, so none of its code ships to schools.
 */
const root = document.getElementById("root");
if (!root) throw new Error("#root not found");

createRoot(root).render(
  <StrictMode>
    <LazyMotion features={loadMotion} strict>
      <MotionConfig reducedMotion="user">
        <Session>
          <RouterProvider router={router} />
        </Session>
      </MotionConfig>
    </LazyMotion>
    <Toaster position="top-center" />
  </StrictMode>,
);
