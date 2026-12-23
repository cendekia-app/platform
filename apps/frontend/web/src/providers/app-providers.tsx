import { configureApi } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { loadMotion } from "@cendekia/ui/lib/motion-features";
import { ClerkProvider } from "@clerk/react";
import { QueryClientProvider } from "@tanstack/react-query";
import { LazyMotion, MotionConfig } from "motion/react";
import { type ReactNode } from "react";

import { queryClient } from "~/api/query-client";
import { apiRepositories, type Repositories } from "~/api/repositories";
import { Entry, Session } from "~/features/identity";
import { env } from "~/lib/env";

import { RepositoriesProvider } from "./repositories";

configureApi({ baseUrl: env.VITE_API_URL });

const localization = {
  locale: "id-ID",
  dividerText: m.entry_or(),
  socialButtonsBlockButton: m.entry_provider({ provider: "{{provider|titleize}}" }),
  formFieldLabel__emailAddress: m.entry_address(),
  formFieldLabel__backupCode: m.entry_backup(),
  formButtonPrimary: m.wizard_next(),
  formButtonPrimary__verify: m.entry_verify(),
  signIn: {
    start: { title: m.entry_signin(), subtitle: m.entry_method() },
    emailCode: {
      title: m.entry_verify(),
      subtitle: m.entry_sent_code(),
      formTitle: m.entry_code(),
      resendButton: m.entry_resend(),
    },
    totpMfa: { title: m.entry_verify(), subtitle: m.entry_totp(), formTitle: m.entry_code() },
    backupCodeMfa: { title: m.entry_backup(), subtitle: m.entry_backup_help() },
    alternativeMethods: {
      title: m.entry_method(),
      blockButton__backupCode: m.entry_backup(),
      blockButton__totp: m.entry_totp(),
    },
  },
  userProfile: {
    formButtonPrimary__save: m.entry_save(),
    formButtonPrimary__continue: m.wizard_next(),
    formButtonReset: m.entry_cancel(),
    navbar: { title: m.nav_profile(), account: m.nav_profile(), security: m.nav_security() },
    start: { headerTitle__account: m.nav_profile(), headerTitle__security: m.nav_security() },
  },
};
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
  const key = env.VITE_API_MOCK ? undefined : env.VITE_CLERK_PUBLISHABLE_KEY;
  const content = (
    <QueryClientProvider client={queryClient}>
      <LazyMotion features={loadMotion} strict>
        <MotionConfig reducedMotion="user">
          <RepositoriesProvider repositories={repositories}>
            {key ? (
              <Session>{children}</Session>
            ) : entries.has(window.location.pathname) ? (
              <Entry />
            ) : (
              children
            )}
          </RepositoriesProvider>
        </MotionConfig>
      </LazyMotion>
      <Toaster position="top-center" />
    </QueryClientProvider>
  );
  if (!key) return content;
  return (
    <ClerkProvider localization={localization} publishableKey={key}>
      {content}
    </ClerkProvider>
  );
}
