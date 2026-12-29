import { m } from "@cendekia/i18n/messages";
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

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
  return { repositories, sd };
}

describe("class savings", () => {
  it("uses the active unit for live balances without a demo snapshot", async () => {
    const { repositories, sd } = fixture();
    renderApp("/class-savings/balances?unit=" + sd.id, {
      ...repositories,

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
    renderApp("/class-savings/balances?unit=" + sd.id, {
      ...repositories,
      classBalances: undefined,
    });
    expect(await screen.findByText(m.cs_unavailable(), {}, { timeout: 5000 })).toBeInTheDocument();
    expect(screen.queryByRole("table")).not.toBeInTheDocument();
  });
});
