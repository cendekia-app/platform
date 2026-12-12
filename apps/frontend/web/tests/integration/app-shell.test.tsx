import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario, type TenantScenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { renderApp } from "../render-app";

const bina = scenario.tenants[0]!;

/** The demo tenant with `finance` switched off in its SD. */
const sdWithoutFinance: TenantScenario = {
  ...bina,
  units: bina.units.map((u) =>
    u.key === "sd"
      ? {
          ...u,
          modules: Object.fromEntries(Object.entries(u.modules).filter(([k]) => k !== "finance")),
        }
      : u,
  ),
};

const unitId = (store: ReturnType<typeof createDemoStore>, key: string) =>
  store.read().units.find((u) => u.key === key)!.id;

describe("app shell", () => {
  it("AC-007: a finance route with finance not active shows the 403 module-not-active screen and no finance entry", async () => {
    const store = createDemoStore(sdWithoutFinance);
    renderApp(`/finance/savings?unit=${unitId(store, "sd")}`, createDemoRepositories(store));

    expect(
      await screen.findByRole("heading", { level: 1, name: m.status_module_not_active_title() }),
    ).toBeInTheDocument();
    expect(screen.getByText("403")).toBeInTheDocument();
    expect(screen.queryByLabelText(m.deposit_account())).not.toBeInTheDocument();
    const systems = screen.getByRole("navigation", { name: m.shell_systems() });
    expect(
      within(systems).queryByRole("button", { name: m.nav_savings() }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole("link", { name: m.nav_class_deposits() })).not.toBeInTheDocument();
  });

  it("AC-009: switching from yayasan to one lembaga reloads the page's data without a full page load", async () => {
    const store = createDemoStore(bina);
    const repositories = createDemoRepositories(store);
    const listAccounts = vi.spyOn(repositories.savings, "listAccounts");
    const { router } = renderApp("/finance/savings", repositories);

    const unitMenu = await screen.findByRole("button", {
      name: m.shell_pick_unit_current({ unit: m.shell_all_units() }),
    });
    await waitFor(() => expect(listAccounts).toHaveBeenCalledWith(null));
    const workspace = screen.getByRole("navigation", { name: m.shell_workspace() });

    fireEvent.keyDown(unitMenu, { key: "Enter" });
    fireEvent.click(screen.getByRole("menuitemradio", { name: "SD Bina Bangsa" }));

    const sd = unitId(store, "sd");
    await waitFor(() => expect(listAccounts).toHaveBeenLastCalledWith(sd));
    expect(router.state.location.search).toMatchObject({ unit: sd });
    expect(
      screen.getByRole("button", { name: m.shell_pick_unit_current({ unit: "SD Bina Bangsa" }) }),
    ).toBeInTheDocument();
    // The same document carries on: the shell was never torn down and rebuilt.
    expect(screen.getByRole("navigation", { name: m.shell_workspace() })).toBe(workspace);
  });
});
