import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoApprovals } from "../hooks/demo-approvals";
import { canDecideApproval, isValidDecision } from "../model/approval-repository";
import { ApprovalsInbox, ApprovalsPage } from "./approvals-page";

afterEach(() => vi.unstubAllEnvs());

describe("approval domain rules", () => {
  it("enforces maker-checker separation and requires a reason for rejections", () => {
    expect(canDecideApproval({ proposer: "Sri Rahayu" }, "Sri Rahayu", true)).toBe(false);
    expect(canDecideApproval({ proposer: "Sri Rahayu" }, "Kepala Sekolah", true)).toBe(true);
    expect(canDecideApproval({ proposer: "Sri Rahayu" }, "Kepala Sekolah", false)).toBe(false);

    expect(isValidDecision("approved")).toBe(true);
    expect(isValidDecision("rejected")).toBe(false);
    expect(isValidDecision("rejected", "   ")).toBe(false);
    expect(isValidDecision("rejected", "Melebihi saldo keperluan")).toBe(true);
  });
});

describe("ApprovalsPage", () => {
  it("keeps live approvals truthfully gated when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<ApprovalsPage viewerName="Kepala Sekolah" canApprove />);
    expect(screen.getByText(m.approvals_live())).toBeVisible();
    expect(screen.queryByText(m.approvals_queue_title())).toBeNull();
  });

  it("blocks the proposer from deciding their own submission", () => {
    render(<ApprovalsInbox repository={demoApprovals()} viewerName="Sri Rahayu" canApprove />);
    expect(screen.getByText(m.approvals_same_proposer_note())).toBeVisible();
    expect(screen.getByRole("button", { name: m.approvals_action_approve() })).toBeDisabled();
    expect(screen.getByRole("button", { name: m.approvals_action_reject() })).toBeDisabled();
  });

  it("switches across payments, purposes, and policies tabs and requires a reason to reject", () => {
    render(<ApprovalsInbox repository={demoApprovals()} viewerName="Kepala Sekolah" canApprove />);

    fireEvent.click(screen.getByRole("button", { name: m.approvals_action_approve() }));
    expect(screen.getByText(m.approvals_status_approved())).toBeVisible();

    fireEvent.click(screen.getByText(m.approvals_tab_purposes()));
    expect(screen.getAllByText(/Iuran kegiatan Pramuka/).length).toBeGreaterThan(0);

    fireEvent.click(screen.getByText(m.approvals_tab_documents()));
    expect(screen.getAllByText("Undangan rapat komite semester genap").length).toBeGreaterThan(0);

    fireEvent.click(screen.getByText(m.approvals_tab_policies()));
    expect(screen.getAllByText("Batas penarikan per transaksi").length).toBeGreaterThan(0);

    fireEvent.click(screen.getByRole("button", { name: m.approvals_action_reject() }));
    const confirmReject = screen.getByRole("button", {
      name: m.approvals_action_reject_confirm(),
    });
    expect(confirmReject).toBeDisabled();

    fireEvent.change(screen.getByLabelText(m.approvals_reject_reason_label()), {
      target: { value: "Tunggu rapat komite." },
    });
    expect(confirmReject).toBeEnabled();
    fireEvent.click(confirmReject);
    expect(screen.getByText(m.approvals_status_rejected())).toBeVisible();
  });
});
