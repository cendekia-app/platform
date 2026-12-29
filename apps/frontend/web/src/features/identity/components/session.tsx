import { ApiError, configureApi } from "@cendekia/api-client";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Button } from "@cendekia/ui/components/button";
import { EntryFrame } from "@cendekia/ui/components/entry-frame";
import { SignIn, useAuth, useClerk, useUser } from "@clerk/react";
import { useSignUp } from "@clerk/react/legacy";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { type ReactNode, useEffect, useState } from "react";

import { orBefore } from "~/api/or-before";
import type { Repositories } from "~/api/repositories";
import { AppVersion } from "~/components/app-version";
import { invitation } from "~/entry-invitation";
import { clearDrafts } from "~/lib/deposit-draft";
import { env } from "~/lib/env";
import { clearExamDrafts } from "~/lib/exam-drafts";
import { invitedTo, isPortalPath, portalHome } from "~/lib/portal-paths";
import { signUpPath } from "~/lib/sign-up-path";
import { clearTextDrafts } from "~/lib/text-draft";
import { forgetWorkspace } from "~/lib/workspace-choice";
import { useRepositories } from "~/providers/repositories";

import { IdentityProof } from "./identity-proof";

function Frame({ title, children }: { title: string; children: ReactNode }) {
  return (
    <EntryFrame title={title} footer={<AppVersion />}>
      {children}
    </EntryFrame>
  );
}

function clearAccount(client: ReturnType<typeof useQueryClient>) {
  const workspace = client.getQueryData<{ accountId?: string }>(["shell", "workspace"]);
  const me = client.getQueryData<{ account?: { id: string } }>(["identity"]);
  forgetWorkspace(workspace?.accountId ?? me?.account?.id);
  clearDrafts();
  clearExamDrafts();
  clearTextDrafts();
}

function Exit() {
  const { signOut } = useClerk();
  const client = useQueryClient();
  return (
    <Button
      variant="secondary"
      onClick={() => {
        clearAccount(client);
        client.clear();
        void signOut({ redirectUrl: "/signed-out" });
      }}
    >
      {m.entry_exit()}
    </Button>
  );
}

export function Entry() {
  const path = window.location.pathname;
  if (path === "/demo" && env.VITE_API_MOCK)
    return (
      <Frame title={m.entry_demo()}>
        {(
          [
            ["superadmin", m.role_superadmin()],
            ["guardian", m.role_guardian()],
            ["student", m.entry_student()],
          ] as const
        ).map(([role, label]) => (
          <a
            key={role}
            className="rounded-lg border border-border p-3 hover:bg-muted"
            href={"/?persona=" + role}
          >
            {label}
          </a>
        ))}
      </Frame>
    );
  return (
    <Frame
      title={
        path === "/signed-out"
          ? m.entry_out()
          : path === "/session-expired"
            ? m.entry_expired()
            : path === "/deactivated"
              ? m.entry_disabled()
              : m.entry_help()
      }
    >
      <p>{m.entry_operator()}</p>
      <a className="text-primary underline" href={env.VITE_API_MOCK ? "/demo" : "/sign-in"}>
        {env.VITE_API_MOCK ? m.entry_demo() : m.entry_signin()}
      </a>
    </Frame>
  );
}

function problem(error: unknown) {
  return error instanceof ApiError ? error.type?.split("/problems/")[1] : undefined;
}
const invitedAs = {
  operator: m.role_operator,
  treasurer: m.role_treasurer,
  teller: m.role_teller,
  homeroom_teacher: m.role_homeroom_teacher,
  teacher: m.role_teacher,
  principal: m.role_principal,
  foundation_board: m.role_foundation_board,
  console_staff: m.role_console_staff,
};
const invalidInvitations = new Set([
  "invitation-expired",
  "invitation-revoked",
  "invitation-used",
  "invitation-not-found",
  "invitation-no-longer-valid",
]);
function useInvitation() {
  const { identity } = useRepositories();
  const [error, setError] = useState<"invalid" | "retry" | null>(null);
  const [preview, setPreview] = useState<Awaited<ReturnType<typeof identity.inspect>> | null>(null);
  useEffect(() => {
    let current = true;
    if (invitation)
      void identity.inspect(invitation.token).then(
        (data) => {
          if (!current) return;
          if (data.status !== "pending" || Date.parse(data.expiresAt) <= Date.now())
            return setError("invalid");
          return setPreview(data);
        },
        (reason: unknown) => {
          if (current)
            setError(invalidInvitations.has(problem(reason) ?? "") ? "invalid" : "retry");
        },
      );
    return () => {
      current = false;
    };
  }, [identity]);
  return {
    preview,
    error,
    invalid: () => setError("invalid"),
  };
}
/** Signs the invited person in with the ticket from the email, when the link carries one. */
function useTicket() {
  const { signUp, setActive } = useSignUp();
  return async () => {
    if (!invitation?.ticket || !signUp) throw new Error("Session required");
    const result = await signUp.create({ strategy: "ticket", ticket: invitation.ticket });
    if (!result.createdSessionId) throw new Error("Verification incomplete");
    await setActive({ session: result.createdSessionId });
  };
}

/** The way back in for someone whose address already has an account: the link in this tab stays open. */
function SignInElsewhere() {
  return (
    <>
      <p>{m.entry_return_here()}</p>
      <a className="text-primary underline" target="_blank" rel="noreferrer" href="/sign-in">
        {m.entry_signin()}
      </a>
    </>
  );
}

/** What the session adds to a page that also serves people without an account: the way in before signing in, the way out after. */
type OpenEntry = { signIn?: ReactNode; exit?: ReactNode };
type OpenPage = (entry: OpenEntry) => ReactNode;

function PortalInvitation({ page }: { page: OpenPage }) {
  const { isSignedIn } = useAuth();
  const enter = useTicket();
  const [failed, setFailed] = useState(false);
  if (isSignedIn) return page({ exit: <Exit /> });
  return page({
    signIn:
      invitation?.ticket && !failed ? (
        <Button variant="primary" onClick={() => void enter().catch(() => setFailed(true))}>
          {m.entry_verify()}
        </Button>
      ) : (
        <SignInElsewhere />
      ),
  });
}

/** A school asks to join. Whoever has no account makes one here, and comes back to the same page. */
function SchoolSignUp({ page }: { page: OpenPage }) {
  const { isSignedIn } = useAuth();
  if (isSignedIn) return page({ exit: <Exit /> });
  return page({
    signIn: (
      <SignIn
        routing="hash"
        withSignUp
        forceRedirectUrl={signUpPath}
        signUpForceRedirectUrl={signUpPath}
      />
    ),
  });
}

function Invitation() {
  const [attempt, setAttempt] = useState(0);
  return <InvitationAttempt key={attempt} retry={() => setAttempt((n) => n + 1)} />;
}
function InvitationAttempt({ retry }: { retry: () => void }) {
  const { identity } = useRepositories();
  const { isSignedIn } = useAuth();
  const enter = useTicket();
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(false);
  const { preview, error, invalid } = useInvitation();
  async function accept() {
    if (!invitation || busy) return;
    setBusy(true);
    setFailed(false);
    try {
      if (!isSignedIn) {
        await enter();
        return;
      }
      const unit = await identity.accept(invitation);
      window.location.replace(unit ? "/?unit=" + encodeURIComponent(unit) : "/choose-unit");
    } catch (reason) {
      if (invalidInvitations.has(problem(reason) ?? "")) invalid();
      else setFailed(true);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Frame title={m.entry_invitation()}>
      {!invitation || error === "invalid" ? (
        <p role="alert">{m.entry_invalid()}</p>
      ) : error === "retry" ? (
        <>
          <p role="alert">{m.entry_unavailable()}</p>
          <Button onClick={retry}>{m.list_retry()}</Button>
        </>
      ) : preview ? (
        <>
          <p>
            {preview.unitName ?? preview.foundationName} · {preview.maskedEmail}
          </p>
          <p>{preview.roles.map((role) => invitedAs[role]()).join(", ")}</p>
          <p>{m.entry_until({ date: formatDateTime(new Date(preview.expiresAt)) })}</p>
          {failed && <p role="alert">{m.entry_mismatch()}</p>}
          {isSignedIn || invitation.ticket ? (
            <Button disabled={busy} onClick={() => void accept()}>
              {isSignedIn ? m.entry_accept() : m.entry_verify()}
            </Button>
          ) : (
            <SignInElsewhere />
          )}
        </>
      ) : (
        <output>{m.entry_wait()}</output>
      )}
      {isSignedIn && <Exit />}
    </Frame>
  );
}

type Identity = Awaited<ReturnType<Repositories["identity"]["me"]>>;

/** Whose account signed in: not usable, or still owing the second step. */
function standingOf(me: Identity | undefined) {
  const active = !!me?.linked && me.account?.status === "active";
  const kind = active ? me.account?.kind : undefined;
  return {
    active,
    /** Guardians and students only have the family portal. */
    family: kind === "guardian" || kind === "student",
    challenge: !!me?.mfa.required && !me.mfa.verified,
  };
}

function Workspace({ children }: { children: ReactNode }) {
  const { identity } = useRepositories();
  const me = useQuery({
    queryKey: ["identity"],
    queryFn: orBefore(() => identity.me()),
    retry: false,
  });
  const { active, family, challenge } = standingOf(me.data);
  const portal = isPortalPath(window.location.pathname);
  useEffect(() => {
    if (family && !portal) window.location.replace(portalHome);
  }, [family, portal]);
  const clerk = useClerk();
  if (problem(me.error) === "account-deactivated") return <Closed title={m.entry_disabled()} />;
  if (me.isError) return <Unavailable retry={() => void me.refetch()} />;
  if (me.isPending) return <Loading />;
  if (!active) return <Closed title={me.data.linked ? m.entry_disabled() : m.entry_unlinked()} />;
  if (challenge)
    return (
      <Frame title={m.entry_verify()}>
        <p>{m.entry_mfa()}</p>
        <Button onClick={() => clerk.openUserProfile()}>{m.nav_security()}</Button>
        <Exit />
      </Frame>
    );
  if (portal) return children;
  if (family) return <Loading />;
  return <StaffWorkspace>{children}</StaffWorkspace>;
}

function Loading() {
  return (
    <Frame title={m.entry_wait()}>
      <output>{m.shell_nav_loading()}</output>
    </Frame>
  );
}

/** Only the operator can open this account again. */
function Closed({ title }: { title: string }) {
  return (
    <Frame title={title}>
      <p>{m.entry_operator()}</p>
      <Exit />
    </Frame>
  );
}

function Unavailable({ retry }: { retry: () => void }) {
  return (
    <Frame title={m.entry_unavailable()}>
      <Button onClick={retry}>{m.list_retry()}</Button>
      <Exit />
    </Frame>
  );
}

function StaffWorkspace({ children }: { children: ReactNode }) {
  const { shell } = useRepositories();
  const units = useQuery({
    queryKey: ["shell", "workspace"],
    queryFn: orBefore(() => shell.getWorkspace()),
    refetchInterval: 45_000,
    retry: false,
  });
  if (units.isError) return <Unavailable retry={() => void units.refetch()} />;
  if (units.isPending) return <Loading />;
  return <AllowedWorkspace workspace={units.data}>{children}</AllowedWorkspace>;
}

function AllowedWorkspace({
  workspace,
  children,
}: {
  workspace: Awaited<ReturnType<Repositories["shell"]["getWorkspace"]>>;
  children: ReactNode;
}) {
  if (!workspace.units.length)
    return (
      <Frame title={m.entry_empty()}>
        <p>{m.entry_operator()}</p>
        <Exit />
      </Frame>
    );
  if (["/choose-unit", "/verify", "/mfa", "/sign-in"].includes(window.location.pathname))
    return (
      <Frame title={m.entry_choose()}>
        {workspace.acrossUnits && (
          <a className="text-primary underline" href="/?unit=overview">
            {workspace.foundation}
          </a>
        )}
        {workspace.units.map((unit) => (
          <a
            className="rounded-lg border border-border p-3 hover:bg-muted"
            href={"/?unit=" + encodeURIComponent(unit.id)}
            key={unit.id}
          >
            {unit.name}
          </a>
        ))}
        <Exit />
      </Frame>
    );
  const requested = new URLSearchParams(window.location.search).get("unit");
  if (
    requested &&
    !(requested === "overview" && workspace.acrossUnits) &&
    !workspace.units.some((unit) => unit.id === requested)
  )
    return (
      <Frame title={m.entry_no_access()}>
        <a className="text-primary underline" href="/choose-unit">
          {m.entry_choose()}
        </a>
        <Exit />
      </Frame>
    );
  return children;
}

export function Session({
  portalInvitation,
  schoolSignUp,
  children,
}: {
  portalInvitation: OpenPage;
  schoolSignUp: OpenPage;
  children: ReactNode;
}) {
  const { isLoaded, isSignedIn, getToken, sessionId } = useAuth();
  const client = useQueryClient();
  const clerk = useClerk();
  const leaving = ["/signed-out", "/session-expired"].includes(window.location.pathname);
  useEffect(() => {
    if (leaving) clearAccount(client);
    if (isSignedIn && leaving) void clerk.signOut({ redirectUrl: window.location.pathname });
  }, [clerk, client, isSignedIn, leaving]);
  const [ready, setReady] = useState<string | null>();
  useEffect(() => {
    if (!isLoaded) return;
    configureApi({ getToken: () => getToken() });
  }, [getToken, isLoaded]);
  useEffect(() => {
    if (!isLoaded) return undefined;
    let current = true;
    async function reset() {
      await client.cancelQueries();
      if (!current) return;
      if (!sessionId || !isSignedIn) clearAccount(client);
      client.clear();
      configureApi({ getUnitId: () => null });
      setReady(sessionId ?? null);
    }
    void reset();
    return () => {
      current = false;
    };
  }, [client, isLoaded, isSignedIn, sessionId]);
  if ((leaving && isSignedIn) || !isLoaded || ready !== (sessionId ?? null))
    return <output>{m.entry_wait()}</output>;
  const path = window.location.pathname;
  if (path === "/invitations") return <Invitation />;
  if (invitedTo(path)) return <PortalInvitation page={portalInvitation} />;
  if (path === signUpPath) return <SchoolSignUp page={schoolSignUp} />;
  if (["/recover", "/signed-out", "/session-expired", "/deactivated", "/demo"].includes(path))
    return <Entry />;
  if (!isSignedIn) {
    const destination =
      ["/sign-in", "/mfa", "/verify"].includes(path) || path.startsWith("//")
        ? "/choose-unit"
        : path + window.location.search;
    return (
      <Frame title={m.entry_signin()}>
        <SignIn routing="hash" withSignUp={false} forceRedirectUrl={destination} />
        <a href="/recover" className="text-primary underline">
          {m.entry_help()}
        </a>
      </Frame>
    );
  }
  return (
    <IdentityProof>
      <Workspace key={sessionId}>{children}</Workspace>
    </IdentityProof>
  );
}

export function AccountDetails({ security = false }: { security?: boolean }) {
  const { user } = useUser();
  const clerk = useClerk();
  return (
    <Frame title={security ? m.nav_security() : m.shell_account()}>
      <p className="break-words">{user?.fullName ?? user?.primaryEmailAddress?.emailAddress}</p>
      <Button onClick={() => clerk.openUserProfile()}>{m.shell_account_settings()}</Button>
      <Exit />
    </Frame>
  );
}
