import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoDeductions } from "../../../../mocks/demo/deductions";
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
    const print = vi.spyOn(window, "print").mockImplementation(() => {
      expect(document.body).toHaveClass("doc-printing");
      const receipt = document.querySelector("body > .doc-print");
      expect(receipt).toHaveTextContent("Fikri Maulana");
      expect(receipt).not.toHaveTextContent("Salsa Ramadhani");
    });
    fireEvent.click(screen.getByRole("button", { name: m.deduction_print_receipt() }));
    expect(print).toHaveBeenCalledOnce();
    expect(document.body).not.toHaveClass("doc-printing");
    print.mockRestore();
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
const click = (name: string | RegExp) => fireEvent.click(screen.getByRole("button", { name }));
const cancel = () => screen.getByRole("button", { name: m.deduction_cancel() });

it("authenticates a decline and keeps the dialog locked after reopening", () => {
  const repository = demoDeductions();
  render(
    <DeductionsDesk repository={repository} viewerName="Checker" canCreate canApprove canCancel />,
  );
  click(/Fikri Maulana/);
  click(m.deduction_pin_action());
  click(m.deduction_pin_hand_device());
  click(m.deduction_pin_decline());
  expect(screen.getByText(m.deduction_pin_decline_title())).toBeVisible();
  for (let i = 0; i < repository.maxPinAttempts; i++)
    fireEvent.change(screen.getByLabelText(m.deduction_pin_label()), {
      target: { value: "000000" },
    });
  fireEvent.click(screen.getByText(m.deduction_pin_close()));
  click(m.deduction_pin_action());
  expect(screen.getByText(m.deduction_pin_locked_heading())).toBeVisible();
  expect(screen.queryByLabelText(m.deduction_pin_label())).toBeNull();
  expect(repository.list()[0]?.status).toBe("pending");
});

it("requires a reason in the cancellation form", () => {
  const repository = demoDeductions();
  render(
    <DeductionsDesk repository={repository} viewerName="Checker" canCreate canApprove canCancel />,
  );
  fireEvent.click(screen.getByRole("button", { name: /Fikri Maulana/ }));
  fireEvent.click(cancel());
  expect(cancel()).toBeDisabled();
  fireEvent.change(screen.getByLabelText(m.deduction_cancel_reason()), {
    target: { value: "Duplicate" },
  });
  fireEvent.click(cancel());
  expect(repository.list()[0]?.cancelReason).toBe("Duplicate");
});
