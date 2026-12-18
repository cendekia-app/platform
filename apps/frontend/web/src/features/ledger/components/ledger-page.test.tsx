import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoLedger } from "../hooks/demo-ledger";
import { LedgerBoard, LedgerPage } from "./ledger-page";

afterEach(() => vi.unstubAllEnvs());

describe("LedgerPage", () => {
  it("gates live mode truthfully without fake rows or export actions", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<LedgerPage canAct />);

    expect(screen.getByText(m.ledger_live())).toBeVisible();
    expect(screen.queryByRole("table")).toBeNull();
    expect(screen.queryByRole("button", { name: new RegExp(m.kit_export()) })).toBeNull();
  });

  it("renders reconciled KPI figures, filters by kind, and exposes export menu", () => {
    render(<LedgerBoard repository={demoLedger()} canAct={false} />);

    expect(screen.getByRole("heading", { name: m.nav_ledger() })).toBeVisible();
    expect(screen.getByRole("button", { name: new RegExp(m.kit_export()) })).toBeVisible();

    const rowsBefore = screen.getAllByRole("row");
    expect(rowsBefore.length).toBeGreaterThan(10);

    fireEvent.click(screen.getByRole("tab", { name: new RegExp(m.ledger_kind_withdrawal()) }));
    const rowsAfter = screen.getAllByRole("row");
    // 1 header row + 2 withdrawal rows
    expect(rowsAfter).toHaveLength(3);
  });

  it("opens the account overlay and hides reversal controls for read-only users", () => {
    render(<LedgerBoard repository={demoLedger()} canAct={false} />);

    fireEvent.click(screen.getByRole("button", { name: /Setoran Farhan Hidayat/ }));
    const sheet = within(screen.getByRole("dialog"));
    expect(sheet.getByText("TX-2227")).toBeVisible();
    expect(sheet.getByText("Meja tabungan")).toBeVisible();
    expect(sheet.getByText(m.ledger_append_only_note())).toBeVisible();
    expect(sheet.queryByRole("button", { name: m.ledger_reverse_submit() })).toBeNull();
  });

  it("records an append-only reversing entry when writer submits a reason", () => {
    render(<LedgerBoard repository={demoLedger()} canAct />);

    fireEvent.click(screen.getByRole("button", { name: /Setoran Farhan Hidayat/ }));
    const sheet = within(screen.getByRole("dialog"));

    // Empty reason shows validation error
    fireEvent.click(sheet.getByRole("button", { name: m.ledger_reverse_submit() }));
    expect(sheet.getByText(m.ledger_reverse_reason_required())).toBeVisible();

    fireEvent.change(sheet.getByLabelText(m.ledger_reverse_reason()), {
      target: { value: "Salah nominal meja" },
    });
    fireEvent.click(sheet.getByRole("button", { name: m.ledger_reverse_submit() }));

    // Reversal entry is appended and original remains visible
    expect(screen.getByRole("button", { name: /Koreksi balik TX-2227/ })).toBeVisible();
    expect(screen.getByRole("button", { name: /Setoran Farhan Hidayat/ })).toBeVisible();
  });
});
