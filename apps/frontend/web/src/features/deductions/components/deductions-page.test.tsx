import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoDeductions } from "../hooks/demo-deductions";
import {
  canApproveDeductionAtDesk,
  previewDeductionBatch,
  validateDeductionAmount,
} from "../model/deduction-repository";
import { DeductionsDesk, DeductionsPage } from "./deductions-page";

afterEach(() => vi.unstubAllEnvs());

describe("deduction domain rules", () => {
  it("enforces whole rupiah integers, purpose ceiling, and class batch preview with skips", () => {
    const repo = demoDeductions();
    expect(validateDeductionAmount(125_000, 150_000)).toBeNull();
    expect(validateDeductionAmount(0, 150_000)).toBe("empty");
    expect(validateDeductionAmount(1000.25, 150_000)).toBe("non_integer");
    expect(validateDeductionAmount(150_001, 150_000)).toBe("exceeds_max");

    const preview = previewDeductionBatch(repo.students(), "class", undefined, 100_000);
    expect(preview.charged).toHaveLength(3);
    expect(preview.skipped).toHaveLength(2);
    expect(preview.total).toBe(300_000);
  });

  it("enforces maker-checker separation at the desk", () => {
    expect(
      canApproveDeductionAtDesk({ status: "pending", requester: "Sri Rahayu" }, "Sri Rahayu", true),
    ).toBe(false);
    expect(
      canApproveDeductionAtDesk(
        { status: "pending", requester: "Sri Rahayu" },
        "Andi Pratama",
        true,
      ),
    ).toBe(true);
  });
});

describe("DeductionsPage", () => {
  it("keeps live deductions truthfully gated when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<DeductionsPage viewerName="Andi Pratama" canCreate canApprove canCancel />);
    expect(screen.getByText(m.deduction_live())).toBeVisible();
    expect(screen.queryByText(m.deduction_request_action())).toBeNull();
  });

  it("blocks the requester from running guardian PIN and allows another staff member to approve", () => {
    const repo = demoDeductions();
    const { rerender } = render(
      <DeductionsDesk repository={repo} viewerName="Sri Rahayu" canCreate canApprove canCancel />,
    );

    fireEvent.click(screen.getByRole("button", { name: /Fikri Maulana/ }));
    expect(screen.getByText(m.deduction_same_requester_note())).toBeVisible();
    expect(screen.getByRole("button", { name: m.deduction_pin_action() })).toBeDisabled();

    rerender(
      <DeductionsDesk repository={repo} viewerName="Andi Pratama" canCreate canApprove canCancel />,
    );

    fireEvent.click(screen.getByRole("button", { name: m.deduction_pin_action() }));
    fireEvent.click(screen.getByRole("button", { name: m.deduction_pin_hand_device() }));
    const pinInput = screen.getByLabelText(m.deduction_pin_label());
    fireEvent.change(pinInput, { target: { value: repo.demoPinHint ?? "" } });
    expect(screen.getByText(m.deduction_balance_updated())).toBeVisible();
  });

  it("creates a class deduction batch showing skipped students before submission", () => {
    render(
      <DeductionsDesk
        repository={demoDeductions()}
        viewerName="Sri Rahayu"
        canCreate
        canApprove
        canCancel
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: m.deduction_request_action() }));
    expect(screen.getByText(m.deduction_form_skipped_heading({ count: 2 }))).toBeVisible();
    fireEvent.click(screen.getByRole("button", { name: m.deduction_form_submit({ count: 3 }) }));
    expect(screen.getByRole("button", { name: /Aisyah Putri/ })).toBeVisible();
  });
});
