import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { demoSavingsAccounts } from "../hooks/demo-savings-accounts";
import type { SavingsAccountsRepository } from "../model/savings-accounts-repository";
import { AccountsPage, AccountsScreen } from "./accounts-page";

afterEach(() => vi.unstubAllEnvs());

describe("AccountsPage", () => {
  it("gates live list/history/passbook truthfully and supports single-account lookup", async () => {
    const getAccount = vi.fn<SavingsAccountsRepository["getAccount"]>().mockResolvedValue({
      id: "acc-live-1",
      nis: "2409999",
      name: "Siti Rahma",
      classCode: "5A",
      balance: 325000,
      spent: 0,
      last: "2026-07-15",
      status: "active",
      canteenLimit: 15000,
    });
    const liveRepo: SavingsAccountsRepository = {
      mode: "live",
      updatedAt: "",
      list: () => null,
      getAccount,
      getHistory: () => [],
      setStatus: () => [],
    };

    render(<AccountsScreen repository={liveRepo} unitId="unit-sd" canAct />);

    expect(screen.getByText(m.savings_accounts_live())).toBeVisible();
    expect(screen.queryByRole("table")).toBeNull();

    fireEvent.change(screen.getByLabelText(m.savings_accounts_lookup_label()), {
      target: { value: "acc-live-1" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.savings_accounts_lookup_submit() }));

    await waitFor(() => expect(screen.getByText("Siti Rahma")).toBeVisible());
    expect(getAccount).toHaveBeenCalledWith("acc-live-1", "unit-sd");
    expect(screen.getByText(formatRupiah(325000))).toBeVisible();
  });

  it("defaults to live mode when VITE_API_MOCK is false", () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    render(<AccountsPage canAct />);
    expect(screen.getByText(m.savings_accounts_live())).toBeVisible();
  });

  it("renders pantau lens overview with per-class balances and closing steps", () => {
    render(<AccountsScreen repository={demoSavingsAccounts()} lens="pantau" canAct={false} />);

    expect(screen.getByText(m.savings_accounts_overview_total())).toBeVisible();
    expect(
      screen.getByRole("table", { name: m.savings_accounts_overview_by_class() }),
    ).toBeVisible();
    expect(screen.getByText(m.savings_accounts_overview_closing())).toBeVisible();
  });

  it("filters accounts, opens passbook sheet, and allows freezing when writer submits a reason", () => {
    render(<AccountsScreen repository={demoSavingsAccounts()} lens="kelola" canAct />);

    fireEvent.change(screen.getByRole("textbox", { name: m.savings_accounts_search_by_class() }), {
      target: { value: "Aisyah" },
    });
    expect(screen.getByRole("button", { name: /Aisyah Putri/ })).toBeVisible();

    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    const sheet = within(screen.getByRole("dialog"));
    expect(sheet.getByText(formatRupiah(470000))).toBeVisible();

    fireEvent.click(sheet.getByRole("button", { name: m.savings_accounts_freeze() }));
    const dialogs = screen.getAllByRole("dialog");
    const freezeDialog = within(dialogs[dialogs.length - 1]!);
    const confirmButton = freezeDialog.getByRole("button", { name: m.savings_accounts_freeze() });
    expect(confirmButton).toBeDisabled();

    fireEvent.change(freezeDialog.getByLabelText(m.savings_accounts_reason_label()), {
      target: { value: "Kartu hilang saat istirahat" },
    });
    expect(confirmButton).toBeEnabled();
    fireEvent.click(confirmButton);

    expect(sheet.getByRole("button", { name: m.savings_accounts_reopen() })).toBeVisible();
    fireEvent.click(sheet.getByRole("button", { name: m.dialog_close() }));
    expect(screen.getByRole("tab", { name: /Beku\s*2/ })).toBeVisible();
  });

  it("hides freeze control in AccountSheet for read-only users", () => {
    render(<AccountsScreen repository={demoSavingsAccounts()} lens="kelola" canAct={false} />);
    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    const sheet = within(screen.getByRole("dialog"));
    expect(sheet.queryByRole("button", { name: m.savings_accounts_freeze() })).toBeNull();
  });
});
