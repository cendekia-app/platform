import type { MyChild } from "@cendekia/api-client/access";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { myChildrenQuery } from "~/api/my-children";
import { apiRepositories } from "~/api/repositories";
import { ChildrenPage } from "~/features/family-portal";
import { ChildBillsCard } from "~/features/fees";
import { Session } from "~/features/identity";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../mocks/server";

const auth = vi.hoisted(() => ({
  isLoaded: true,
  isSignedIn: true,
  sessionId: "one" as string | null,
  getToken: async () => null,
}));
vi.mock("@clerk/react", () => ({
  useAuth: () => auth,
  useClerk: () => ({}),
  useReverification: (action: unknown) => action,
  SignIn: () => <p>sign-in</p>,
}));
vi.mock("@clerk/react/legacy", () => ({ useSignUp: () => ({}) }));

vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: ReactNode }) => <a href="/my-children">{children}</a>,
}));

const pupil = (id: string, unitId: string, fullName: string): MyChild => ({
  id,
  unitId,
  fullName,
  className: "4A",
  unitName: unitId,
  self: false,
});
const first = pupil("c1", "SD Contoh", "Murid Satu");
const second = pupil("c2", "SMP Contoh", "Murid Dua");
const sibling = pupil("c3", first.unitId, "Murid Tiga");
const bill = {
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69",
  title: "SPP Januari",
  dueOn: "2027-01-28",
  balance: 350_000,
  version: 1,
};

const refused = () =>
  HttpResponse.json(
    {
      status: 403,
      title: "Anda tidak punya akses",
      type: "https://cendekia.app/problems/forbidden",
    },
    { status: 403, headers: { "Content-Type": "application/problem+json" } },
  );
const busy = () =>
  HttpResponse.json(
    { status: 503, title: "Layanan sedang sibuk", type: "about:blank" },
    { status: 503, headers: { "Content-Type": "application/problem+json" } },
  );
const bills = () => HttpResponse.json({ items: [bill], canPay: false });

/** What the school of each child answers now, and how often it was asked. */
let answers: Record<string, () => Response | Promise<Response>>;
let asked: string[];
beforeEach(() => {
  auth.sessionId = "one";
  auth.isSignedIn = true;
  answers = {};
  asked = [];
  server.use(
    http.get("*/access/my-children", () => HttpResponse.json({ items: [first, second, sibling] })),
    http.get("*/finance/family/bills", ({ request }) => {
      const child = request.headers.get("X-Child-ID") ?? "";
      asked.push(child);
      return answers[child]?.() ?? refused();
    }),
    http.get(/\/api\/v1\/[^/]+\/family(?:\/|$)/, refused),
    http.get("*/transport/child", refused),
  );
});
afterEach(() => window.history.replaceState(null, "", "/"));

function open(childId = "c1") {
  const client = new QueryClient({
    defaultOptions: {
      queries: {
        retryDelay: 1,
        retry: (count, error) => !("status" in error && Number(error.status) < 500) && count < 2,
      },
    },
  });
  const app = (id: string) => (
    <QueryClientProvider client={client}>
      <ChildrenPage bills={ChildBillsCard} childId={id} />
    </QueryClientProvider>
  );
  const view = render(app(childId));
  return { client, show: (id: string) => view.rerender(app(id)), ...view };
}

const slot = () => document.querySelector("#child-bills");
/** The shortcut is shown by the confirmed card alone, see ChildIndex. */
const confirmed = () => slot()?.querySelector("[data-bills]") ?? null;
function noFees() {
  expect(slot()).toBeEmptyDOMElement();
  expect(confirmed()).toBeNull();
  expect(screen.queryByRole("region", { name: m.fee_online_child() })).toBeNull();
}
const settled = (client: QueryClient) =>
  waitFor(() =>
    expect(
      client.getQueryCache().find({ queryKey: ["family-portal", "child", "c1", "fees"] })?.state,
    ).toMatchObject({ fetchStatus: "idle" }),
  );

it("shows nothing about fees, and asks once, where the school keeps them from guardians", async () => {
  const { client } = open();
  await screen.findByRole("heading", { name: "Murid Satu" });
  await settled(client);
  noFees();
  expect(asked).toEqual(["c1"]);
});

it("shows nothing about fees when the first answer is a failure", async () => {
  answers.c1 = busy;
  const { client } = open();
  await screen.findByRole("heading", { name: "Murid Satu" });
  await settled(client);
  expect(asked).toEqual(["c1", "c1", "c1"]);
  noFees();
});

it("does not take an incomplete success response as confirmation", async () => {
  answers.c1 = () => HttpResponse.json({});
  const { client } = open();
  await screen.findByRole("heading", { name: first.fullName });
  await settled(client);
  expect(asked).toHaveLength(3);
  noFees();
});

it("hides fees on a request timeout before confirmation", async () => {
  answers.c1 = () => HttpResponse.json({ title: "Waktu habis" }, { status: 408 });
  const { client } = open();
  await screen.findByRole("heading", { name: first.fullName });
  await settled(client);
  expect(asked).toEqual([first.id]);
  noFees();
});

it.each([401, 403, 404])(
  "forgets a confirmation on %i even if the next read fails",
  async (status) => {
    answers.c1 = bills;
    const { client } = open();
    await screen.findByText(bill.title);
    const refresh = () =>
      client.invalidateQueries({ queryKey: ["family-portal", "child", "c1", "fees"] });
    answers.c1 = () => HttpResponse.json({ status, title: "Tidak tersedia" }, { status });
    await refresh();
    await waitFor(noFees);
    expect(asked).toEqual(["c1", "c1"]);
    answers.c1 = busy;
    await refresh();
    await settled(client);
    noFees();
  },
);

const firstPage = () => HttpResponse.json({ items: [bill], canPay: false, nextCursor: bill.id });
const feesKey = ["family-portal", "child", first.id, "fees"];

it.each([401, 403, 404])(
  "clears every cached page when the next page returns %i",
  async (status) => {
    answers.c1 = firstPage;
    const { client } = open();
    await screen.findByText(bill.title);
    expect(client.getQueryData(feesKey)).toMatchObject({ pages: [{ items: [bill] }] });
    answers.c1 = () => HttpResponse.json({ status, title: "Tidak tersedia" }, { status });
    fireEvent.click(screen.getByRole("button", { name: m.fee_online_more() }));
    await waitFor(noFees);
    await settled(client);
    expect(asked).toEqual(["c1", "c1"]);
    expect(client.getQueryData(feesKey)).toEqual({ pages: [null], pageParams: [""] });
  },
);

it("cannot restore bills from a late second page after access is denied", async () => {
  answers.c1 = firstPage;
  const { client } = open();
  const late = Promise.withResolvers<Response>();
  const more = await screen.findByRole("button", { name: m.fee_online_more() });
  answers.c1 = () => late.promise;
  fireEvent.click(more);
  await waitFor(() => expect(asked).toHaveLength(2));
  answers.c1 = refused;
  await client.invalidateQueries({ queryKey: feesKey });
  await waitFor(noFees);
  late.resolve(bills());
  await settled(client);
  expect(asked).toHaveLength(3);
  expect(client.getQueryData(feesKey)).toEqual({ pages: [null], pageParams: [""] });
  noFees();
});

it.each([second, sibling])(
  "drops a late response after switching to $fullName and back",
  async (child) => {
    const late = Promise.withResolvers<Response>();
    answers.c1 = () => late.promise;
    const { client, show } = open();
    await waitFor(() => expect(asked).toEqual(["c1"]));
    show(child.id);
    await screen.findByRole("heading", { name: child.fullName });
    await waitFor(() => expect(asked).toContain(child.id));
    noFees();
    answers.c1 = refused;
    show("c1");
    await screen.findByRole("heading", { name: first.fullName });
    late.resolve(bills());
    await settled(client);
    expect(asked).toEqual(["c1", child.id, "c1"]);
    noFees();
  },
);

it("shows nothing about fees while the server does not answer, or the connection is lost", async () => {
  const held = Promise.withResolvers<Response>();
  answers.c1 = () => held.promise;
  const { client } = open();
  await screen.findByRole("heading", { name: "Murid Satu" });
  await waitFor(() => expect(asked).toEqual(["c1"]));
  noFees();
  answers.c1 = () => HttpResponse.error();
  held.resolve(HttpResponse.error());
  await settled(client);
  noFees();
});

it.each([
  ["a refusal", refused],
  ["a failure", busy],
])(
  "answers an address that points at the bills with the ordinary empty card after %s",
  async (_, answer) => {
    window.history.replaceState(null, "", "/my-children/c1#child-bills");
    answers.c1 = answer;
    open();
    await waitFor(() => expect(slot()).toHaveTextContent(m.my_children_none()));
    expect(slot()).not.toHaveTextContent(/tagihan|biaya|SPP|Rp|bayar/i);
    expect(confirmed()).toBeNull();
    expect(within(slot() as HTMLElement).queryByRole("button")).toBeNull();
  },
);

it("keeps the bills in place with a retry when they fail after the school confirmed them", async () => {
  answers.c1 = bills;
  const { client } = open();
  await screen.findByText("SPP Januari");
  expect(confirmed()).toBeVisible();
  answers.c1 = busy;
  void client.invalidateQueries({ queryKey: ["family-portal", "child", "c1", "fees"] });
  const card = within(screen.getByRole("region", { name: m.fee_online_child() }));
  const retry = await card.findByRole("button", { name: "Muat ulang" });
  expect(confirmed()).toBeVisible();
  answers.c1 = bills;
  fireEvent.click(retry);
  expect(await card.findByText("SPP Januari")).toBeVisible();
});

it("takes the bills away when the school switches them off", async () => {
  answers.c1 = bills;
  const { client } = open();
  await screen.findByText("SPP Januari");
  answers.c1 = refused;
  await client.invalidateQueries({ queryKey: ["family-portal", "child", "c1", "fees"] });
  await waitFor(noFees);
});

it("asks again for a child at another school and does not carry the confirmation over or back", async () => {
  answers.c1 = bills;
  answers.c2 = busy;
  const { show, client } = open();
  await screen.findByText("SPP Januari");
  show("c2");
  await screen.findByRole("heading", { name: "Murid Dua" });
  await waitFor(() => expect(asked.filter((id) => id === "c2")).toHaveLength(3));
  noFees();
  expect(
    client.getQueryCache().find({ queryKey: ["family-portal", "child", "c1", "fees"] }),
  ).toBeUndefined();
  answers.c1 = busy;
  show("c1");
  await screen.findByRole("heading", { name: "Murid Satu" });
  await settled(client);
  noFees();
});

const me = async () => ({
  linked: true,
  account: {
    id: auth.sessionId ?? "",
    status: "active" as const,
    kind: "guardian" as const,
    version: 1,
    createdAt: "2026-01-01",
  },
  mfa: { required: false, verified: false },
});

const health = ["family-portal", "child", "c1", "health"];
const plans = ["family-portal", "child", "c1", "learning-plans"];

async function openFirst() {
  window.history.replaceState(null, "", "/my-children");
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  answers.c1 = bills;
  let children = [first, second];
  server.use(
    http.get("*/access/my-children", () => HttpResponse.json({ items: children })),
    http.get("*/family/health-visits", ({ request }) =>
      HttpResponse.json({
        items:
          request.headers.get("X-Child-ID") === "c1"
            ? [
                {
                  id: "v1",
                  visitedAt: "2027-01-10T01:00:00Z",
                  complaint: "Pusing",
                  care: "Istirahat",
                  medicine: "",
                  outcome: "rest",
                  facility: "",
                },
              ]
            : [],
      }),
    ),
    http.get("*/family/plans", ({ request }) =>
      HttpResponse.json({
        today: "2027-01-11",
        items:
          request.headers.get("X-Child-ID") === "c1"
            ? [
                {
                  id: "p1",
                  version: 5,
                  state: "shared",
                  assessedOn: "2027-01-04",
                  strengths: "",
                  barriers: "",
                  needs: "",
                  begins: "2027-01-11",
                  review: "2027-06-11",
                  goals: [{ id: "g1", aim: "Membaca satu paragraf", steps: "", measure: "" }],
                  accommodations: [],
                  endReason: "",
                  reviewDue: false,
                  progress: [],
                },
              ]
            : [],
      }),
    ),
  );
  const app = (childId: string) => (
    <QueryClientProvider client={client}>
      <RepositoriesProvider
        repositories={{ ...apiRepositories, identity: { ...apiRepositories.identity, me } }}
      >
        <Session portalInvitation={() => null} schoolSignUp={() => null}>
          <ChildrenPage bills={ChildBillsCard} childId={childId} />
        </Session>
      </RepositoriesProvider>
    </QueryClientProvider>
  );
  const view = render(app(first.id));
  await screen.findByText(bill.title);
  await screen.findByText("Pusing");
  await screen.findByText("Membaca satu paragraf");
  expect(client.getQueryData(health)).toBeDefined();
  expect(client.getQueryData(plans)).toBeDefined();
  return {
    client,
    show: (id: string) => view.rerender(app(id)),
    revoke: () => {
      children = [second];
    },
  };
}

async function forgotten(client: QueryClient) {
  expect(screen.queryByText("Pusing")).toBeNull();
  expect(screen.queryByText("Membaca satu paragraf")).toBeNull();
  await waitFor(() => {
    expect(client.getQueryCache().find({ queryKey: health })).toBeUndefined();
    expect(client.getQueryCache().find({ queryKey: plans })).toBeUndefined();
  });
}

it("drops a child's health visits and learning plans on sign-out", async () => {
  const { client, show } = await openFirst();
  auth.isSignedIn = false;
  auth.sessionId = null;
  show("c1");
  expect(await screen.findByText("sign-in")).toBeVisible();
  expect(client.getQueryData(["family-portal", "child", first.id, "fees"])).toBeUndefined();
  await forgotten(client);
});

it("drops them when another guardian signs in on the same phone", async () => {
  const { client, show, revoke } = await openFirst();
  revoke();
  auth.sessionId = "two";
  show("c2");
  expect(await screen.findByRole("heading", { name: "Murid Dua" })).toBeVisible();
  expect(screen.queryByText(bill.title)).toBeNull();
  await forgotten(client);
});

it("drops them when the guardian goes to a child at another school", async () => {
  const { client, show } = await openFirst();
  show("c2");
  expect(await screen.findByRole("heading", { name: "Murid Dua" })).toBeVisible();
  expect(screen.queryByText(bill.title)).toBeNull();
  await forgotten(client);
});

it("drops them when the guardian loses access to the child", async () => {
  const { client, revoke } = await openFirst();
  revoke();
  await client.invalidateQueries({ queryKey: myChildrenQuery.queryKey });
  expect(await screen.findByText(m.my_children_none())).toBeVisible();
  expect(screen.queryByText(bill.title)).toBeNull();
  await forgotten(client);
});

it("drops confirmation when another guardian opens the same child with the same query client", async () => {
  const { client, show } = await openFirst();
  answers.c1 = busy;
  auth.sessionId = "two";
  show(first.id);
  expect(screen.queryByText(bill.title)).toBeNull();
  await screen.findByRole("heading", { name: first.fullName });
  await settled(client);
  expect(asked).toEqual(["c1", "c1"]);
  noFees();
});
