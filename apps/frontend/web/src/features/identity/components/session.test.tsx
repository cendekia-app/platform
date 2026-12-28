import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { Session } from "./session";

const auth = vi.hoisted(() => ({
  isLoaded: true,
  isSignedIn: true,
  sessionId: "one",
  getToken: async () => null,
}));
vi.mock("@clerk/react", () => ({
  useAuth: () => auth,
  useClerk: () => ({}),
  useReverification: (action: unknown) => action,
  SignIn: ({ forceRedirectUrl }: { forceRedirectUrl: string }) => <p>{forceRedirectUrl}</p>,
}));
vi.mock("@clerk/react/legacy", () => ({ useSignUp: () => ({}) }));
vi.mock("~/entry-invitation", () => ({ invitation: { token: "example", key: "request" } }));
afterEach(() => {
  vi.restoreAllMocks();
  window.history.replaceState(null, "", "/");
  auth.isSignedIn = true;
  auth.sessionId = "one";
});
function setup(verified: boolean, kind: "staff" | "guardian" = "staff") {
  const client = new QueryClient();
  const account = {
    id: "a",
    status: "active",
    kind,
    version: 1,
    createdAt: "2026-01-01",
  } as const;
  const me = vi.fn<typeof apiRepositories.identity.me>(async () => ({
    linked: true,
    account,
    mfa: { required: true, verified },
  }));
  const getWorkspace = vi.fn<typeof apiRepositories.shell.getWorkspace>(async () => ({
    accountId: "a",
    units: [{ id: "u", name: "School" }],
    foundation: null,
    person: null,
    acrossUnits: false,
    trial: null,
  }));
  const repositories = {
    ...apiRepositories,
    identity: { ...apiRepositories.identity, me },
    shell: { ...apiRepositories.shell, getWorkspace },
  };
  const app = () => (
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={repositories}>
        <Session portalInvitation={() => null} schoolSignUp={() => null}>
          <p>workspace</p>
        </Session>
      </RepositoriesProvider>
    </QueryClientProvider>
  );
  const view = render(app());
  return { me, client, getWorkspace, refresh: () => view.rerender(app()) };
}
it("keeps the requested route through an interrupted challenge and clears prior data", async () => {
  window.history.replaceState(null, "", "/tasks?unit=u");
  auth.isSignedIn = false;
  const view = setup(true);
  await screen.findByText("/tasks?unit=u");
  view.client.setQueryData(["private"], "old");
  auth.isSignedIn = true;
  auth.sessionId = "two";
  view.refresh();
  await screen.findByText("workspace");
  expect(view.client.getQueryData(["private"])).toBeUndefined();
});
it("withholds the workspace until server MFA verification", async () => {
  const view = setup(false);
  await screen.findByText(m.entry_mfa());
  expect(view.getWorkspace).not.toHaveBeenCalled();
});
it("sends a guardian to the family portal without loading a staff workspace", async () => {
  const replace = vi.fn<(path: string) => void>();
  vi.stubGlobal("location", { pathname: "/tasks", search: "", hash: "", replace });
  const view = setup(true, "guardian");
  await waitFor(() => expect(replace).toHaveBeenCalledWith("/my-children"));
  expect(screen.queryByText("workspace")).toBeNull();
  expect(view.getWorkspace).not.toHaveBeenCalled();
  vi.unstubAllGlobals();
});
it("opens the family portal for staff who are guardians without the staff workspace", async () => {
  window.history.replaceState(null, "", "/my-children");
  const view = setup(true);
  await screen.findByText("workspace");
  expect(view.getWorkspace).not.toHaveBeenCalled();
});
it("refuses a deep link outside current memberships", async () => {
  window.history.replaceState(null, "", "/tasks?unit=other");
  setup(true);
  await waitFor(() => expect(screen.getByText(m.entry_no_access())).toBeVisible());
  expect(screen.queryByText("workspace")).toBeNull();
});

const refusal = (code: string) =>
  new ApiError(403, "", undefined, "https://cendekia.app/problems/" + code, []);
it("distinguishes deactivation from a temporary service failure", async () => {
  const { me, getWorkspace } = setup(true);
  me.mockRejectedValue(refusal("account-deactivated"));
  await screen.findByText(m.entry_disabled());
  expect(getWorkspace).not.toHaveBeenCalled();
});
it("goes on while the internet is gone, but not after a refusal", async () => {
  const { me, client, getWorkspace } = setup(true);
  await screen.findByText("workspace");
  // The query client tells the screen in the next task, so wait for it before looking.
  const again = () =>
    act(async () => {
      await client.refetchQueries();
      await new Promise((resolve) => setTimeout(resolve));
    });
  me.mockRejectedValue(new TypeError("Failed to fetch"));
  getWorkspace.mockRejectedValue(new TypeError("Failed to fetch"));
  await again();
  expect(screen.getByText("workspace")).toBeVisible();
  getWorkspace.mockRejectedValue(refusal("forbidden"));
  await again();
  await screen.findByText(m.entry_unavailable());
  // What was read before the refusal does not come back with the next dropped request.
  getWorkspace.mockRejectedValue(new TypeError("Failed to fetch"));
  await again();
  expect(screen.queryByText("workspace")).toBeNull();
});
it("can recheck an invitation after a network interruption and stops on expiry", async () => {
  window.history.replaceState(null, "", "/invitations");
  const inspect = vi
    .spyOn(apiRepositories.identity, "inspect")
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValue({
      kind: "staff",
      status: "pending",
      expiresAt: "2099-01-01T00:00:00Z",
      maskedEmail: "a***@example.test",
      roles: [],
    });
  vi.spyOn(apiRepositories.identity, "accept").mockRejectedValue(refusal("invitation-expired"));
  setup(true);
  fireEvent.click(await screen.findByText(m.list_retry()));
  fireEvent.click(await screen.findByText(m.entry_accept()));
  expect(inspect).toHaveBeenCalledTimes(2);
  await screen.findByText(m.entry_invalid());
  expect(screen.queryByText(m.entry_accept())).toBeNull();
});

it("clears only the departing account's workspace on sign-out", async () => {
  localStorage.setItem("workspace:a", "u");
  localStorage.setItem("workspace:b", "other");
  try {
    const view = setup(true);
    await screen.findByText("workspace");
    auth.isSignedIn = false;
    auth.sessionId = "";
    view.refresh();
    await waitFor(() => expect(localStorage.getItem("workspace:a")).toBeNull());
    expect(localStorage.getItem("workspace:b")).toBe("other");
  } finally {
    localStorage.removeItem("workspace:a");
    localStorage.removeItem("workspace:b");
  }
});

it.each(["invitation-revoked", "invitation-used", "invitation-expired"])(
  "offers a fresh invitation after %s",
  async (code) => {
    window.history.replaceState(null, "", "/invitations");
    vi.spyOn(apiRepositories.identity, "inspect").mockRejectedValue(refusal(code));
    const accept = vi.spyOn(apiRepositories.identity, "accept");
    setup(true);
    expect(await screen.findByRole("alert")).toHaveTextContent(m.entry_invalid());
    expect(screen.queryByText(m.entry_accept())).toBeNull();
    expect(accept).not.toHaveBeenCalled();
  },
);

it("keeps the invitation available to the invited email after an account mismatch", async () => {
  window.history.replaceState(null, "", "/invitations");
  vi.spyOn(apiRepositories.identity, "inspect").mockResolvedValue({
    kind: "staff",
    status: "pending",
    expiresAt: "2099-01-01T00:00:00Z",
    maskedEmail: "a***@example.test",
    roles: [],
  });
  const accept = vi
    .spyOn(apiRepositories.identity, "accept")
    .mockRejectedValue(refusal("invitation-email-mismatch"));
  setup(true);
  fireEvent.click(await screen.findByText(m.entry_accept()));
  expect(await screen.findByRole("alert")).toHaveTextContent(m.entry_mismatch());
  expect(accept).toHaveBeenCalledTimes(1);
  expect(screen.getByText(m.entry_exit())).toBeVisible();
});
