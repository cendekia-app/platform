import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";

import type { dispatch } from "../api/journeys";
import { RidersPage } from "./riders-page";

type Dispatch = ReturnType<typeof dispatch>;
const api = vi.hoisted(() => ({
  riders: vi.fn<Dispatch["riders"]>(),
  plans: vi.fn<Dispatch["plans"]>(),
  preview: vi.fn<Dispatch["preview"]>(),
  issue: vi.fn<Dispatch["issue"]>(),
}));
vi.mock("../api/journeys", () => ({ dispatch: () => api }));
const roster = (...ids: string[]) => ({
  items: [{ id: "north", label: "Utara", version: 7, pupils: ids.map((id) => ({ id, name: id })) }],
});
const key = ["transport", "school", "riders"];
beforeEach(() => {
  vi.resetAllMocks();
  api.riders.mockResolvedValue(roster("A", "B"));
  api.plans.mockResolvedValue([
    {
      id: "fee",
      title: "Bus",
      kind: "activity",
      amount: 3000,
      createdAt: "2026-12-28T00:00:00Z",
      feeCode: "T",
      schedule: { opensOn: "2027-01-01", closesOn: "2027-01-31" },
      schoolYearId: "year",
      status: "published",
      version: 1,
    },
  ]);
  api.preview.mockResolvedValue({
    ready: true,
    alreadyBilledCount: 0,
    chunkCount: 1,
    eligibleOn: "2027-01-01",
    expiresAt: "2027-01-01T08:20:00Z",
    notEligibleCount: 0,
    previewDigest: "digest",
    processingRefusedCount: 0,
    dueOn: "2027-01-10",
    rows: [],
    totalEligibleCount: 2,
    totalNetAmount: 6000,
    previewId: "prior",
  });
});
async function prepare() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RidersPage unit="school" issue />
    </QueryClientProvider>,
  );
  fireEvent.click(await screen.findByRole("button", { name: m.trs_plan() }));
  fireEvent.click(await screen.findByRole("option", { name: /Bus/ }));
  fireEvent.click(screen.getByRole("button", { name: m.trs_preview() }));
  fireEvent.click(await screen.findByRole("button", { name: m.trs_issue() }));
  await screen.findByRole("dialog");
  return client;
}
it("clears the confirmation after a refresh replaces one rider without a new route version", async () => {
  const client = await prepare();
  await act(async () => {
    client.setQueryData(key, roster("A", "C"));
  });
  expect(await screen.findByText(m.trs_stale())).toBeVisible();
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(screen.queryByRole("button", { name: m.trs_issue() })).toBeNull();
  await act(async () => {
    client.setQueryData(key, roster("A", "B"));
  });
  expect(screen.queryByRole("button", { name: m.trs_issue() })).toBeNull();
});
it("explains the change when no riders remain", async () => {
  const client = await prepare();
  await act(async () => {
    client.setQueryData(key, roster());
  });
  expect(await screen.findByText(m.trs_stale())).toBeVisible();
  expect(screen.queryByRole("dialog")).toBeNull();
  expect(screen.queryByRole("button", { name: m.trs_preview() })).toBeNull();
});
it("checks the exact selection again at issue time", async () => {
  await prepare();
  api.riders.mockResolvedValue(roster("A", "C"));
  fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: m.trs_issue() }));
  expect(await screen.findByText(m.trs_stale())).toBeVisible();
  expect(api.issue).not.toHaveBeenCalled();
  expect(screen.queryByRole("dialog")).toBeNull();
});
it("keeps a preview if the same riders only change order", async () => {
  const client = await prepare();
  await act(async () => {
    client.setQueryData(key, roster("B", "A"));
  });
  expect(screen.getByRole("dialog")).toBeVisible();
});
