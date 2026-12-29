import { m } from "@cendekia/i18n/messages";
import { screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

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

async function school(tenant: TenantScenario) {
  vi.setSystemTime(new Date("2026-12-16T12:00:00+07:00"));
  const store = createDemoStore(tenant);
  renderApp(`/?unit=${sdOf(store)}`, createDemoRepositories(store));
  const main = within(await screen.findByRole("main"));
  expect(await main.findByRole("heading", { level: 1 })).toBeVisible();
  return main;
}

describe("Beranda", () => {
  afterEach(() => {
    vi.useRealTimers();
  });
  it("shows the attendance figure for a subscribed unit", async () => {
    const main = await school(bina);
    expect(await main.findByText(m.dashboard_present_today())).toBeVisible();
  });
  it("hides attendance without a subscription", async () => {
    const main = await school(sdWithout("attendance"));
    expect(main.queryByText(m.dashboard_present_today())).toBeNull();
  });
  it("shows the waiting list under the task heading without a board", async () => {
    const store = createDemoStore(bina);
    renderApp(`/tasks?unit=${sdOf(store)}`, createDemoRepositories(store));
    expect(await screen.findByRole("heading", { name: m.nav_tasks() })).toBeVisible();
    expect(screen.queryByRole("button", { name: "Tambah tugas" })).toBeNull();
  });
});
