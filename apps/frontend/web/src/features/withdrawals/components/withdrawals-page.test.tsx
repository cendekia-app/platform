import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoWithdrawals } from "../../../../mocks/demo/withdrawals";
import {
  canVerifyAtDesk,
  validateWithdrawalAmount,
  type WithdrawalRepository,
} from "../model/withdrawal-repository";
import { WithdrawalsPage } from "./withdrawals-page";

const demoPin = "135790";

afterEach(() => vi.restoreAllMocks());

function setup(overrides: Partial<WithdrawalRepository> = {}, canApprove = true) {
  const repository = { ...demoWithdrawals(), ...overrides };
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={{ withdrawals: repository } as unknown as Repositories}>
        <WithdrawalsPage unit="unit-1" canCreate canApprove={canApprove} canCancel />
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
  return { repository, client };
}

async function openDesk(name: RegExp) {
  fireEvent.click(await screen.findByRole("button", { name }));
  fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
  const hand = screen.getByRole("button", { name: m.withdrawal_pin_hand_device() });
  await screen.findByText(m.withdrawal_party_guardian(), { selector: "label" });
  fireEvent.click(hand);
}

const typePin = (pin: string) =>
  fireEvent.change(screen.getByLabelText(m.withdrawal_pin_label()), { target: { value: pin } });

async function typeWrongPins(times: number): Promise<void> {
  if (!times) return;
  await waitFor(() => expect(screen.getByLabelText(m.withdrawal_pin_label())).not.toBeDisabled());
  typePin("999999");
  const left = times - 1;
  await screen.findByText(
    left ? m.withdrawal_pin_wrong({ left }) : m.withdrawal_pin_locked_heading(),
  );
  return typeWrongPins(times - 1);
}

describe("withdrawal rules", () => {
  it("enforces whole rupiah, the limit and the balance", () => {
    expect(validateWithdrawalAmount(150_000, 470_000, 500_000)).toBeNull();
    expect(validateWithdrawalAmount(0, 470_000, 500_000)).toBe("empty");
    expect(validateWithdrawalAmount(12_500.5, 470_000, 500_000)).toBe("non_integer");
    expect(validateWithdrawalAmount(500_001, 800_000, 500_000)).toBe("exceeds_max");
    expect(validateWithdrawalAmount(480_000, 470_000, null)).toBe("exceeds_balance");
  });

  it("never lets the requester run the desk step", () => {
    expect(canVerifyAtDesk({ status: "pending", requestedByViewer: true }, true)).toBe(false);
    expect(canVerifyAtDesk({ status: "pending", requestedByViewer: false }, true)).toBe(true);
    expect(canVerifyAtDesk({ status: "approved", requestedByViewer: false }, true)).toBe(false);
    expect(canVerifyAtDesk({ status: "pending", requestedByViewer: false }, false)).toBe(false);
    expect(canVerifyAtDesk({ status: "pending", requestedByViewer: null }, true)).toBe(false);
  });
});

describe("WithdrawalsPage", () => {
  it("finds a student by class, shows balance and limit, and says who acts next after saving", async () => {
    const { repository } = setup();
    const create = vi.spyOn(repository, "create");
    fireEvent.click((await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0]!);
    const search = await screen.findByLabelText(m.withdrawal_search_student());
    fireEvent.change(search, { target: { value: "5A" } });
    fireEvent.click(screen.getByRole("button", { name: /Bima Pratama/ }));
    expect(screen.getByText(m.withdrawal_balance())).toBeVisible();

    // Saving stays enabled and says what is missing.
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_submit() }));
    expect(screen.getByText(m.withdrawal_need_amount())).toBeVisible();
    expect(create).not.toHaveBeenCalled();

    fireEvent.change(screen.getByLabelText(m.withdrawal_form_amount()), {
      target: { value: "100000" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_submit() }));
    expect(await screen.findByText(m.withdrawal_next_desk())).toBeVisible();
    expect(create.mock.calls[0]![1]).toHaveProperty("Idempotency-Key");
  });

  it("still offers to record when the school policy cannot be read", async () => {
    setup({ terms: () => Promise.reject(new ApiError(503, "Sibuk")) });
    expect(
      (await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0],
    ).toBeVisible();
  });

  it("retries a lost save with the same key and body", async () => {
    const demo = demoWithdrawals();
    const create = vi
      .fn<WithdrawalRepository["create"]>((...args) => demo.create(...args))
      .mockRejectedValueOnce(new TypeError("network"));
    setup({ create });
    fireEvent.click((await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0]!);
    fireEvent.change(await screen.findByLabelText(m.withdrawal_search_student()), {
      target: { value: "Fikri" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Fikri Maulana/ }));
    fireEvent.change(screen.getByLabelText(m.withdrawal_form_amount()), {
      target: { value: "20000" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_submit() }));
    fireEvent.click(await screen.findByRole("button", { name: m.cash_retry() }));
    await waitFor(() => expect(create).toHaveBeenCalledTimes(2));
    expect(create.mock.calls[1]).toEqual(create.mock.calls[0]);
  });

  it("keeps an unresolved save open, so the retry stays", async () => {
    const demo = demoWithdrawals();
    const create = vi
      .fn<WithdrawalRepository["create"]>((...args) => demo.create(...args))
      .mockRejectedValueOnce(new TypeError("network"));
    setup({ create });
    fireEvent.click((await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0]!);
    fireEvent.change(await screen.findByLabelText(m.withdrawal_search_student()), {
      target: { value: "Fikri" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Fikri Maulana/ }));
    fireEvent.change(screen.getByLabelText(m.withdrawal_form_amount()), {
      target: { value: "20000" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_submit() }));
    await screen.findByRole("button", { name: m.cash_retry() });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_cancel() }));
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(screen.getByRole("button", { name: m.cash_retry() })).toBeVisible();
  });

  it("shows the unchanged balance when the guardian refuses", async () => {
    setup();
    fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
    await screen.findByText(m.withdrawal_party_guardian(), { selector: "label" });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_decline() }));
    const after = screen.getByText(m.withdrawal_fact_balance_after()).parentElement!;
    expect(after).toHaveTextContent("470.000");
  });

  it("says when a guardian's authority cannot be seen", async () => {
    setup({
      guardians: async () => [{ id: "g1", name: "Wali Satu", authorityKnown: false }],
    });
    fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
    expect(await screen.findByText(m.withdrawal_authority_unknown())).toBeVisible();
  });

  it("offers no desk step without the permission", async () => {
    setup({}, false);
    fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
    expect(screen.getByRole("button", { name: m.withdrawal_cancel() })).toBeVisible();
    expect(screen.queryByRole("button", { name: m.withdrawal_pin_action() })).toBeNull();
  });

  it("refuses to send while offline", async () => {
    const demo = demoWithdrawals();
    const decide = vi.fn<WithdrawalRepository["decide"]>((...args) => demo.decide(...args));
    setup({ decide });
    await openDesk(/Aisyah Putri/);
    vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_offline())).toBeVisible();
    expect(decide).not.toHaveBeenCalled();
  });

  it("shows the receipt only after the server confirms, sends the version, and caches no PIN", async () => {
    const demo = demoWithdrawals();
    let release!: () => void;
    const gate = new Promise<void>((resolve) => (release = resolve));
    const decide = vi.fn<WithdrawalRepository["decide"]>(async (...args) => {
      await gate;
      return demo.decide(...args);
    });
    const { client } = setup({ ...demo, decide });
    await openDesk(/Aisyah Putri/);
    typePin(demoPin);
    expect(screen.queryByText(m.withdrawal_done_paid())).toBeNull();
    release();
    expect(await screen.findByText(m.withdrawal_done_paid())).toBeVisible();
    expect(screen.getByText(/-0412$/)).toBeVisible();
    expect(decide.mock.calls[0]![2]["If-Match"]).toBe('"1"');
    const cached = [
      ...client
        .getQueryCache()
        .getAll()
        .map((q) => [q.queryKey, q.state.data]),
      ...client
        .getMutationCache()
        .getAll()
        .map((mutation) => mutation.state.variables),
      Object.entries(localStorage),
      Object.entries(sessionStorage),
    ];
    expect(JSON.stringify(cached)).not.toContain(demoPin);
  });

  it("keeps the key after an unknown outcome and asks for the PIN again", async () => {
    const demo = demoWithdrawals();
    const decide = vi
      .fn<WithdrawalRepository["decide"]>((...args) => demo.decide(...args))
      .mockRejectedValueOnce(new ApiError(503, "Sibuk"));
    setup({ ...demo, decide });
    await openDesk(/Aisyah Putri/);
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_unknown_title())).toBeVisible();
    expect(screen.queryByText(m.withdrawal_done_paid())).toBeNull();
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_done_paid())).toBeVisible();
    expect(decide.mock.calls[1]![2]["Idempotency-Key"]).toBe(
      decide.mock.calls[0]![2]["Idempotency-Key"],
    );
  });

  it("finds out that a lost answer had gone through", async () => {
    const demo = demoWithdrawals();
    const decide = vi.fn<WithdrawalRepository["decide"]>(async (...args) => {
      await demo.decide(...args);
      throw new TypeError("network");
    });
    setup({ ...demo, decide });
    await openDesk(/Aisyah Putri/);
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_done_paid())).toBeVisible();
    expect(decide).toHaveBeenCalledTimes(1);
  });

  it("counts down a wrong PIN and locks after five", async () => {
    setup();
    await openDesk(/Nadia Kurnia/);
    typePin("000000");
    expect(await screen.findByText(m.withdrawal_pin_wrong({ left: 4 }))).toBeVisible();
    await typeWrongPins(4);
    expect(await screen.findByText(m.withdrawal_pin_locked_heading())).toBeVisible();
  });

  it("cancels only with a reason", async () => {
    const demo = demoWithdrawals();
    const cancel = vi.fn<WithdrawalRepository["cancel"]>((...args) => demo.cancel(...args));
    setup({ ...demo, cancel });
    fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_cancel() }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_cancel_confirm() }));
    expect(screen.getByText(m.withdrawal_cancel_reason_short())).toBeVisible();
    expect(cancel).not.toHaveBeenCalled();
    fireEvent.change(screen.getByLabelText(m.withdrawal_cancel_reason()), {
      target: { value: "Salah memilih siswa" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_cancel_confirm() }));
    expect(await screen.findByText(m.withdrawal_next_cancelled())).toBeVisible();
    expect(cancel.mock.calls[0]![2]).toHaveProperty("If-Match", '"1"');
  });
});
