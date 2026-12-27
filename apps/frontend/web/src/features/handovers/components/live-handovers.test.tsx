import { ApiError } from "@cendekia/api-client";
import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import { HandoversPage } from "./handovers-page";

const api = vi.hoisted(() => ({
  getBusinessDay: async () => ({ status: 200, data: { today: "2026-07-20" } }),
  listHandovers: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  correctHandoverDeposit: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  countHandover: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
}));
vi.mock("@cendekia/api-client/finance", () => api);

vi.mock("@cendekia/api-client/auth", () => ({
  getMyAccount: async () => ({ status: 200, data: { account: { staffId: "me" } } }),
}));

vi.mock("@cendekia/api-client/people", () => ({
  getStaff: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
}));
const row = {
  holderName: "Petugas contoh",
  id: "envelope",
  version: 3,
  businessDate: "2026-07-20",
  status: "open",
};
function open(canAct: boolean, data: object = row) {
  api.listHandovers.mockResolvedValue({ status: 200, data: { items: [data] } });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const root = createRootRoute({
    component: () => <HandoversPage unit="unit-a" canAct={canAct} canCorrect canResolve />,
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return client;
}

it("reads the unit's open handovers without offering readers a count", async () => {
  open(false);
  expect(await screen.findByText("Petugas contoh")).toBeVisible();
  expect(api.listHandovers).toHaveBeenCalledWith(
    { status: ["open", "disputed"] },
    { headers: { "X-Unit-ID": "unit-a" } },
  );
  expect(screen.queryByRole("button", { name: m.handover_compare() })).toBeNull();
});

it("submits a blind count with a version and a stable retry key", async () => {
  const client = open(true);
  api.countHandover.mockRejectedValueOnce(new Error("offline")).mockResolvedValueOnce({
    status: 200,
    data: { ...row, status: "closed", differenceAmount: 0 },
  });
  const amount = await screen.findByLabelText(m.handover_amount());
  fireEvent.change(amount, { target: { value: "10000" } });
  const button = screen.getByRole("button", { name: m.handover_compare() });
  fireEvent.click(button);
  await waitFor(() => expect(api.countHandover).toHaveBeenCalledTimes(1));
  const retry = await screen.findByRole("button", { name: m.cash_retry() });
  expect(amount).toHaveValue("10.000");
  api.listHandovers.mockResolvedValue({ status: 200, data: { items: [] } });
  await client.invalidateQueries({ queryKey: ["cash", "unit-a", "handovers"] });
  await waitFor(() => expect(client.isFetching()).toBe(0));
  expect(await screen.findByLabelText(m.handover_amount())).toHaveValue("10.000");
  expect(retry).toBeVisible();
  fireEvent.click(retry);
  expect(await screen.findByText(m.handover_match())).toBeVisible();
  expect(api.countHandover).toHaveBeenCalledWith(
    row.id,
    { countedAmount: 10000 },
    {
      headers: { "X-Unit-ID": "unit-a", "If-Match": '"3"', "Idempotency-Key": expect.any(String) },
    },
  );
  expect(api.countHandover.mock.calls[1]).toEqual(api.countHandover.mock.calls[0]);
});

it("reveals the shortage and correction actions only after a count", async () => {
  open(true, {
    ...row,
    status: "disputed",
    correctionLines: [{ depositLineId: "line-a", receiptNumber: "ST-001", amount: 485000 }],
    expectedAmount: 485000,
    differenceAmount: -10000,
    counts: [{ countedAmount: 475000, countedAt: "now" }],
  });
  expect(await screen.findByText(/Selisih Rp\s*10.000 kurang/)).toBeVisible();
  expect(await screen.findByRole("button", { name: m.cash_correct() })).toBeVisible();
  expect(screen.getByText(m.closing_count_recount())).toBeVisible();
  expect(screen.getByText(m.cash_resolve())).toBeVisible();
  api.correctHandoverDeposit.mockResolvedValue({ status: 200, data: row });
  const submit = screen.getByRole("button", { name: m.cash_correct() });
  expect(submit).toBeDisabled();
  fireEvent.click(screen.getByRole("combobox", { name: m.cash_line() }));
  fireEvent.click(await screen.findByRole("option", { name: /ST-001/ }));
  fireEvent.change(screen.getByLabelText(m.cash_actual()), { target: { value: "475000" } });
  fireEvent.change(screen.getByLabelText(m.cash_reason()), {
    target: { value: "Jumlah salah tulis" },
  });
  fireEvent.click(submit);
  await waitFor(() =>
    expect(api.correctHandoverDeposit).toHaveBeenCalledWith(
      row.id,
      { depositLineId: "line-a", correctAmount: 475000, reason: "Jumlah salah tulis" },
      expect.anything(),
    ),
  );
});
it("leaves only resolution after the business date", async () => {
  open(true, { ...row, status: "disputed", businessDate: "2026-07-19", counts: [] });
  expect(await screen.findByText(m.cash_resolve())).toBeVisible();
  expect(screen.queryByText(m.closing_count_recount())).toBeNull();
  expect(screen.queryByText(m.cash_correct())).toBeNull();
});

it.each(["createdBy", "holderStaffId"])("hides count and resolution from the %s", async (field) => {
  open(true, { ...row, status: "disputed", businessDate: "2026-07-20", [field]: "me" });
  expect(await screen.findByText("Petugas contoh")).toBeVisible();
  await waitFor(() => {
    expect(screen.queryByText(m.closing_count_recount())).toBeNull();
    expect(screen.queryByText(m.cash_resolve())).toBeNull();
  });
});

it.each(["createdBy", "holderStaffId"])(
  "hides blind count on an open envelope from the %s",
  async (field) => {
    open(true, { ...row, status: "open", businessDate: "2026-07-20", [field]: "me" });
    expect(await screen.findByText("Petugas contoh")).toBeVisible();
    await waitFor(() =>
      expect(screen.queryByRole("button", { name: m.handover_compare() })).toBeNull(),
    );
  },
);

it("sends once and rereads status before releasing a repeated 503", async () => {
  open(true);
  api.countHandover.mockReset().mockRejectedValue(new ApiError(503, "Unavailable"));
  const amount = await screen.findByLabelText(m.handover_amount());
  fireEvent.change(amount, { target: { value: "15000" } });
  const button = screen.getByRole("button", { name: m.handover_compare() });
  fireEvent.click(button);
  fireEvent.click(button);
  fireEvent.click(await screen.findByRole("button", { name: m.cash_retry() }));
  const cancel = await screen.findByRole("button", { name: "Batalkan" });
  expect(api.countHandover).toHaveBeenCalledTimes(2);
  expect(api.countHandover.mock.calls[0]).toEqual(api.countHandover.mock.calls[1]);
  api.listHandovers.mockClear();
  fireEvent.click(cancel);
  await waitFor(() => expect(button).toBeEnabled());
  expect(api.listHandovers).toHaveBeenCalledTimes(1);
});

it("shows awaiting-count wording instead of zero when a disputed expected amount is withheld", async () => {
  open(true, {
    ...row,
    status: "disputed",
    counts: [{ countedAmount: 475000, countedAt: "now" }],
  });
  expect(await screen.findByText(m.savings_movement_pending())).toBeVisible();
  expect(screen.queryByText(formatRupiah(0))).toBeNull();
});
