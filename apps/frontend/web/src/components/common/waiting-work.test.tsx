import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { render, screen } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { WaitingWork, type WaitingTopic } from "./waiting-work";

type Load = WaitingTopic["load"];
const topic = (key: string, load: Load, shown = true): WaitingTopic => ({
  key: ["t", key],
  shown,
  label: () => key,
  to: "/savings/payouts",
  load,
});

function show(topics: WaitingTopic[]) {
  const root = createRootRoute({
    component: () => (
      <>
        <WaitingWork unit="u1" topics={topics} empty={<p>kosong</p>} />
        <p>siap</p>
      </>
    ),
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router as never} />
    </QueryClientProvider>,
  );
}

it("names each topic with work, how much waits, and the way there", async () => {
  show([
    topic("Pembagian", async () => ({ items: [1, 2] })),
    topic("Mutasi", async () => ({ items: [1], nextCursor: "next" })),
    topic("Kosong", async () => ({ items: [] })),
  ]);
  expect(await screen.findByText(m.fee_decisions_waiting({ count: "2" }))).toBeVisible();
  expect(screen.getByText(m.fee_decisions_waiting({ count: "1+" }))).toBeVisible();
  expect(
    screen.getByRole("link", { name: m.fee_decisions_open_named({ name: "Pembagian" }) }),
  ).toHaveAttribute("href", expect.stringContaining("/savings/payouts"));
  expect(screen.queryByText("Kosong")).toBeNull();
});

it("never asks for a topic the person cannot decide", async () => {
  const load = vi.fn<Load>();
  show([topic("Pembagian", load, false)]);
  expect(await screen.findByText("siap")).toBeVisible();
  expect(load).not.toHaveBeenCalled();
  expect(screen.queryByText(m.waiting_elsewhere())).toBeNull();
});

it("names what could not be read and still shows the rest", async () => {
  show([
    topic("Pembagian", async () => Promise.reject(new Error("down"))),
    topic("Mutasi", async () => ({ items: [1] })),
  ]);
  expect(await screen.findByRole("alert")).toHaveTextContent(
    m.waiting_unread({ topics: "Pembagian" }),
  );
  expect(screen.getByText("Mutasi")).toBeVisible();
});

it("says that nothing waits only after every topic was read", async () => {
  let finish = () => {};
  const slow = new Promise<{ items: unknown[] }>((resolve) => {
    finish = () => resolve({ items: [] });
  });
  show([topic("Pembagian", async () => ({ items: [] })), topic("Mutasi", () => slow)]);
  expect(await screen.findByText("siap")).toBeVisible();
  expect(screen.queryByText("kosong")).toBeNull();
  finish();
  expect(await screen.findByText("kosong")).toBeVisible();
});
