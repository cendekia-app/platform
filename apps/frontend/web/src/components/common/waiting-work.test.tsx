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
  key,
  shown,
  label: () => key,
  to: "/savings/payouts",
  load,
});

function show(topics: WaitingTopic[]) {
  const root = createRootRoute({
    component: () => (
      <>
        <WaitingWork unit="u1" title="Judul" failed="Gagal" queryKey={["t"]} topics={topics} />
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
  expect(screen.queryByText("Judul")).toBeNull();
});

it("says when the count could not be read, instead of showing nothing", async () => {
  show([topic("Pembagian", async () => Promise.reject(new Error("down")))]);
  expect(await screen.findByRole("alert")).toHaveTextContent("Gagal");
});
