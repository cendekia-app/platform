import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from "@tanstack/react-router";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import type { ReactNode } from "react";
import { expect, it, vi, beforeEach } from "vitest";

import { CustodyPage } from "./custody-page";
import { SavingsTasks } from "./savings-tasks";

const api = vi.hoisted(() => ({
  listReceipts: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  getHandover: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  createHandover: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  listCustodyAccounts: vi.fn<() => Promise<unknown>>(),
  listSavingsTasks: vi.fn<() => Promise<unknown>>(),
  createBankAccount: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
  listCashDifferences: vi.fn<() => Promise<unknown>>(),
  createShortageSettlement: vi.fn<(...args: unknown[]) => Promise<unknown>>(),
}));
vi.mock("@cendekia/api-client/finance", () => api);
const grants = {
  read: true,
  history: false,
  transfer: false,
  bank: false,
  settle: false,
  handover: false,
  staffBalances: false,
};
function show(node: ReactNode) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const root = createRootRoute({ component: () => <>{node}</> });
  const router = createRouter({ routeTree: root, history: createMemoryHistory() });
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>,
  );
  return client;
}
const page = (items: object[]) => ({ status: 200, data: { items } });
beforeEach(() => {
  vi.clearAllMocks();
  api.listCustodyAccounts.mockResolvedValue(
    page([
      { id: "a", kind: "safe", label: "Brankas", status: "active", balance: 500000 },
      { id: "b", kind: "staff", label: "Pemegang", status: "active", balance: 485000 },
    ]),
  );
});
it("shows the treasurer the safe without a staff balance or bank creation", async () => {
  show(<CustodyPage unit="school" grants={grants} />);
  expect(await screen.findByText("Brankas")).toBeVisible();
  expect(screen.getByText(formatRupiah(500000))).toBeVisible();
  expect(screen.queryByText(formatRupiah(485000))).toBeNull();
  expect(screen.queryByText(m.cash_bank_add())).toBeNull();
});
it("sends only the last four digits when a principal adds a bank", async () => {
  api.createBankAccount.mockResolvedValue({ status: 201, data: { id: "bank" } });
  show(<CustodyPage unit="school" grants={{ ...grants, bank: true }} />);
  fireEvent.click((await screen.findAllByRole("button", { name: m.cash_bank_add() }))[0]!);
  const last = await screen.findByLabelText(m.cash_last());
  expect(last).toHaveAttribute("maxlength", "4");
  fireEvent.change(last, { target: { value: "0012" } });
  fireEvent.change(screen.getByLabelText(m.cash_label()), { target: { value: "Sekolah" } });
  fireEvent.change(screen.getByLabelText(m.cash_bank()), { target: { value: "Bank Contoh" } });
  fireEvent.click(
    within(screen.getByRole("dialog")).getByRole("button", { name: m.cash_bank_add() }),
  );
  await waitFor(() =>
    expect(api.createBankAccount).toHaveBeenCalledWith(
      { label: "Sekolah", bankName: "Bank Contoh", accountNumberLast4: "0012" },
      expect.anything(),
    ),
  );
});
it("retains a settlement and reuses its version and key on retry", async () => {
  api.listCashDifferences.mockResolvedValue(
    page([{ id: "d", version: 4, outstandingAmount: 10000, businessDate: "2026-07-20" }]),
  );
  api.createShortageSettlement
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValueOnce({ status: 201, data: { id: "paid" } });
  show(<CustodyPage unit="school" grants={{ ...grants, settle: true }} />);
  fireEvent.click(await screen.findByRole("button", { name: m.cash_settle() }));
  const form = await screen.findByRole("dialog");
  fireEvent.change(screen.getByLabelText(m.cash_amount()), { target: { value: "5000" } });
  fireEvent.click(within(form).getByRole("button", { name: m.cash_settle() }));
  fireEvent.click(await screen.findByText(m.cash_retry()));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  expect(api.createShortageSettlement.mock.calls[1]).toEqual(
    api.createShortageSettlement.mock.calls[0],
  );
  expect(api.createShortageSettlement).toHaveBeenCalledWith(
    "d",
    { amount: 5000 },
    { headers: expect.objectContaining({ "If-Match": '"4"' }) },
  );
});
it("preserves task order and hides an uncounted amount", async () => {
  const kinds = ["handover_awaiting_count", "handover_disputed", "day_unclosed", "shortage_open"];
  api.listSavingsTasks.mockResolvedValue(
    page(
      kinds.map((kind, i) => ({
        kind,
        businessDate: "2026-07-20",
        since: "2026-07-20T07:00:00Z",
        amount: i === 0 ? 485000 : 10000,
      })),
    ),
  );
  show(<SavingsTasks unit="school" allowed />);
  expect(
    (await screen.findAllByRole("heading", { level: 2 })).map((node) => node.textContent),
  ).toEqual([
    m.cash_task_open(),
    m.cash_task_dispute(),
    m.cash_task_unclosed(),
    m.cash_task_shortage(),
  ]);
  expect(screen.queryByText(formatRupiah(485000))).toBeNull();
});
it("announces an empty task list", async () => {
  api.listSavingsTasks.mockResolvedValue(page([]));
  show(<SavingsTasks unit="school" allowed />);
  expect(await screen.findByText(m.cash_empty())).toBeVisible();
});
it("does not read tasks without a grant and renders NotFoundScreen once loaded", async () => {
  show(<SavingsTasks unit="school" allowed={false} />);
  expect(api.listSavingsTasks).not.toHaveBeenCalled();
  expect(await screen.findByRole("heading", { level: 1, name: m.not_found() })).toBeVisible();
});

it("shows a loading skeleton instead of NotFoundScreen while custody or task grants load", async () => {
  show(<CustodyPage unit="school" grants={{ ...grants, read: false }} loading />);
  expect(await screen.findByRole("heading", { level: 1, name: m.cash_title() })).toBeVisible();
  expect(screen.queryByRole("heading", { level: 1, name: m.not_found() })).toBeNull();
});

it("shows NotFoundScreen on CustodyPage once grants are loaded and denied", async () => {
  show(<CustodyPage unit="school" grants={{ ...grants, read: false }} loading={false} />);
  expect(await screen.findByRole("heading", { level: 1, name: m.not_found() })).toBeVisible();
});

it("shows a loading skeleton instead of NotFoundScreen while task grants load", async () => {
  show(<SavingsTasks unit="school" allowed={false} loading />);
  expect(await screen.findByRole("heading", { level: 1, name: m.cash_tasks() })).toBeVisible();
  expect(screen.queryByRole("heading", { level: 1, name: m.not_found() })).toBeNull();
});

it("keeps unfamiliar tasks visible", async () => {
  api.listSavingsTasks.mockResolvedValue(
    page([{ kind: "future_task", targetId: "future", since: "2026-07-20T07:00:00Z" }]),
  );
  show(<SavingsTasks unit="school" allowed />);
  expect(await screen.findByText("Tugas tabungan lainnya")).toBeVisible();
});

it("retains the settlement draft when the open list loses its row", async () => {
  api.listCashDifferences
    .mockResolvedValueOnce(
      page([{ id: "d", version: 4, outstandingAmount: 10000, businessDate: "2026-07-20" }]),
    )
    .mockResolvedValue(page([]));
  api.createShortageSettlement.mockRejectedValueOnce(new Error("offline"));
  const client = show(<CustodyPage unit="school" grants={{ ...grants, settle: true }} />);
  fireEvent.click(await screen.findByRole("button", { name: m.cash_settle() }));
  const form = await screen.findByRole("dialog");
  fireEvent.change(screen.getByLabelText(m.cash_amount()), { target: { value: "10000" } });
  fireEvent.click(within(form).getByRole("button", { name: m.cash_settle() }));
  await screen.findByText(m.cash_retry());
  await client.invalidateQueries({ queryKey: ["cash", "school", "shortages"] });
  await waitFor(() => expect(api.listCashDifferences).toHaveBeenCalledTimes(2));
  expect(await screen.findByLabelText(m.cash_amount())).toHaveValue("10.000");
  expect(screen.getByText(m.cash_retry())).toBeVisible();
});
it("shows awaiting-count wording instead of zero when a staff balance is omitted", async () => {
  api.listCustodyAccounts.mockResolvedValue(
    page([{ id: "b", kind: "staff", label: "Kas petugas", status: "active" }]),
  );
  show(<CustodyPage unit="school" grants={{ ...grants, staffBalances: true }} />);
  expect(await screen.findByText(m.savings_movement_pending())).toBeVisible();
  expect(screen.queryByText(formatRupiah(0))).toBeNull();
});

it("shows awaiting-count wording instead of zero when a disputed task amount is omitted", async () => {
  api.listSavingsTasks.mockResolvedValue(
    page([
      {
        kind: "handover_disputed",
        targetId: "h1",
        businessDate: "2026-07-20",
        since: "2026-07-20T07:00:00Z",
      },
    ]),
  );
  show(<SavingsTasks unit="school" allowed />);
  expect(await screen.findByText(m.savings_movement_pending())).toBeVisible();
  expect(screen.queryByText(formatRupiah(0))).toBeNull();
});

it("tracks a holder submission and groups counted class receipts without student details", async () => {
  const receipt = {
    issuedOn: "2026-07-20",
    channel: "collective",
    className: "Kelas 5B",
    studentName: "Contoh",
    lineStatus: "pending",
    currentStatus: "credited",
  };
  api.listReceipts.mockResolvedValue(
    page([receipt, receipt, { ...receipt, currentStatus: "pending" }]),
  );
  api.createHandover.mockResolvedValue({ status: 201, data: { id: "own" } });
  api.getHandover.mockResolvedValue({ status: 200, data: { status: "open" } });
  show(
    <CustodyPage
      unit="school"
      grants={{ ...grants, handover: true, readHandovers: true, readClassReceipts: true }}
    />,
  );
  const day = (await screen.findAllByText("Kelas 5B"))
    .map((name) => name.closest("li")?.textContent)
    .find((text) => text?.includes(m.cs_counted()));
  expect(day).toContain(m.cash_receipt_count({ count: 2 }));
  expect(screen.queryByText(/Contoh/)).toBeNull();
  fireEvent.click(await screen.findByText(m.cash_hand_over()));
  await waitFor(() =>
    expect(
      screen.getAllByRole("status").some((node) => node.textContent?.includes(m.cs_pending())),
    ).toBe(true),
  );
  expect(api.getHandover).toHaveBeenCalledWith("own", { headers: { "X-Unit-ID": "school" } });
});

it("names each holder so a treasurer can tell two drawers apart", async () => {
  api.listCustodyAccounts.mockResolvedValue(
    page([
      { id: "safe", kind: "safe", label: "Brankas", status: "active", balance: 0 },
      { id: "a", kind: "staff", label: "Kas petugas", holderName: "Guru Satu", status: "active" },
      { id: "b", kind: "staff", label: "Kas petugas", holderName: "Guru Dua", status: "active" },
    ]),
  );
  api.createHandover.mockResolvedValue({ status: 201, data: { id: "h" } });
  show(<CustodyPage unit="school" grants={{ ...grants, handover: true }} />);
  fireEvent.click(await screen.findByRole("button", { name: `${m.cash_hand_over()}, Guru Dua` }));
  await waitFor(() =>
    expect(api.createHandover).toHaveBeenCalledWith({ custodyAccountId: "b" }, expect.anything()),
  );
  expect(screen.getAllByText("Guru Satu").at(-1)).toBeVisible();
  expect(screen.queryByRole("button", { name: `${m.cash_hand_over()}, Guru Dua` })).toBeNull();
});

it("offers no handover when nothing is held", async () => {
  api.listCustodyAccounts.mockResolvedValue(
    page([{ id: "a", kind: "staff", label: "Kas petugas", status: "active", balance: 0 }]),
  );
  show(<CustodyPage unit="school" grants={{ ...grants, handover: true, staffBalances: true }} />);
  expect(await screen.findByText(m.cash_in_hand_none())).toBeVisible();
  expect(screen.queryByRole("button", { name: m.cash_hand_over() })).toBeNull();
});
