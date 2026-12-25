import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import type {
  Correction,
  DepositEntry,
  DepositHistoryRepository,
  DepositLine,
} from "../model/deposit-history";
import { DepositHistoryPage } from "./deposit-history-page";

const deposit: DepositEntry = {
  id: "deposit-1",
  day: "2026-12-22",
  channel: "collective",
  className: "4A",
  savers: 2,
  total: 65_000,
  standing: 50_000,
  corrected: 1,
};
const lines: DepositLine[] = [
  {
    id: "line-1",
    receiptNumber: "S-01",
    student: "Siswa Satu",
    amount: 50_000,
    status: "credited",
  },
  { id: "line-2", receiptNumber: "S-02", student: "Siswa Dua", amount: 15_000, status: "voided" },
];
const correction: Correction = {
  id: "correction-1",
  student: "Siswa Satu",
  className: "4A",
  receiptNumber: "S-01",
  before: 50_000,
  after: 5_000,
  reason: "Kelebihan satu angka nol.",
  status: "pending",
  requester: "Guru Kelas",
  requestedByViewer: true,
  requestedAt: "2026-12-22T03:00:00Z",
  decidedAt: null,
  decisionReason: null,
  version: 3,
};

function setup(props: { canCorrect?: boolean; canReadCorrections?: boolean } = {}) {
  const repository = {
    deposits: vi.fn<DepositHistoryRepository["deposits"]>(() =>
      Promise.resolve({ items: [deposit] }),
    ),
    lines: vi.fn<DepositHistoryRepository["lines"]>(() => Promise.resolve(lines)),
    print: vi.fn<DepositHistoryRepository["print"]>(() => Promise.resolve()),
    corrections: vi.fn<DepositHistoryRepository["corrections"]>(() =>
      Promise.resolve({ items: [correction] }),
    ),
    correct: vi.fn<DepositHistoryRepository["correct"]>(() => Promise.resolve(correction)),
    cancelCorrection: vi.fn<DepositHistoryRepository["cancelCorrection"]>(() =>
      Promise.resolve({ ...correction, status: "cancelled" as const, version: 4 }),
    ),
  } satisfies DepositHistoryRepository;
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <DepositHistoryPage
        unit="unit-a"
        group="4A"
        repository={repository}
        canCorrect={props.canCorrect ?? true}
        canReadCorrections={props.canReadCorrections ?? true}
      />
    </QueryClientProvider>,
  );
  return repository;
}

const press = (name: string) => fireEvent.click(screen.getByRole("button", { name }));
const openDeposit = async () => {
  fireEvent.click(await screen.findByRole("button", { name: /65\.000/ }));
  await screen.findByText("Siswa Satu");
};

describe("deposit history", () => {
  it("shows what still counts beside the amount first recorded", async () => {
    setup();
    const row = await screen.findByRole("button", { name: /65\.000/ });
    expect(row).toHaveTextContent("50.000");
    expect(row).toHaveTextContent(m.correction_count({ count: 1 }));
  });
  it("corrects a line once the amount and the reason are right", async () => {
    const repository = setup();
    await openDeposit();
    // A voided line keeps its history and takes no second correction.
    expect(
      screen.queryByRole("button", { name: m.correction_line_action({ name: "Siswa Dua" }) }),
    ).toBeNull();
    press(m.correction_line_action({ name: "Siswa Satu" }));

    press(m.correction_submit());
    expect(screen.getByText(m.withdrawal_need_amount())).toBeVisible();
    const amount = screen.getByRole("textbox", { name: m.correction_amount() });
    fireEvent.change(amount, { target: { value: "50000" } });
    expect(screen.getByText(m.correction_err_same())).toBeVisible();
    fireEvent.change(amount, { target: { value: "5000" } });
    press(m.correction_submit());
    expect(screen.getByText(m.approval_reason_short())).toBeVisible();
    expect(repository.correct).not.toHaveBeenCalled();

    fireEvent.change(screen.getByRole("textbox", { name: m.approvals_fact_reason() }), {
      target: { value: "Kelebihan satu angka nol." },
    });
    press(m.correction_submit());
    expect(await screen.findByText(m.correction_next_pending())).toBeVisible();
    expect(repository.correct).toHaveBeenCalledWith(
      { depositLineId: "line-1", reason: "Kelebihan satu angka nol.", correctedAmount: 5_000 },
      expect.objectContaining({ "Idempotency-Key": expect.any(String) }),
    );
  });

  it("cancels a deposit without sending an amount", async () => {
    const repository = setup();
    await openDeposit();
    press(m.correction_line_action({ name: "Siswa Satu" }));
    fireEvent.click(screen.getByRole("radio", { name: m.correction_kind_cancel() }));
    fireEvent.change(screen.getByRole("textbox", { name: m.approvals_fact_reason() }), {
      target: { value: "Uangnya milik siswa lain." },
    });
    press(m.correction_submit());
    await waitFor(() => expect(repository.correct).toHaveBeenCalled());
    expect(repository.correct).toHaveBeenCalledWith(
      { depositLineId: "line-1", reason: "Uangnya milik siswa lain." },
      expect.anything(),
    );
  });

  it("asks before it drops a correction that was not sent", async () => {
    setup();
    await openDeposit();
    press(m.correction_line_action({ name: "Siswa Satu" }));
    fireEvent.change(screen.getByRole("textbox", { name: m.correction_amount() }), {
      target: { value: "5000" },
    });
    press(m.correction_back());
    expect(await screen.findByText(m.correction_discard())).toBeVisible();
  });

  it("lets the requester take back a correction that still waits", async () => {
    const repository = setup();
    fireEvent.click(screen.getByRole("tab", { name: m.correction_tab_corrections() }));
    fireEvent.click(await screen.findByRole("button", { name: /Siswa Satu/ }));
    press(m.correction_cancel());
    expect(repository.cancelCorrection).not.toHaveBeenCalled();
    press(m.correction_cancel_confirm());
    const sheet = within(screen.getByRole("dialog"));
    expect(await sheet.findByText(m.correction_next_cancelled())).toBeVisible();
    expect(repository.cancelCorrection).toHaveBeenCalledWith(
      "correction-1",
      expect.objectContaining({ "If-Match": expect.stringContaining("3") }),
    );
  });

  it("only shows deposits to someone who may not correct or read corrections", async () => {
    setup({ canCorrect: false, canReadCorrections: false });
    await openDeposit();
    expect(screen.queryByRole("button", { name: /^Koreksi/ })).toBeNull();
    expect(screen.queryByRole("tab")).toBeNull();
  });
});
