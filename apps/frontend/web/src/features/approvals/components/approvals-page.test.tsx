import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoSavingsRequests } from "../../../../mocks/demo/savings-requests";
import type { ApprovalItem, ApprovalKind, ApprovalRepository } from "../model/approval-repository";
import { ApprovalsPage } from "./approvals-page";

const everyKind: ApprovalKind[] = ["payment", "purpose", "correction"];

function setup(overrides: Partial<ApprovalRepository> = {}, kinds = everyKind) {
  const approvals = { ...demoSavingsRequests().approvals, ...overrides };
  const decide = vi.spyOn(approvals, "decide");
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(["unit-time-zone", "unit-1"], "Asia/Jakarta");
  render(
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={{ approvals } as unknown as Repositories}>
        <ApprovalsPage unit="unit-1" kinds={kinds} canDecidePolicies={false} />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return decide;
}

const payment: ApprovalItem = {
  kind: "payment",
  id: "p-1",
  purpose: "Seragam",
  amount: 50_000,
  held: 90_000,
  sourceLabel: "Brankas",
  recipient: "Konveksi",
  reference: "INV-1",
  requester: "Budi",
  requestedByViewer: false,
  requestedAt: "2026-12-20T02:00:00Z",
  version: 4,
};
const button = (name: string) => screen.getByRole("button", { name });
const open = async (name: RegExp) => fireEvent.click(await screen.findByRole("button", { name }));

it("approves a payment with its version and says what happens next", async () => {
  const decide = setup({ pending: async () => [payment], decide: async () => {} });
  await open(/Bayar Konveksi/);
  fireEvent.click(button(m.approvals_action_approve()));
  expect(await screen.findByText(m.approval_next_payment())).toBeInTheDocument();
  const [item, decision, headers] = decide.mock.calls[0]!;
  expect([item.id, decision]).toEqual(["p-1", { approve: true }]);
  expect(headers).toMatchObject({ "If-Match": expect.stringContaining("4") });
  expect(headers).toHaveProperty("Idempotency-Key");
});

it("sends a rejection only with a reason", async () => {
  const decide = setup();
  await open(/Koreksi setoran Fikri Maulana/);
  fireEvent.click(button(m.approvals_action_reject()));
  fireEvent.click(button(m.approval_reject_send()));
  expect(screen.getByText(m.approval_reason_short())).toBeInTheDocument();
  expect(decide).not.toHaveBeenCalled();
  fireEvent.change(screen.getByRole("textbox"), {
    target: { value: "Struk asli belum dilampirkan" },
  });
  fireEvent.click(button(m.approval_reject_send()));
  expect(await screen.findByText(m.approval_next_rejected())).toBeInTheDocument();
  expect(decide.mock.calls[0]![1]).toEqual({
    approve: false,
    reason: "Struk asli belum dilampirkan",
  });
});

it("leaves a person's own request to someone else", async () => {
  setup({ pending: async () => [{ ...payment, requestedByViewer: true }] });
  await open(/Bayar Konveksi/);
  expect(screen.getByText(m.approvals_same_proposer_note())).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: m.approvals_action_approve() })).toBeNull();
});

it("warns when the purpose no longer holds enough", async () => {
  setup({ pending: async () => [{ ...payment, held: 40_000 }] });
  await open(/Bayar Konveksi/);
  expect(screen.getByRole("alert")).toHaveTextContent(m.approval_payment_short());
});

it("keeps an unanswered decision open and repeats it with the same key", async () => {
  let calls = 0;
  const decide = setup({
    pending: async () => [payment],
    decide: async () => {
      calls += 1;
      if (calls === 1) throw new TypeError("network");
    },
  });
  await open(/Bayar Konveksi/);
  fireEvent.click(button(m.approvals_action_approve()));
  fireEvent.click(await screen.findByRole("button", { name: m.cash_retry() }));
  await waitFor(() => expect(decide).toHaveBeenCalledTimes(2));
  const keys = decide.mock.calls.map(
    (call) => (call[2] as Record<string, string>)["Idempotency-Key"],
  );
  expect(keys[0]).toBe(keys[1]);
});

it("shows only the kinds this person decides, and a way back from a failed load", async () => {
  const pending = vi
    .fn<ApprovalRepository["pending"]>()
    .mockRejectedValueOnce(new ApiError(500, "gagal"))
    .mockResolvedValue([]);
  setup({ pending }, ["purpose"]);
  fireEvent.click(await screen.findByRole("button", { name: "Muat ulang" }));
  expect(await screen.findByText(m.approvals_queue_empty())).toBeInTheDocument();
  expect(pending).toHaveBeenCalledWith("unit-1", ["purpose"]);
});
