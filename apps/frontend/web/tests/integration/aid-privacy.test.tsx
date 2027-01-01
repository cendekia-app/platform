import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createMemoryHistory, RouterProvider } from "@tanstack/react-router";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it, vi } from "vitest";

import { createAppRouter } from "~/app/router";
import { keys } from "~/features/affairs/hooks/affairs-api";
import { Session } from "~/features/identity";
import { RepositoriesProvider } from "~/providers/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";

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
  SignIn: () => <p>Signed out</p>,
}));
vi.mock("@clerk/react/legacy", () => ({ useSignUp: () => ({}) }));

async function openEditor(keepRead = false) {
  auth.isSignedIn = true;
  auth.sessionId = "one";
  const store = createDemoStore(scenario.tenants[0]!);
  const unit = store.read().units.find((u) => u.key === "sd")!.id;
  const next = store.read().units.find((u) => u.key === "smp")!.id;
  const repositories = createDemoRepositories(store);
  const adapter = repositories.affairs;
  const list = vi.fn<typeof adapter.aid>(adapter.aid.bind(adapter));
  const biodata = vi.fn<typeof adapter.biodata>(adapter.biodata.bind(adapter));
  repositories.affairs = { ...adapter, aid: list, biodata };
  repositories.identity.me = async () => ({
    linked: true,
    account: { id: "a", status: "active", kind: "staff", version: 1, createdAt: "2026-01-01" },
    mfa: { required: true, verified: true },
  });
  const context = repositories.shell.getContext.bind(repositories.shell);
  let operator = true;
  repositories.shell.getContext = async (id) => ({
    ...(await context(id)),
    access:
      operator && id === unit
        ? {
            roles: ["operator"],
            readOnly: false,
            permissions: [
              { key: "affairs.aid.read", relation: "all" },
              { key: "affairs.aid.update", relation: "all" },
            ],
          }
        : keepRead
          ? {
              roles: ["principal"],
              readOnly: false,
              permissions: [{ key: "affairs.aid.read", relation: "all" }],
            }
          : { roles: ["teacher"], readOnly: false, permissions: [] },
  });
  server.use(
    http.get("*/api/v1/affairs/aid", () =>
      HttpResponse.json({
        items: [
          {
            id: "record",
            studentId: "pupil",
            name: "PIP fixture",
            version: 1,
            source: "kemendikdasmen",
            period: "2026",
            ground: "KIP",
            proposedOn: "2026-08-10",
            decision: "pending",
          },
        ],
      }),
    ),
    http.get("*/api/v1/people/students/pupil", () =>
      HttpResponse.json({ status: "active", birthDate: "2015-01-01" }),
    ),
  );
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const history = createMemoryHistory({ initialEntries: [`/student-affairs/aid?unit=${unit}`] });
  const router = createAppRouter(client, history);
  const app = () => (
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={repositories}>
        <Session portalInvitation={() => null} schoolSignUp={() => null}>
          <RouterProvider router={router} />
        </Session>
      </RepositoriesProvider>
    </QueryClientProvider>
  );
  const view = render(app());
  fireEvent.click(await screen.findByRole("button", { name: /PIP fixture/ }));
  fireEvent.click(await screen.findByRole("button", { name: m.tt_edit() }));
  const sensitive = [keys.aid(unit), keys.biodata(unit, "pupil")];
  await waitFor(() => {
    for (const key of sensitive) expect(client.getQueryState(key)?.status).toBe("success");
  });
  expect(list).toHaveBeenCalledWith(unit, undefined);
  expect(biodata).toHaveBeenCalledWith(unit, "pupil");
  const setOperator = async (allowed: boolean) => {
    operator = allowed;
    await act(() => client.invalidateQueries({ queryKey: ["shell", "context", unit] }));
  };
  return {
    setOperator,
    client,
    sensitive,
    router,
    next,
    unit,
    signOut: () => {
      auth.isSignedIn = false;
      auth.sessionId = "";
      view.rerender(app());
    },
  };
}
it("closes the editor when write access is lost and never reopens it on restoration", async () => {
  const { setOperator, client, unit } = await openEditor(true);
  await setOperator(false);
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(await screen.findByRole("button", { name: /PIP fixture/ })).toBeVisible();
  expect(screen.queryByRole("button", { name: m.aff_aid_add() })).toBeNull();
  await waitFor(() =>
    expect(client.getQueryState(keys.biodata(unit, "pupil")) === undefined).toBe(true),
  );
  await setOperator(true);
  await screen.findAllByRole("button", { name: m.aff_aid_add() });
  expect(screen.queryByRole("dialog")).toBeNull();
});
it.each(["role change", "school switch", "sign-out"])(
  "drops the aid register and open pupil's biodata on %s",
  async (transition) => {
    const { setOperator, client, sensitive, router, next, signOut } = await openEditor();
    if (transition === "role change") {
      await setOperator(false);
    } else if (transition === "school switch") {
      await act(() => router.navigate({ to: "/", search: { unit: next } }));
    } else {
      signOut();
      await screen.findByText("Signed out");
    }
    await waitFor(() => {
      expect(sensitive.map((key) => client.getQueryState(key) !== undefined)).toEqual([
        false,
        false,
      ]);
    });
  },
);
