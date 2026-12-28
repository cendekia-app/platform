import type { CanteenStall, StallSaleForm } from "@cendekia/api-client/canteen";
import { onlineManager, QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, renderHook, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import type { ReactNode } from "react";
import { afterEach, beforeEach, expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { emptyCart, withQuantity } from "../model/cart";
import { useTill } from "./use-till";

const uuid = (last: number) => `0198c5f0-0000-4000-8000-00000000000${last}`;
const bread = { id: uuid(1), name: "Roti isi", price: 5000, learning: false };
const stall: CanteenStall = {
  id: uuid(2),
  name: "Kantin",
  outside: false,
  cashiers: [],
  menu: [bread],
  owed: 0,
  mine: true,
  version: 1,
};
const aisyah = { studentId: uuid(3), name: "Aisyah Putri", className: "7A", spendable: 20_000 };
const two = withQuantity(emptyCart, bread.id, 2);

type Sent = { key: string | null; form: StallSaleForm };
/** A school that remembers purchases by key, like the real one. `lose` drops the answer after recording. */
function school(limit = Infinity) {
  const sent: Sent[] = [];
  const recorded = new Map<string, StallSaleForm>();
  const state = { lose: false };
  server.use(
    http.get("*/canteen/stalls/*/buyers", () => HttpResponse.json({ items: [aisyah] })),
    http.post("*/canteen/stalls/*/sales", async ({ request }) => {
      const key = request.headers.get("Idempotency-Key") ?? "";
      const form = (await request.json()) as StallSaleForm;
      sent.push({ key, form });
      if (!recorded.has(key) && form.total > limit)
        return HttpResponse.json(
          {
            status: 422,
            type: "https://cendekia.app/problems/balance-short",
            title: "Saldo tidak cukup",
          },
          { status: 422, headers: { "Content-Type": "application/problem+json" } },
        );
      if (!recorded.has(key)) recorded.set(key, form);
      if (state.lose) return HttpResponse.error();
      return HttpResponse.json(
        { id: uuid(4), buyer: { ...aisyah, spendable: 10_000 }, amount: form.total, late: false },
        { status: 201 },
      );
    }),
  );
  return { sent, recorded, state };
}

const open = () => {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return renderHook(() => useTill("school", stall, "sari"), {
    wrapper: ({ children }: { children: ReactNode }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  });
};

beforeEach(() => localStorage.clear());
afterEach(() => onlineManager.setOnline(true));

it("sells at once while there is a connection, and says why a purchase was refused", async () => {
  const { sent } = school(10_000);
  const { result } = open();
  await waitFor(() => expect(result.current.buyers.data).toBeDefined());
  let sold: unknown;
  await act(async () => {
    sold = await result.current.sell(aisyah, two);
  });
  expect(sold).toMatchObject({ amount: 10_000, kept: false, buyer: { spendable: 10_000 } });
  expect(sent[0]?.form.soldAt).toBeUndefined();
  expect(result.current.buyers.data?.items[0]?.spendable).toBe(10_000);
  await act(async () => {
    sold = await result.current.sell(aisyah, withQuantity(emptyCart, bread.id, 3));
  });
  expect(sold).toBeUndefined();
  expect(result.current.refusal).toBe("Saldo tidak cukup");
  expect(result.current.waiting).toEqual([]);
});

it("keeps selling without a connection and sends every purchase once it is back", async () => {
  const { recorded } = school();
  const { result, unmount } = open();
  act(() => onlineManager.setOnline(false));
  await act(async () => {
    expect(await result.current.sell(aisyah, two)).toMatchObject({ kept: true });
    await result.current.sell(aisyah, withQuantity(emptyCart, bread.id, 1));
  });
  expect(result.current.queued).toBe(2);
  expect(recorded.size).toBe(0);
  // The page was closed and opened again before the connection came back.
  unmount();
  const again = open();
  await waitFor(() => expect(again.result.current.queued).toBe(2));
  act(() => onlineManager.setOnline(true));
  await waitFor(() => expect(again.result.current.queued).toBe(0));
  expect([...recorded.values()].map(({ total, soldAt }) => [total, !!soldAt])).toEqual([
    [10_000, true],
    [5000, true],
  ]);
  expect(localStorage).toHaveLength(0);
});

it("sends a purchase again under its key when the answer got lost, so it is recorded once", async () => {
  const { sent, recorded, state } = school();
  state.lose = true;
  const { result } = open();
  await act(async () => {
    expect(await result.current.sell(aisyah, two)).toMatchObject({ kept: true });
  });
  expect(result.current.offline).toBe(true);
  state.lose = false;
  act(() => onlineManager.setOnline(false));
  act(() => onlineManager.setOnline(true));
  await waitFor(() => expect(result.current.queued).toBe(0));
  expect(sent.length).toBeGreaterThan(1);
  expect(new Set(sent.map(({ key }) => key)).size).toBe(1);
  expect(recorded.size).toBe(1);
  expect(result.current.offline).toBe(false);
});

it("keeps a refused purchase with its reason until the cashier sends it again or drops it", async () => {
  const { recorded } = school(5000);
  const { result } = open();
  act(() => onlineManager.setOnline(false));
  await act(async () => {
    await result.current.sell(aisyah, two);
    await result.current.sell(aisyah, withQuantity(emptyCart, bread.id, 1));
  });
  act(() => onlineManager.setOnline(true));
  await waitFor(() => expect(result.current.queued).toBe(0));
  // One that was refused does not stop the one after it.
  expect([...recorded.values()].map(({ total }) => total)).toEqual([5000]);
  const [refused] = result.current.waiting;
  expect(refused).toMatchObject({ refused: "Saldo tidak cukup", buyer: { name: "Aisyah Putri" } });
  if (!refused) return;
  school();
  act(() => result.current.retry(refused));
  await waitFor(() => expect(result.current.waiting).toEqual([]));
});
