import { configureApi } from "@cendekia/api-client";
import { signInText } from "@cendekia/i18n/sign-in";
import { Toaster } from "@cendekia/ui/components/toaster";
import { loadMotion } from "@cendekia/ui/lib/motion-features";
import { signInLook } from "@cendekia/ui/lib/sign-in-look";
import { ClerkProvider } from "@clerk/react";
import { QueryClientProvider } from "@tanstack/react-query";
import { LazyMotion, MotionConfig } from "motion/react";
import { lazy, type ReactNode, Suspense } from "react";

import { queryClient } from "~/api/query-client";
import { apiRepositories, type Repositories } from "~/api/repositories";
import { invitation } from "~/entry-invitation";
import { InvitationPage } from "~/features/family-portal";
import { Entry, Session } from "~/features/identity";
import { familyAdmission } from "~/lib/admission-paths";
import { env } from "~/lib/env";
import { invitedTo } from "~/lib/portal-paths";
import { signUpPath } from "~/lib/sign-up-path";

import { RepositoriesProvider } from "./repositories";

configureApi({ baseUrl: env.VITE_API_URL });

/** Pages a family opens without an account, loaded only for them. */
const ApplyPage = lazy(async () => {
  const { ApplyPage: page } = await import("~/features/admission");
  return { default: page };
});
const FollowPage = lazy(async () => {
  const { FollowPage: page } = await import("~/features/admission");
  return { default: page };
});

const SchoolsToApply = lazy(async () => {
  const { SchoolsToApply: page } = await import("~/features/admission");
  return { default: page };
});

/** Prices and the request of a school that is not a customer yet. */
const SignUpPage = lazy(async () => {
  const { SignUpPage: page } = await import("~/features/sign-up");
  return { default: page };
});

const KioskPage = lazy(async () => ({
  default: (await import("~/features/attendance")).KioskPage,
}));

const DemoEntry =
  import.meta.env.VITE_API_MOCK === "true"
    ? lazy(async () => ({ default: (await import("../../mocks/demo/entry")).DemoEntry }))
    : null;
const entries = new Set([
  "/sign-in",
  "/mfa",
  "/verify",
  "/choose-unit",
  "/recover",
  "/demo",
  "/signed-out",
  "/session-expired",
  "/deactivated",
  "/invitations",
]);
/** What an address opens before or instead of the app, for someone without a session of their own. */
function Front({ children }: { children: ReactNode }) {
  const path = window.location.pathname;
  const admission = familyAdmission(path);
  const invited = invitedTo(path);
  if (admission)
    return (
      <Suspense>
        {admission.page === "apply" ? (
          <ApplyPage address={admission.address} />
        ) : admission.page === "schools" ? (
          <SchoolsToApply address={admission.address} />
        ) : (
          <FollowPage />
        )}
      </Suspense>
    );
  if (invited) return <InvitationPage who={invited} token={invitation?.token} />;
  if (path === signUpPath)
    return (
      <Suspense>
        <SignUpPage />
      </Suspense>
    );
  if (DemoEntry && path === "/demo")
    return (
      <Suspense>
        <DemoEntry />
      </Suspense>
    );
  if (entries.has(path)) return <Entry signIn={env.VITE_API_MOCK ? "/demo" : "/sign-in"} />;
  return children;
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
  const admission = familyAdmission(window.location.pathname);
  const kiosk = window.location.pathname === "/kiosk";
  const key = env.VITE_API_MOCK || admission || kiosk ? undefined : env.VITE_CLERK_PUBLISHABLE_KEY;
  const invited = invitedTo(window.location.pathname);
  const content = (
    <QueryClientProvider client={queryClient}>
      <LazyMotion features={loadMotion} strict>
        <MotionConfig reducedMotion="user">
          <RepositoriesProvider repositories={repositories}>
            {kiosk ? (
              <Suspense>
                <KioskPage />
              </Suspense>
            ) : key ? (
              <Session
                portalInvitation={(entry) =>
                  invited && <InvitationPage who={invited} token={invitation?.token} {...entry} />
                }
                schoolSignUp={(entry) => (
                  <Suspense>
                    <SignUpPage {...entry} />
                  </Suspense>
                )}
              >
                {children}
              </Session>
            ) : (
              <Front>{children}</Front>
            )}
          </RepositoriesProvider>
        </MotionConfig>
      </LazyMotion>
      <Toaster position="top-center" />
    </QueryClientProvider>
  );
  if (!key) return content;
  return (
    <ClerkProvider appearance={signInLook} localization={signInText} publishableKey={key}>
      {content}
    </ClerkProvider>
  );
}
