import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

import { apiRepositories, type Repositories } from "~/api/repositories";
import type { DepositForm } from "~/features/savings/model/deposit";
import { titleCase } from "~/features/shell/model/title-case";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { scenario, type TenantScenario } from "../../mocks/demo/scenario";
import { accessOf } from "../../mocks/demo/shell";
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

/**
 * The demo repositories for a person who runs savings in the yayasan view as in each unit. The demo's superadmin
 * cannot open Tabungan at the foundation tier, as in the prototype, so the overview's savings page needs this person.
 */
function withSavingsEverywhere(store: ReturnType<typeof createDemoStore>): Repositories {
  const repositories = createDemoRepositories(store);
  const { shell } = repositories;
  const getContext: typeof shell.getContext = async (unit) => ({
    ...(await shell.getContext(unit)),
    access: accessOf(unitId(store, "sd")),
  });
  return { ...repositories, shell: { ...shell, getContext } };
}

/** Picks unit `to` in the workspace menu, which names unit `from` now. */
function pickUnit(from: string, to: string) {
  fireEvent.keyDown(
    screen.getByRole("button", { name: m.shell_pick_unit_current({ unit: from }) }),
    {
      key: "Enter",
    },
  );
  fireEvent.click(screen.getByRole("menuitemradio", { name: to }));
}

describe("app shell", () => {
  it("keeps a guardian's own account under Pengaturan, never as a loose sidebar entry", async () => {
    const store = createDemoStore(bina);
    const repositories = createDemoRepositories(store);
    const { shell } = repositories;
    const getContext: typeof shell.getContext = async (unit) => ({
      ...(await shell.getContext(unit)),
      access: {
        roles: ["guardian" as const],
        readOnly: false,
        permissions: [{ key: "finance.passbook.read", relation: "own" as const }],
      },
    });
    renderApp(`/my-account/security?unit=${unitId(store, "sd")}`, {
      ...repositories,
      shell: { ...shell, getContext },
    });

    const panel = await screen.findByRole("navigation", { name: m.nav_settings() });
    const account = within(panel).getByRole("region", { name: m.nav_account() });
    expect(
      within(account)
        .getAllByRole("link")
        .map((l) => l.textContent),
    ).toEqual([m.nav_profile(), m.nav_security(), m.nav_my_notifications(), m.nav_appearance()]);
    expect(
      within(screen.getByRole("navigation", { name: m.shell_systems() })).getByRole("button", {
        name: m.nav_settings(),
      }),
    ).toHaveAttribute("aria-current", "true");
    // A guardian buys nothing, so the rail lists only what opens and no trial card shows.
    const rail = screen.getByRole("navigation", { name: m.shell_systems() });
    expect(
      within(rail)
        .getAllByRole("button")
        .map((b) => b.getAttribute("aria-label")),
    ).toEqual([m.nav_home(), titleCase(m.nav_savings()), titleCase(m.nav_settings())]);
    expect(screen.queryByRole("button", { name: m.shell_see_modules() })).not.toBeInTheDocument();
  });

  it("lets a person with several lembaga and no yayasan switch between them", async () => {
    const store = createDemoStore({ ...bina, foundation: null });
    renderApp("/", createDemoRepositories(store));

    const unitMenu = await screen.findByRole("button", {
      name: m.shell_pick_unit_current({ unit: "TK Bina Bangsa" }),
    });
    fireEvent.keyDown(unitMenu, { key: "Enter" });

    expect(screen.getByText(m.shell_units())).toBeInTheDocument();
    expect(screen.queryByRole("menuitemradio", { name: m.shell_all_units() })).toBeNull();
    expect(screen.getByRole("menuitemradio", { name: "SD Bina Bangsa" })).toBeInTheDocument();
  });

  it("opens the person's account settings from the user menu", async () => {
    const store = createDemoStore(bina);
    const { router } = renderApp("/", createDemoRepositories(store));
    const [person] = await screen.findAllByText("Hana Prameswari");
    fireEvent.keyDown(person!.closest("button")!, { key: "Enter" });
    fireEvent.click(await screen.findByRole("menuitem", { name: m.shell_account_settings() }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/my-account/profile"));
    expect(
      await screen.findByRole("heading", { level: 1, name: m.nav_profile() }),
    ).toBeInTheDocument();
  });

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
    const repositories = withSavingsEverywhere(store);
    const listAccounts = vi.spyOn(repositories.savings, "listAccounts");
    const { router } = renderApp("/finance/savings", repositories);

    const unitMenu = await screen.findByRole("button", {
      name: m.shell_pick_unit_current({ unit: m.shell_all_units() }),
    });
    await waitFor(() => expect(listAccounts).toHaveBeenCalledWith(null));
    const workspace = screen.getByRole("navigation", { name: m.shell_workspace() });

    fireEvent.keyDown(unitMenu, { key: "Enter" });
    const sdChoice = screen.getByRole("menuitemradio", { name: "SD Bina Bangsa" });
    // The unit names the row; its level and pupil count only describe it.
    expect(sdChoice).toHaveAccessibleDescription(/^SD\s*\d+ murid$/);
    fireEvent.click(sdChoice);

    const sd = unitId(store, "sd");
    await waitFor(() => expect(listAccounts).toHaveBeenLastCalledWith(sd));
    expect(router.state.location.search).toMatchObject({ unit: sd });
    expect(
      screen.getByRole("button", { name: m.shell_pick_unit_current({ unit: "SD Bina Bangsa" }) }),
    ).toBeInTheDocument();
    // The same document carries on: the shell was never torn down and rebuilt.
    expect(screen.getByRole("navigation", { name: m.shell_workspace() })).toBe(workspace);
  });

  it("drops the previous unit's queries on a switch and keeps the workspace", async () => {
    const store = createDemoStore(bina);
    const sd = unitId(store, "sd");
    const { client } = renderApp(`/finance/savings?unit=${sd}`, createDemoRepositories(store));
    await screen.findByLabelText(m.deposit_account());
    expect(client.getQueryData(["savings", "accounts", sd])).toBeDefined();

    fireEvent.keyDown(
      screen.getByRole("button", { name: m.shell_pick_unit_current({ unit: "SD Bina Bangsa" }) }),
      { key: "Enter" },
    );
    fireEvent.click(screen.getByRole("menuitemradio", { name: "SMP Bina Bangsa" }));

    await waitFor(() =>
      expect(client.getQueryData(["savings", "accounts", unitId(store, "smp")])).toBeDefined(),
    );
    expect(client.getQueryCache().findAll({ predicate: (q) => q.queryKey.includes(sd) })).toEqual(
      [],
    );
    expect(client.getQueryData(["shell", "workspace"])).toBeDefined();
  });

  it("drops the unit left behind when history moves Back or Forward between units", async () => {
    const store = createDemoStore(bina);
    const [sd, smp] = [unitId(store, "sd"), unitId(store, "smp")];
    const { client, router } = renderApp(
      `/finance/savings?unit=${sd}`,
      createDemoRepositories(store),
    );
    await screen.findByLabelText(m.deposit_account());
    pickUnit("SD Bina Bangsa", "SMP Bina Bangsa");
    await waitFor(() => expect(client.getQueryData(["savings", "accounts", smp])).toBeDefined());
    const held = (unit: string) =>
      client.getQueryCache().findAll({ predicate: (q) => q.queryKey.includes(unit) });

    router.history.back();
    await waitFor(() => expect(client.getQueryData(["savings", "accounts", sd])).toBeDefined());
    await waitFor(() => expect(held(smp)).toEqual([]));

    router.history.forward();
    await waitFor(() => expect(client.getQueryData(["savings", "accounts", smp])).toBeDefined());
    await waitFor(() => expect(held(sd)).toEqual([]));
  });

  it("keeps an unconfirmed deposit and its key through a switch that shows the loading screen", async () => {
    const sent: { key: string; form: DepositForm }[] = [];
    const units = [
      { id: "unit-a", name: "SD Contoh" },
      { id: "unit-b", name: "SMP Contoh" },
    ];
    // Unit B's navigation loads only when the test lets it, so the loading screen stays up until then.
    const { promise: bLoaded, resolve: loadB } = Promise.withResolvers<void>();
    const context = {
      entitlements: [{ module: "finance", state: "active" as const }],
      flags: [],
      access: {
        roles: ["treasurer" as const],
        readOnly: false,
        permissions: [{ key: "finance.deposit.create", relation: "all" as const }],
      },
    };
    const repositories: Repositories = {
      ...apiRepositories,
      shell: {
        ...apiRepositories.shell,
        getWorkspace: () =>
          Promise.resolve({
            foundation: "Yayasan Contoh",
            units,
            acrossUnits: true,
            person: null,
            trial: null,
          }),
        getContext: (unit) =>
          unit === "unit-b" ? bLoaded.then(() => context) : Promise.resolve(context),
      },
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          // The first answer is lost, as if the server committed it but the connection dropped.
          return sent.length === 1
            ? Promise.reject(new Error("network"))
            : Promise.resolve({ id: "deposit-1", total: 10_000, count: 1 });
        },
      },
    };
    renderApp("/finance/savings?unit=unit-a", repositories);

    fireEvent.change(await screen.findByLabelText(m.deposit_account()), {
      target: { value: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69" },
    });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));
    await waitFor(() => expect(sent).toHaveLength(1));
    await screen.findByRole("button", { name: m.deposit_resend() });

    // The new unit's navigation is not loaded yet, so the gate shows the loading screen in place of the page.
    pickUnit("SD Contoh", "SMP Contoh");
    expect(
      await within(screen.getByRole("main")).findByRole("status", { name: m.shell_nav_loading() }),
    ).toBeInTheDocument();
    expect(screen.queryByLabelText(m.deposit_account())).not.toBeInTheDocument();
    loadB();
    expect(await screen.findByLabelText(m.deposit_account())).toHaveValue("");
    pickUnit("SMP Contoh", "SD Contoh");

    await waitFor(() =>
      expect(screen.getByLabelText(m.deposit_account())).toHaveValue(
        "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69",
      ),
    );
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("10000");
    fireEvent.click(screen.getByRole("button", { name: m.deposit_resend() }));
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
  });

  it("clears a restored deposit once the original request is confirmed, so it is never sent again under a new key", async () => {
    const sent: { key: string; form: DepositForm }[] = [];
    const units = [
      { id: "unit-a", name: "SD Contoh" },
      { id: "unit-b", name: "SMP Contoh" },
    ];
    const { promise: bLoaded, resolve: loadB } = Promise.withResolvers<void>();
    // The first deposit's answer arrives only when the test lets it, after the person came back to unit A.
    const { promise: answer, resolve: confirm } = Promise.withResolvers<{
      id: string;
      total: number;
      count: number;
    }>();
    const context = {
      entitlements: [{ module: "finance", state: "active" as const }],
      flags: [],
      access: {
        roles: ["treasurer" as const],
        readOnly: false,
        permissions: [{ key: "finance.deposit.create", relation: "all" as const }],
      },
    };
    const repositories: Repositories = {
      ...apiRepositories,
      shell: {
        ...apiRepositories.shell,
        getWorkspace: () =>
          Promise.resolve({
            foundation: "Yayasan Contoh",
            units,
            acrossUnits: true,
            person: null,
            trial: null,
          }),
        getContext: (unit) =>
          unit === "unit-b" ? bLoaded.then(() => context) : Promise.resolve(context),
      },
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          return answer;
        },
      },
    };
    renderApp("/finance/savings?unit=unit-a", repositories);

    const account = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
    fireEvent.change(await screen.findByLabelText(m.deposit_account()), {
      target: { value: account },
    });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));
    await waitFor(() => expect(sent).toHaveLength(1));

    // Away to unit B through its loading screen and back: unit A's form is a new one, restored from the pending lines.
    pickUnit("SD Contoh", "SMP Contoh");
    await within(screen.getByRole("main")).findByRole("status", { name: m.shell_nav_loading() });
    loadB();
    expect(await screen.findByLabelText(m.deposit_account())).toHaveValue("");
    pickUnit("SMP Contoh", "SD Contoh");
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(account));

    // The person touches the restored amount (the field is locked while it waits, so only leaving it counts), so new
    // defaults alone would not replace it.
    fireEvent.blur(screen.getByLabelText(m.deposit_amount()));

    confirm({ id: "deposit-1", total: 10_000, count: 1 });

    // The confirmation reaches the form on screen: the confirmed lines are cleared and cannot be sent again.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("");
    await waitFor(() =>
      expect(screen.getByRole("button", { name: m.deposit_submit() })).toBeEnabled(),
    );
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toBeInvalid());
    expect(sent).toHaveLength(1);
  });
});
