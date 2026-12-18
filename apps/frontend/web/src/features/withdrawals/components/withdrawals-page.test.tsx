import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoWithdrawals } from "../hooks/demo-withdrawals";
import {
  balanceAfterWithdrawal,
  canVerifyAtDesk,
  remainingTransactionLimit,
  validateWithdrawalAmount,
} from "../model/withdrawal-repository";
import { WithdrawalsDesk, WithdrawalsPage } from "./withdrawals-page";

afterEach(() => vi.unstubAllEnvs());

describe("withdrawal domain rules", () => {
  it("enforces whole rupiah integers, transaction limits, and balance bounds", () => {
    expect(validateWithdrawalAmount(150_000, 470_000, 500_000)).toBeNull();
    expect(validateWithdrawalAmount(0, 470_000, 500_000)).toBe("empty");
    expect(validateWithdrawalAmount(12_500.5, 470_000, 500_000)).toBe("non_integer");
    expect(validateWithdrawalAmount(500_001, 800_000, 500_000)).toBe("exceeds_max");
    expect(validateWithdrawalAmount(480_000, 470_000, 500_000)).toBe("exceeds_balance");
    expect(remainingTransactionLimit(150_000, 500_000)).toBe(350_000);
    expect(balanceAfterWithdrawal({ balance: 470_000, amount: 150_000 })).toBe(320_000);
  });

  it("blocks the requester from running the guardian PIN step (maker-checker)", () => {
    expect(
      canVerifyAtDesk({ status: "pending", requester: "Andi Pratama" }, "Andi Pratama", true),
    ).toBe(false);
    expect(
      canVerifyAtDesk({ status: "pending", requester: "Andi Pratama" }, "Sri Rahayu", true),
    ).toBe(true);
    expect(
      canVerifyAtDesk({ status: "approved", requester: "Andi Pratama" }, "Sri Rahayu", true),
    ).toBe(false);
    expect(
      canVerifyAtDesk({ status: "pending", requester: "Andi Pratama" }, "Sri Rahayu", false),
    ).toBe(false);
  });
});

describe("WithdrawalsPage", () => {
  it("keeps live withdrawals truthfully gated when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<WithdrawalsPage viewerName="Sri Rahayu" canCreate canApprove canCancel />);
    expect(screen.getByText(m.withdrawal_live())).toBeVisible();
    expect(screen.queryByText(m.withdrawal_record())).toBeNull();
  });

  it("prevents the same requester from opening guardian PIN at the desk", () => {
    render(
      <WithdrawalsDesk
        repository={demoWithdrawals()}
        viewerName="Andi Pratama"
        canCreate
        canApprove
        canCancel
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    expect(screen.getByText(m.withdrawal_same_requester_note())).toBeVisible();
    expect(screen.getByRole("button", { name: m.withdrawal_pin_action() })).toBeDisabled();
  });

  it("approves a withdrawal via guardian PIN and displays the receipt preview", () => {
    const repo = demoWithdrawals();
    render(
      <WithdrawalsDesk repository={repo} viewerName="Sri Rahayu" canCreate canApprove canCancel />,
    );

    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_hand_device() }));

    const pinInput = screen.getByLabelText(m.withdrawal_pin_label());
    fireEvent.change(pinInput, { target: { value: "000000" } });
    expect(screen.getByText(m.withdrawal_pin_wrong({ left: 4 }))).toBeVisible();

    fireEvent.change(pinInput, { target: { value: repo.demoPinHint ?? "" } });
    expect(screen.getByText(m.withdrawal_receipt_heading())).toBeVisible();
    expect(screen.getByRole("button", { name: m.withdrawal_print_receipt() })).toBeVisible();
  });

  it("locks the PIN dialog after five failed attempts", () => {
    render(
      <WithdrawalsDesk
        repository={demoWithdrawals()}
        viewerName="Sri Rahayu"
        canCreate
        canApprove
        canCancel
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: /Nadia Kurnia/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_action() }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_pin_hand_device() }));

    const pinInput = screen.getByLabelText(m.withdrawal_pin_label());
    for (let attempt = 0; attempt < 5; attempt += 1) {
      fireEvent.change(pinInput, { target: { value: "999999" } });
    }
    expect(screen.getByText(m.withdrawal_pin_locked_heading())).toBeVisible();
  });

  it("filters by status and allows cancelling a pending withdrawal", () => {
    render(
      <WithdrawalsDesk
        repository={demoWithdrawals()}
        viewerName="Sri Rahayu"
        canCreate
        canApprove
        canCancel
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.withdrawal_cancel() }));
    expect(screen.queryByRole("button", { name: /Aisyah Putri/ })).toBeNull();

    fireEvent.click(screen.getByText(m.withdrawal_filter_closed()));
    expect(screen.getByRole("button", { name: /Aisyah Putri/ })).toBeVisible();
  });
});
