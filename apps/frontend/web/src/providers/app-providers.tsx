import { configureApi } from "@cendekia/api-client";
import { Toaster } from "@cendekia/ui/components/toaster";
import { ClerkProvider, useAuth } from "@clerk/react";
import { QueryClientProvider } from "@tanstack/react-query";
import { LazyMotion, MotionConfig } from "motion/react";
import { type ReactNode, useEffect } from "react";

import { queryClient } from "~/api/query-client";
import { apiRepositories, type Repositories } from "~/api/repositories";
import { env } from "~/lib/env";

import { RepositoriesProvider } from "./repositories";

configureApi({ baseUrl: env.VITE_API_URL });

const loadMotion = () => import("~/lib/motion-features").then((m) => m.default);

/** Connects the Clerk session token to the API client. */
function ClerkApiBridge() {
  const { getToken } = useAuth();
  useEffect(() => configureApi({ getToken: () => getToken() }), [getToken]);
  return null;
}

/**
 * Global providers. Clerk is only active when VITE_CLERK_PUBLISHABLE_KEY is set,
 * so local development works without a Clerk account. Features get the API adapters unless the composition root
 * passes others (the demo adapters in mock mode).
 */
export function Providers({
  repositories = apiRepositories,
  children,
}: {
  repositories?: Repositories;
  children: ReactNode;
}) {
  const content = (
    <QueryClientProvider client={queryClient}>
      <LazyMotion features={loadMotion} strict>
        <MotionConfig reducedMotion="user">
          <RepositoriesProvider repositories={repositories}>{children}</RepositoriesProvider>
        </MotionConfig>
      </LazyMotion>
      <Toaster position="top-center" />
    </QueryClientProvider>
  );
  if (!env.VITE_CLERK_PUBLISHABLE_KEY) return content;
  return (
    <ClerkProvider publishableKey={env.VITE_CLERK_PUBLISHABLE_KEY}>
      <ClerkApiBridge />
      {content}
    </ClerkProvider>
  );
}
