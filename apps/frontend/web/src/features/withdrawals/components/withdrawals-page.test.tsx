import { ApiError } from "@cendekia/api-client";
import { formatDateTime } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Repositories } from "~/api/repositories";
import { canVerifyAtDesk } from "~/components/desk/desk-request";
import { pinLockedText } from "~/lib/pin-lock";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoWithdrawals } from "../../../../mocks/demo/withdrawals";
import {
  validateWithdrawalAmount,
  type WithdrawalRepository,
} from "../model/withdrawal-repository";
import { WithdrawalsPage } from "./withdrawals-page";

const demoPin = "135790";

afterEach(() => {
  vi.restoreAllMocks();
  vi.useRealTimers();
});

function setup(overrides: Partial<WithdrawalRepository> = {}, canApprove = true) {
  const repository = { ...demoWithdrawals(), ...overrides };
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  client.setQueryData(["unit-time-zone", "unit-1"], "Asia/Jakarta");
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

const typePin = (pin: string) => {
  const dialog = screen.getByRole("dialog");
  for (const digit of pin) fireEvent.keyDown(dialog, { key: digit });
};

async function typeWrongPins(times: number): Promise<void> {
  if (!times) return;
  await waitFor(() => expect(screen.getByRole("button", { name: "1" })).not.toBeDisabled());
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

  it("still offers to record when the school policy cannot be read, without calling the limit unlimited", async () => {
    setup({ terms: () => Promise.reject(new ApiError(503, "Sibuk")) });
    fireEvent.click((await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0]!);
    fireEvent.change(await screen.findByLabelText(m.withdrawal_search_student()), {
      target: { value: "Bima" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Bima Pratama/ }));
    const limit = screen.getByText(m.withdrawal_limit()).parentElement!;
    expect(limit).toHaveTextContent(m.withdrawal_limit_unknown());
    expect(limit).not.toHaveTextContent(m.withdrawal_limit_none());
  });

  it("opens the newly recorded request even when the list refresh fails", async () => {
    const demo = demoWithdrawals();
    const list = vi
      .fn<WithdrawalRepository["list"]>((...args) => demo.list(...args))
      .mockResolvedValueOnce(await demo.list("unit-1"))
      .mockRejectedValue(new TypeError("network"));
    setup({ ...demo, list });
    fireEvent.click((await screen.findAllByRole("button", { name: m.withdrawal_record() }))[0]!);
    fireEvent.change(await screen.findByLabelText(m.withdrawal_search_student()), {
      target: { value: "Fikri" },
    });
    fireEvent.click(screen.getByRole("button", { name: /Fikri Maulana/ }));
    fireEvent.change(screen.getByLabelText(m.withdrawal_form_amount()), {
      target: { value: "20000" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_form_submit() }));
    fireEvent.click(await screen.findByRole("button", { name: m.withdrawal_open_request() }));
    expect(await screen.findByText(m.withdrawal_same_requester_note())).toBeVisible();
  });

  it("hands the device over only once the guardians are known", async () => {
    let arrive:
      | ((guardians: { id: string; name: string; authorityKnown: true }[]) => void)
      | undefined;
    setup({ guardians: () => new Promise((resolve) => (arrive = resolve)) });
    fireEvent.click(await screen.findByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
    const hand = screen.getByRole("button", { name: m.withdrawal_pin_hand_device() });
    expect(hand).toHaveAttribute("aria-disabled", "true");
    expect(screen.getByRole("button", { name: m.withdrawal_pin_decline() })).toHaveAttribute(
      "aria-disabled",
      "true",
    );
    await act(async () => arrive?.([{ id: "g-a", name: "Wali A", authorityKnown: true }]));
    await waitFor(() => expect(hand).not.toHaveAttribute("aria-disabled"));
    fireEvent.click(hand);
    expect(screen.getByText(m.withdrawal_pin_entry_title())).toBeVisible();
  });

  it("keeps the handed-off guardian fixed even if guardians refetch with a second guardian", async () => {
    const demo = demoWithdrawals();
    const guardians = vi
      .fn<WithdrawalRepository["guardians"]>()
      .mockResolvedValueOnce([{ id: "g-a", name: "Wali A", authorityKnown: true }])
      .mockResolvedValue([
        { id: "g-a", name: "Wali A", authorityKnown: true },
        { id: "g-b", name: "Wali B", authorityKnown: true },
      ]);
    const decide = vi
      .fn<WithdrawalRepository["decide"]>((...args) => demo.decide(...args))
      .mockRejectedValueOnce(
        new ApiError(
          422,
          "PIN salah",
          undefined,
          "https://cendekia.app/problems/pin-incorrect",
          [],
          [],
          undefined,
          4,
        ),
      );
    setup({ ...demo, guardians, decide });
    await openDesk(/Aisyah Putri/);
    typePin("000000");
    expect(await screen.findByText(m.withdrawal_pin_wrong({ left: 4 }))).toBeVisible();
    await waitFor(() => expect(guardians).toHaveBeenCalledTimes(2));
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_done_paid())).toBeVisible();
    expect(decide.mock.calls[1]![1].guardianId).toBe("g-a");
  });

  it("shows the server lockout retry time in the unit time zone via pinLockedText", async () => {
    const lockedUntil = "2026-12-23T07:31:00Z";
    const decide = vi
      .fn<WithdrawalRepository["decide"]>()
      .mockRejectedValueOnce(
        new ApiError(
          429,
          "PIN terkunci sementara",
          undefined,
          "https://cendekia.app/problems/pin-locked",
          [],
          [],
          lockedUntil,
        ),
      );
    const { client } = setup({ decide });
    client.setQueryData(["unit-time-zone", "unit-1"], "Asia/Makassar");
    await openDesk(/Aisyah Putri/);
    typePin("000000");
    expect(await screen.findByText(pinLockedText(lockedUntil, "Asia/Makassar"))).toBeVisible();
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

  it("keeps the key after an unknown outcome, blocks dismissal, and asks for the PIN again", async () => {
    const demo = demoWithdrawals();
    const decide = vi
      .fn<WithdrawalRepository["decide"]>((...args) => demo.decide(...args))
      .mockRejectedValueOnce(new ApiError(503, "Sibuk"));
    setup({ ...demo, decide });
    await openDesk(/Aisyah Putri/);
    // Shared 64 px masked keypad: no text input field for the PIN.
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.getByRole("button", { name: "1" }).className).toContain("h-16");
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_unknown_title())).toBeVisible();
    expect(screen.queryByText(m.withdrawal_done_paid())).toBeNull();
    // Dialog cannot be dismissed while outcome is unknown.
    fireEvent.keyDown(screen.getByRole("dialog"), { key: "Escape" });
    expect(screen.getByText(m.withdrawal_unknown_title())).toBeVisible();
    expect(screen.queryByRole("button", { name: m.withdrawal_pin_back() })).toBeNull();
    typePin(demoPin);
    expect(await screen.findByText(m.withdrawal_done_paid())).toBeVisible();
    expect(decide.mock.calls[1]![2]["Idempotency-Key"]).toBe(
      decide.mock.calls[0]![2]["Idempotency-Key"],
    );
  });

  it.each(["timeout", "hide"])(
    "forgets a partial withdrawal PIN and returns to review on %s",
    async (trigger) => {
      setup();
      await openDesk(/Aisyah Putri/);
      vi.useFakeTimers();
      typePin("123");
      expect(screen.getByText(m.family_pin_filled({ count: 3 }))).toBeInTheDocument();
      if (trigger === "hide") {
        vi.spyOn(document, "hidden", "get").mockReturnValue(true);
        fireEvent(document, new Event("visibilitychange"));
      } else {
        act(() => vi.advanceTimersByTime(60_000));
      }
      expect(screen.getByRole("button", { name: m.withdrawal_pin_hand_device() })).toBeVisible();
    },
  );

  it("renders withdrawal list, detail, and expiry times in the unit time zone (WITA)", async () => {
    const requestedAt = "2026-12-23T02:15:00Z";
    const expiresAt = "2026-12-23T08:00:00Z";
    const demo = demoWithdrawals();
    const list = async (unit: string) => {
      const page = await demo.list(unit);
      const items = [...page.items];
      if (items[0]) items[0] = { ...items[0], requestedAt, expiresAt };
      return { ...page, items };
    };
    const { client } = setup({ list });
    client.setQueryData(["unit-time-zone", "unit-1"], "Asia/Makassar");
    const witaRequested = formatDateTime(new Date(requestedAt), { timeZone: "Asia/Makassar" });
    const witaExpires = formatDateTime(new Date(expiresAt), { timeZone: "Asia/Makassar" });
    expect(await screen.findByText(witaRequested)).toBeInTheDocument();
    expect(witaRequested).toContain("10.15");
    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    expect(await screen.findByText(witaExpires)).toBeVisible();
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
