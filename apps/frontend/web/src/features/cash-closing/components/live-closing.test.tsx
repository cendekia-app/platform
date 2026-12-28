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
import { it, expect, vi } from "vitest";

import { orderedDenominations, physicalCount } from "../model/live-count";
import { LiveClosing } from "./live-closing";
import { LockedBanner } from "./locked-banner";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["school"] }));
const api = vi.hoisted(() => ({
  getBusinessDay: vi.fn<() => Promise<unknown>>(),
  listDayCloses: vi.fn<() => Promise<unknown>>(),
  createDayClose: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  lockDayClose: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
}));
vi.mock("@cendekia/api-client/finance", () => api);
vi.mock("@cendekia/api-client/setting", () => ({
  listPolicies: async () => ({
    status: 200,
    data: {
      items: [
        {
          key: "finance.cash_denominations",
          value: {
            denominations: [
              { value: 5000, form: "note" },
              { value: 10000, form: "note" },
            ],
          },
        },
      ],
    },
  }),
}));

const date = "2026-07-20";
function renderDay(locked = false, safeStreams: string[] = []) {
  api.getBusinessDay.mockResolvedValue({
    status: 200,
    data: { today: date, todayLocked: locked, postingDate: "2026-07-21", safeStreams },
  });
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const root = createRootRoute({
    component: () => (locked ? <LockedBanner /> : <LiveClosing unit="school" canCount canLock />),
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return client;
}
it("counts notes and coins separately and rejects repeated denomination pairs", () => {
  const note = { value: 1000, form: "note" } as const;
  const coin = { value: 1000, form: "coin" } as const;
  expect(orderedDenominations([coin, note])).toEqual([note, coin]);
  expect(orderedDenominations([note, note])).toBeNull();
  expect(physicalCount([note, coin], { "note-1000": 2, "coin-1000": 3 }).total).toBe(5000);
});
it("keeps the ledger blind until save and requires a note for a short lock", async () => {
  const row = {
    businessDate: date,
    id: "close",
    version: 2,
    status: "counted",
    openingAmount: 500000,
    expectedAmount: 185000,
    countedAmount: 180000,
    differenceAmount: -5000,
    lines: [
      { kind: "handover_in", amount: 485000 },
      { kind: "safe_to_bank", amount: -800000 },
    ],
  };
  api.listDayCloses
    .mockResolvedValueOnce({ status: 200, data: { items: [] } })
    .mockResolvedValue({ status: 200, data: { items: [row] } });
  api.createDayClose.mockResolvedValue({ status: 201, data: row });
  api.lockDayClose.mockResolvedValue({ status: 200, data: { ...row, status: "locked" } });
  renderDay();
  const input = await screen.findByLabelText(
    m.closing_count_label_note({ value: formatRupiah(10000) }),
  );
  fireEvent.change(input, { target: { value: "18" } });
  expect(screen.queryByText(/185.000/)).toBeNull();
  expect(screen.getByText(/Total dihitung/)).toHaveTextContent("180.000");
  fireEvent.click(screen.getByText(m.closing_count_save()));
  expect(await screen.findByText(/185.000/)).toBeVisible();
  expect(screen.getByText(/485.000/)).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: m.closing_count_recount() }));
  expect(screen.queryByText(/185.000/)).toBeNull();
  expect(screen.queryByText(/485.000/)).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: m.account_cancel() }));
  const lock = screen.getByRole("button", { name: m.closing_finish_lock() });
  expect(lock).toBeDisabled();
  fireEvent.change(screen.getByLabelText(m.closing_review_note()), {
    target: { value: "Singkat" },
  });
  expect(lock).toBeDisabled();
  fireEvent.change(screen.getByLabelText(m.closing_review_note()), {
    target: { value: "Selisih uji coba" },
  });
  fireEvent.click(lock);
  await waitFor(() =>
    expect(api.lockDayClose).toHaveBeenCalledWith(
      "close",
      { note: "Selisih uji coba" },
      { headers: expect.objectContaining({ "If-Match": '"2"', "X-Unit-ID": "school" }) },
    ),
  );
});
it("counts fee money apart and needs a note when only that differs", async () => {
  const row = {
    businessDate: date,
    id: "close",
    version: 2,
    status: "counted",
    openingAmount: 0,
    expectedAmount: 10000,
    countedAmount: 10000,
    differenceAmount: 0,
    streams: [
      {
        stream: "fees",
        openingAmount: 0,
        expectedAmount: 250000,
        countedAmount: 240000,
        differenceAmount: -10000,
      },
    ],
  };
  api.createDayClose.mockReset();
  api.listDayCloses
    .mockReset()
    .mockResolvedValueOnce({ status: 200, data: { items: [] } })
    .mockResolvedValue({ status: 200, data: { items: [row] } });
  api.createDayClose.mockResolvedValue({ status: 201, data: row });
  renderDay(false, ["fees"]);
  const fees = await screen.findByLabelText(m.fee_stream_fees());
  const save = screen.getByRole("button", { name: m.closing_count_save() });
  fireEvent.change(fees, { target: { value: "240000" } });
  fireEvent.click(save);
  expect(await screen.findByText(m.closing_stream_unposted())).toBeVisible();
  expect(api.createDayClose).toHaveBeenCalledWith(
    expect.objectContaining({ streams: [{ stream: "fees", countedAmount: 240000 }] }),
    expect.anything(),
  );
  expect(screen.getByRole("button", { name: m.closing_finish_lock() })).toBeDisabled();
  expect(screen.getByLabelText(m.closing_review_note())).toBeRequired();
});
it("announces the server posting date on a locked day", async () => {
  renderDay(true);
  expect(await screen.findByText(m.closing_locked_banner({ date: "21 Juli 2026" }))).toBeVisible();
});

it("reconciles five notes and excludes denominations outside the policy", () => {
  const rows = [100000, 50000, 20000, 10000, 5000].map((value) => ({
    form: "note" as const,
    value,
  }));
  const counts = Object.fromEntries(rows.map(({ value }) => ["note-" + value, 1]));
  const count = physicalCount(rows, { ...counts, "note-75000": 1 });
  expect(count.total).toBe(185000);
  expect(count.items.map((d) => d.value)).toEqual(rows.map((d) => d.value));
});

it("shows readers that no count has been saved", async () => {
  api.getBusinessDay.mockResolvedValue({ status: 200, data: { today: date } });
  api.listDayCloses.mockResolvedValue({ status: 200, data: { items: [] } });
  const root = createRootRoute({
    component: () => <LiveClosing unit="school" canCount={false} canLock={false} />,
  });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  expect(await screen.findByText("Belum ada hitungan kas untuk tanggal ini.")).toBeVisible();
});

it("retains a lock note and retry across read failures and new versions", async () => {
  const row = {
    id: "close",
    version: 2,
    businessDate: date,
    status: "counted",
    openingAmount: 10000,
    expectedAmount: 10000,
    countedAmount: 5000,
    differenceAmount: -5000,
    lines: [],
  };
  api.listDayCloses
    .mockResolvedValueOnce({ status: 200, data: { items: [row] } })
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValue({
      status: 200,
      data: { items: [{ ...row, version: 3, status: "locked" }] },
    });
  api.lockDayClose.mockRejectedValueOnce(new Error("lost"));
  const client = renderDay();
  const note = await screen.findByLabelText(m.closing_review_note());
  fireEvent.change(note, { target: { value: "Selisih uji coba" } });
  fireEvent.click(screen.getByRole("button", { name: m.closing_finish_lock() }));
  await screen.findByText(m.cash_retry());
  async function refresh() {
    await client.invalidateQueries({ queryKey: ["cash", "school", "close"] });
    expect(await screen.findByLabelText(m.closing_review_note())).toHaveValue("Selisih uji coba");
    expect(screen.getByText(m.cash_retry())).toBeVisible();
  }
  await refresh();
  await refresh();
});

it("shows awaiting-count wording instead of zero when day close reconciliation is withheld before recount", async () => {
  api.listDayCloses.mockResolvedValue({
    status: 200,
    data: { items: [{ id: "close", version: 1, businessDate: date, status: "counted" }] },
  });
  renderDay();
  expect(await screen.findByText(m.closing_recon_withheld())).toBeVisible();
  expect(screen.queryByText(formatRupiah(0))).toBeNull();
  expect(await screen.findByRole("button", { name: m.closing_count_recount() })).toBeVisible();
  expect(screen.getByRole("button", { name: m.closing_finish_lock() })).toBeDisabled();
});
