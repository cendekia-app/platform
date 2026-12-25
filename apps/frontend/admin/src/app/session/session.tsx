import { ApiError } from "@cendekia/api-client";
import { getMyAccount } from "@cendekia/api-client/auth";
import { listFoundations } from "@cendekia/api-client/org";
import { m } from "@cendekia/i18n/messages";
import { signInText } from "@cendekia/i18n/sign-in";
import { Button } from "@cendekia/ui/components/button";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";
import { Skeleton } from "@cendekia/ui/components/skeleton";
import { signInLook } from "@cendekia/ui/lib/sign-in-look";
import { ClerkProvider, SignIn, useAuth, useClerk, useUser } from "@clerk/react";
import { QueryClient, QueryClientProvider, useQuery } from "@tanstack/react-query";
import { type ReactNode, useMemo, useState } from "react";

import { ok, readOptions } from "~/lib/console-api";
import { env } from "~/lib/env";

import { AccountContext } from "./account";

const newQueryClient = () =>
  new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: 30_000,
        retry: (count, error) => !(error instanceof ApiError && error.status < 500) && count < 2,
      },
    },
  });

/** Holds everything one session has read; a new session starts with nothing. */
function Records({ children }: { children: ReactNode }) {
  const [client] = useState(newQueryClient);
  return <QueryClientProvider client={client}>{children}</QueryClientProvider>;
}

/**
 * The way into the console (spec 0002 FR-040): a Clerk session with a verified second factor, for a member of the
 * console staff. Until all of that holds, only the entry card shows and no page of the console is mounted. The API
 * checks the same on every call; Cloudflare Access stands in front of the site itself.
 */
export function Session({ children }: { children: ReactNode }) {
  if (!env.clerkKey) return <Records>{children}</Records>;
  return (
    <ClerkProvider appearance={signInLook} localization={signInText} publishableKey={env.clerkKey}>
      <Door>{children}</Door>
    </ClerkProvider>
  );
}

function Entry(props: { title: string; description?: string; children?: ReactNode }) {
  return (
    <EntryFrame
      {...props}
      label={m.console_title()}
      footer={
        <p className="text-xs text-muted-foreground">
          {m.app_version({ version: import.meta.env.VITE_APP_VERSION })}
        </p>
      }
    />
  );
}

function Checking() {
  return (
    <Entry title={m.entry_wait()}>
      <output className="grid gap-3" aria-label={m.entry_wait()}>
        <Skeleton className="h-4 w-3/4" />
        <Skeleton className="h-9" />
      </output>
    </Entry>
  );
}

function Door({ children }: { children: ReactNode }) {
  const { isLoaded, isSignedIn, sessionId } = useAuth();
  if (!isLoaded) return <Checking />;
  if (!isSignedIn)
    return (
      <Entry title={m.console_signin()} description={m.console_signin_hint()}>
        <SignIn
          routing="hash"
          withSignUp={false}
          forceRedirectUrl={window.location.pathname + window.location.search}
        />
      </Entry>
    );
  return (
    <Records key={sessionId}>
      <Staff>{children}</Staff>
    </Records>
  );
}

/** Whether the person is console staff: only an operation of the console can say so. */
async function isMember() {
  try {
    await listFoundations({ limit: 1 }, readOptions);
    return true;
  } catch (error) {
    if (error instanceof ApiError && error.status === 403) return false;
    throw error;
  }
}

function useStanding() {
  const me = useQuery({
    queryKey: ["session", "account"],
    queryFn: () => ok(getMyAccount(readOptions)),
  });
  const { account, mfa } = me.data ?? {};
  const active = account?.kind === "console" && account.status === "active";
  const verified = active && mfa?.verified === true;
  const member = useQuery({
    queryKey: ["session", "member"],
    queryFn: isMember,
    enabled: verified,
  });
  const inactive = me.error instanceof ApiError && me.error.status === 403;
  if (inactive || account?.status === "deactivated") return { is: "inactive" } as const;
  const failed = [me, member].find((query) => query.isError);
  if (failed) return { is: "unknown", retry: () => void failed.refetch() } as const;
  if (me.isPending) return { is: "checking" } as const;
  if (!active) return { is: "stranger" } as const;
  if (!verified)
    return { is: "unverified", busy: me.isFetching, retry: () => void me.refetch() } as const;
  if (member.isPending) return { is: "checking" } as const;
  return { is: member.data ? "in" : "outsider" } as const;
}

function Staff({ children }: { children: ReactNode }) {
  const standing = useStanding();
  const { user } = useUser();
  const clerk = useClerk();
  const email = user?.primaryEmailAddress?.emailAddress ?? "";
  const name = user?.fullName || email;
  const account = useMemo(
    () => ({
      name,
      email,
      manage: () => clerk.openUserProfile(),
      leave: () => void clerk.signOut({ redirectUrl: window.location.origin }),
    }),
    [clerk, name, email],
  );
  const leave = <Button onClick={account.leave}>{m.entry_exit()}</Button>;
  // Below a step the person can take, leaving is the quiet way out.
  const quietLeave = (
    <Button variant="ghost" onClick={account.leave}>
      {m.entry_exit()}
    </Button>
  );

  switch (standing.is) {
    case "in":
      return <AccountContext value={account}>{children}</AccountContext>;
    case "checking":
      return <Checking />;
    case "unknown":
      return (
        <Entry title={m.entry_unavailable()} description={m.console_unavailable_hint()}>
          <Button variant="primary" onClick={standing.retry}>
            {m.list_retry()}
          </Button>
          {quietLeave}
        </Entry>
      );
    case "inactive":
      return (
        <Entry title={m.entry_disabled()} description={m.console_inactive_hint()}>
          {leave}
        </Entry>
      );
    case "stranger":
      return (
        <Entry title={m.console_not_staff()} description={m.console_not_staff_hint()}>
          {leave}
        </Entry>
      );
    case "outsider":
      return (
        <Entry title={m.console_not_member()} description={m.console_not_member_hint()}>
          {leave}
        </Entry>
      );
    case "unverified":
      // A second step set up during this session, or skipped, only counts after signing in with it.
      if (user?.twoFactorEnabled)
        return (
          <Entry title={m.console_unverified()} description={m.console_unverified_hint()}>
            <Button variant="primary" onClick={account.leave}>
              {m.console_sign_in_again()}
            </Button>
          </Entry>
        );
      return (
        <Entry title={m.console_second_step()} description={m.console_second_step_hint()}>
          <Button variant="primary" onClick={account.manage}>
            {m.console_second_step_go()}
          </Button>
          <Button loading={standing.busy} onClick={standing.retry}>
            {m.console_check_again()}
          </Button>
          {quietLeave}
        </Entry>
      );
  }
}
