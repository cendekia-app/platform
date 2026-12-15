import { m } from "@cendekia/i18n/messages";
import { screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { dashboardsApi } from "~/features/dashboards";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario, type TenantScenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const bina = scenario.tenants[0]!;

/** The demo tenant with one module switched off in its SD. */
const sdWithout = (module: string): TenantScenario => ({
  ...bina,
  units: bina.units.map((u) =>
    u.key === "sd"
      ? {
          ...u,
          modules: Object.fromEntries(Object.entries(u.modules).filter(([k]) => k !== module)),
        }
      : u,
  ),
});

const sdOf = (store: ReturnType<typeof createDemoStore>) =>
  store.read().units.find((u) => u.key === "sd")!.id;

describe("Beranda", () => {
  it("shows the principal's overview for a unit, with a block from every bought module", async () => {
    const store = createDemoStore(bina);
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.getByText(m.dashboard_attendance())).toBeVisible();
    expect(screen.getAllByText(m.dashboard_billing_paid()).length).toBeGreaterThan(0);
    expect(screen.getByRole("button", { name: /^Periode:/ })).toBeVisible();
  });

  it("drops every block of a module the unit has not bought", async () => {
    const store = createDemoStore(sdWithout("finance"));
    renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_waiting_decision())).toBeVisible();
    expect(screen.queryByText(m.dashboard_billing_paid())).not.toBeInTheDocument();
    expect(screen.queryByText(m.dashboard_savings_held())).not.toBeInTheDocument();
    expect(screen.queryByText("Keringanan biaya")).not.toBeInTheDocument();
  });

  it("shows every institution side by side at the foundation tier", async () => {
    const store = createDemoStore(bina);
    renderApp("/", createDemoRepositories(store));

    expect(await screen.findByText(m.dashboard_balance_by_institution())).toBeVisible();
    for (const unit of store.read().units)
      expect(screen.getAllByText(unit.name).length).toBeGreaterThan(0);
  });

  it("says the figures are not available while the API has no dashboards", async () => {
    const store = createDemoStore(bina);
    const repositories = { ...createDemoRepositories(store), dashboards: dashboardsApi };
    renderApp(`/?unit=${sdOf(store)}`, repositories);

    expect(await screen.findByText(m.dashboard_unavailable())).toBeVisible();
    expect(screen.queryByText(m.dashboard_waiting_decision())).not.toBeInTheDocument();
  });
});
