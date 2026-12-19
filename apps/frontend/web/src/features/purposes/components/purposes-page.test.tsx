import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoPurposes } from "../../../../mocks/demo/purposes";
import {
  activePurposesByUsage,
  isDuplicatePurposeName,
  isValidPurposeLimit,
} from "../model/purpose-repository";
import { PurposesCatalog, PurposesPage } from "./purposes-page";

afterEach(() => vi.unstubAllEnvs());

describe("purpose domain rules", () => {
  it("detects duplicate names case-insensitively and validates integer rupiah limits", () => {
    expect(isDuplicatePurposeName(" seragam olahraga ", ["Seragam olahraga"])).toBe(true);
    expect(isDuplicatePurposeName("Seragam batik", ["Seragam olahraga"])).toBe(false);
    expect(isValidPurposeLimit(undefined)).toBe(true);
    expect(isValidPurposeLimit(0)).toBe(true);
    expect(isValidPurposeLimit(150_000)).toBe(true);
    expect(isValidPurposeLimit(12_500.5)).toBe(false);
    expect(isValidPurposeLimit(-5000)).toBe(false);
  });

  it("orders active purposes by most used first", () => {
    const repo = demoPurposes();
    const active = activePurposesByUsage(repo.list());
    expect(active.map((item) => item.id)).toEqual(["kp-01", "kp-02", "kp-03", "kp-04"]);
  });
});

describe("PurposesPage", () => {
  it("keeps live purposes truthfully gated when mock mode is off", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<PurposesPage viewerName="Nur Fadilah" canPropose />);
    expect(screen.getByText(m.purpose_live())).toBeVisible();
    expect(screen.queryByText(m.purpose_propose_action())).toBeNull();
  });

  it("proposes a new purpose and blocks duplicate names in the demo catalog", () => {
    render(<PurposesCatalog repository={demoPurposes()} viewerName="Nur Fadilah" canPropose />);

    fireEvent.click(screen.getByRole("button", { name: m.purpose_propose_action() }));
    const nameInput = screen.getByLabelText(m.purpose_field_name());
    fireEvent.change(nameInput, { target: { value: "Seragam olahraga" } });
    expect(screen.getByText(m.purpose_field_name_duplicate())).toBeVisible();
    expect(screen.getByRole("button", { name: m.purpose_dialog_submit() })).toBeDisabled();

    fireEvent.change(nameInput, { target: { value: "Seragam batik" } });
    fireEvent.click(screen.getByRole("button", { name: m.purpose_dialog_submit() }));
    expect(screen.getByText("Seragam batik")).toBeVisible();
  });

  it("proposes status change for active purposes without deleting or renaming", () => {
    render(<PurposesCatalog repository={demoPurposes()} viewerName="Nur Fadilah" canPropose />);
    const deactivateButtons = screen.getAllByRole("button", {
      name: m.purpose_action_deactivate(),
    });
    expect(deactivateButtons.length).toBeGreaterThan(0);
    fireEvent.click(deactivateButtons[0]!);
    expect(screen.getAllByText(m.purpose_waiting_principal()).length).toBeGreaterThanOrEqual(3);
  });
});
