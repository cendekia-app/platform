import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoPurposePayments } from "../hooks/demo-purpose-payments";
import {
  nextPaymentCode,
  shortUnitName,
  validatePaymentAmount,
} from "../model/purpose-payment-repository";
import { PurposePaymentsDesk, PurposePaymentsPage } from "./purpose-payments-page";

afterEach(() => vi.unstubAllEnvs());

describe("purpose payment domain rules", () => {
  it("validates whole rupiah amounts against the payable balance", () => {
    expect(validatePaymentAmount(0, 1_000_000)).toBe("empty");
    expect(validatePaymentAmount(-50_000, 1_000_000)).toBe("empty");
    expect(validatePaymentAmount(100.5, 1_000_000)).toBe("non_integer");
    expect(validatePaymentAmount(Number.NaN, 1_000_000)).toBe("non_integer");
    expect(validatePaymentAmount(1_000_001, 1_000_000)).toBe("exceeds_payable");
    expect(validatePaymentAmount(1_000_000, 1_000_000)).toBeNull();
  });

  it("increments payment codes and normalizes unit short names", () => {
    const repo = demoPurposePayments("SD Harapan Mandiri");
    expect(nextPaymentCode(repo.listPayments())).toBe("BK-0045");
    expect(shortUnitName("SD Harapan Mandiri")).toBe("Harapan Mandiri");
    expect(shortUnitName("SMP Bina Bangsa")).toBe("Bina Bangsa");
    expect(shortUnitName(null)).toBe("Bina Bangsa");
  });
});

describe("PurposePaymentsPage", () => {
  it("keeps live purpose payments truthfully gated when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<PurposePaymentsPage unitName="SD Bina Bangsa" viewerName="Sri Rahayu" canCreate />);
    expect(screen.getByText(m.purpose_payment_live())).toBeVisible();
    expect(screen.queryByText(m.purpose_payment_month_title())).toBeNull();
  });

  it("renders seeded payments with dynamic unit scoping and status badges", () => {
    render(
      <PurposePaymentsDesk
        repository={demoPurposePayments("SD Bina Bangsa")}
        viewerName="Sri Rahayu"
        canCreate
      />,
    );

    expect(screen.getByText("BK-0044")).toBeVisible();
    expect(screen.getByText("Koperasi Bina Bangsa")).toBeVisible();
    expect(screen.getByText("Faktur KOP/11/0192")).toBeVisible();
    expect(screen.getByText(formatRupiah(2_750_000))).toBeVisible();
    expect(screen.getByText(m.purpose_payment_status_pending())).toBeVisible();
    expect(screen.getByText(m.purpose_payment_status_paid())).toBeVisible();
    expect(screen.getByText(m.purpose_payment_status_rejected())).toBeVisible();
  });

  it("validates over-balance amounts and records a new pending purpose payment", () => {
    render(
      <PurposePaymentsDesk
        repository={demoPurposePayments("SD Bina Bangsa")}
        viewerName="Sri Rahayu"
        canCreate
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: m.purpose_payment_record() }));
    const dialog = screen.getByRole("dialog");

    const amountInput = within(dialog).getByLabelText(m.purpose_payment_field_amount());
    const recipientInput = within(dialog).getByPlaceholderText(
      m.purpose_payment_field_recipient_placeholder(),
    );
    const referenceInput = within(dialog).getByPlaceholderText(
      m.purpose_payment_field_reference_placeholder(),
    );
    const submitButton = within(dialog).getByRole("button", {
      name: m.purpose_payment_submit(),
    });

    expect(submitButton).toBeDisabled();

    fireEvent.change(amountInput, { target: { value: "4000000" } });
    fireEvent.change(recipientInput, { target: { value: "CV Konveksi Nusantara" } });
    fireEvent.change(referenceInput, { target: { value: "INV-2026-88" } });
    expect(
      within(dialog).getByText(
        m.purpose_payment_err_exceeds({
          purpose: "seragam olahraga",
          balance: formatRupiah(3_250_000),
        }),
      ),
    ).toBeVisible();
    expect(submitButton).toBeDisabled();

    fireEvent.change(amountInput, { target: { value: "500000" } });
    expect(submitButton).toBeEnabled();
    fireEvent.click(submitButton);

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(screen.getByText("BK-0045")).toBeVisible();
    expect(screen.getByText("CV Konveksi Nusantara")).toBeVisible();
    expect(screen.getByText("INV-2026-88")).toBeVisible();
    expect(screen.getByText(formatRupiah(500_000))).toBeVisible();
  });
});
