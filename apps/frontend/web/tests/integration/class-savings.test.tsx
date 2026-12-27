import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { historyTable, recapTable } from "~/features/class-savings/model/class-reports";
import { liveSavingsAccountsApi } from "~/features/savings-accounts";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

function fixture() {
  const store = createDemoStore(scenario.tenants[0]!);
  const repositories = createDemoRepositories(store);
  const units = store.read().units;
  const sd = units.find((u) => u.key === "sd")!;
  const data = repositories.classSavings!.snapshot(sd.id)!;
  return { repositories, sd, data, units };
}

describe("class savings", () => {
  it("searches the roll, sorts whole balances and leaves an empty result recoverable", async () => {
    const { repositories, sd, data } = fixture();
    renderApp("/class-savings/balances?unit=" + sd.id, repositories);
    const input = await screen.findByRole("textbox", { name: m.cs_search() }, { timeout: 5000 });
    expect(screen.getByRole("button", { name: m.cs_print() })).toBeInTheDocument();
    fireEvent.click(screen.getByRole("tab", { name: m.cs_largest() }));
    const first = screen.getAllByRole("row")[1]!;
    expect(within(first).getAllByRole("cell").at(-1)).toHaveTextContent(
      formatRupiah(Math.max(...data.students.map((s) => s.balance))),
    );
    fireEvent.click(screen.getByRole("tab", { name: m.cs_quiet() }));
    expect(within(screen.getAllByRole("row")[1]!).getByText(m.cs_not_yet())).toBeInTheDocument();
    fireEvent.change(input, { target: { value: "zzz-000" } });
    expect(screen.getByText(m.kit_grid_no_match())).toBeInTheDocument();
    fireEvent.change(input, { target: { value: data.students[0]!.name.toUpperCase() } });
    expect(screen.getAllByRole("row")).toHaveLength(2);
  });
  it("links the class roll to recording a deposit", async () => {
    const { repositories, sd } = fixture();
    renderApp("/class-savings/balances?unit=" + sd.id, repositories);
    const link = await screen.findByRole(
      "link",
      { name: m.cs_record_deposit() },
      { timeout: 5000 },
    );
    expect(link).toHaveAttribute("href", expect.stringContaining("/finance/savings"));
  });
  it("shows the pending envelope and all six days including the resolved difference", async () => {
    const { repositories, sd, data } = fixture();
    renderApp("/class-savings/history?unit=" + sd.id, repositories);
    const heading = await screen.findByRole("heading", { name: m.cs_all() }, { timeout: 5000 });
    const listCard = heading.closest("section")!;
    expect(within(listCard).getAllByRole("listitem")).toHaveLength(6);
    expect(within(listCard).getByText(m.cs_pending())).toBeInTheDocument();
    expect(screen.getByText(m.cs_resolved({ amount: formatRupiah(5000) }))).toBeInTheDocument();
    expect(historyTable(data).rows[0]?.at(-1)).toBe(
      Number(data.students.reduce((sum, s) => sum + BigInt(s.amount), 0n)),
    );
    expect(screen.getByRole("button", { name: m.cs_download_recap() })).toBeInTheDocument();
  });
  it("offers exactly two class reports and changes the selected period", async () => {
    const { repositories, sd } = fixture();
    renderApp("/class-savings/recap?unit=" + sd.id, repositories);
    const week = await screen.findByRole("tab", { name: m.cs_week() }, { timeout: 5000 });
    fireEvent.click(week);
    expect(week).toHaveAttribute("aria-selected", "true");
    expect(screen.getByText(m.cs_individual_week())).toBeInTheDocument();
    expect(screen.getAllByRole("button", { name: m.cs_download() })).toHaveLength(2);
  });
  it("keeps both reports consistent with handovers, scoped to the selected school", () => {
    const { repositories, sd, units, data } = fixture();
    const source = repositories.classSavings!;
    expect(source.snapshot("missing")).toBeNull();
    expect(source.snapshot(sd.id)).toEqual(data);
    for (const unit of units.filter((u) => u.modules.finance?.includes("savings"))) {
      const snapshot = source.snapshot(unit.id)!;
      expect(snapshot.unitName).toBe(unit.name);
      expect(
        snapshot.students.every((s) =>
          [s.amount, s.balance, s.monthDeposits, s.usage.week, s.usage.month, ...s.weeks].every(
            Number.isSafeInteger,
          ),
        ),
      ).toBe(true);
      for (const period of ["week", "month"] as const) {
        const total =
          period === "week"
            ? snapshot.history[0].amount
            : Number(snapshot.history.reduce((sum, h) => sum + BigInt(h.amount), 0n));
        expect(recapTable(snapshot, period, true).rows.at(-1)?.at(-1)).toBe(total);
        expect(recapTable(snapshot, period, false).rows[0]?.[3]).toBe(total);
      }
    }
  });
  it.each([
    ["balances", m.cs_search()],
    ["history", m.cs_all()],
    ["recap", m.cs_individual()],
  ])("withholds %s exports without the export grant", async (view, content) => {
    const { repositories, sd } = fixture();
    const getContext = repositories.shell.getContext.bind(repositories.shell);
    repositories.shell.getContext = async (unit) => {
      const context = await getContext(unit);
      return {
        ...context,
        access: {
          ...context.access,
          permissions: [
            { key: "finance.account.read", relation: "own" },
            { key: "finance.passbook.read", relation: "own" },
            { key: "finance.correction.read", relation: "own" },
            { key: "finance.report.read", relation: "own" },
          ],
        },
      };
    };
    renderApp("/class-savings/" + view + "?unit=" + sd.id, repositories);
    if (view === "balances")
      await screen.findByRole("textbox", { name: content }, { timeout: 5000 });
    else await screen.findByText(content, {}, { timeout: 5000 });
    expect(
      screen.queryByRole("button", { name: /Cetak daftar saldo|Unduh/ }),
    ).not.toBeInTheDocument();
  });
  it("uses the active unit for live balances without a demo snapshot", async () => {
    const { repositories, sd } = fixture();
    renderApp("/class-savings/balances?unit=" + sd.id, {
      ...repositories,
      classSavings: null,
      classBalances: {
        ...liveSavingsAccountsApi,
        listLive: async (unit) => (unit === sd.id ? [] : null),
      },
    });
    expect(await screen.findByText(m.savings_accounts_empty())).toBeVisible();
    expect(screen.queryByRole("table")).toBeNull();
  });
  it("never substitutes demo data when the live adapter is absent", async () => {
    const { repositories, sd } = fixture();
    renderApp("/class-savings/balances?unit=" + sd.id, { ...repositories, classSavings: null });
    expect(await screen.findByText(m.cs_unavailable(), {}, { timeout: 5000 })).toBeInTheDocument();
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
  });
});
