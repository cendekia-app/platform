import { m } from "@cendekia/i18n/messages";
import { fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it } from "vitest";

import { apiRepositories, type Repositories } from "~/api/repositories";

import { renderApp } from "../../../../tests/render-app";
import type { Access } from "../model/lenses";
import type { Workspace } from "../model/shell-repository";

const sd = { id: "unit-sd", name: "SD Contoh" };
const workspace: Workspace = {
  foundation: "Yayasan Contoh",
  units: [{ id: "unit-tk", name: "TK Contoh" }, sd],
  acrossUnits: true,
  person: "Sari Lestari",
};
const depositor: Access = {
  roles: ["treasurer"],
  readOnly: false,
  permissions: [
    { key: "finance.deposit.create", relation: "all" },
    { key: "finance.account.read", relation: "all" },
  ],
};

/** The API adapters, with a shell that answers `workspace` and, for every unit, finance with `access`. */
function repositories(access: Access = depositor, over: Partial<Workspace> = {}): Repositories {
  return {
    ...apiRepositories,
    shell: {
      getWorkspace: () => Promise.resolve({ ...workspace, ...over }),
      getContext: () =>
        Promise.resolve({
          entitlements: [{ module: "finance", state: "active" }],
          flags: [],
          access,
        }),
    },
  };
}

const classDeposits = () => screen.findByRole("link", { name: m.nav_class_deposits() });

describe("AppShell", () => {
  it("lists the catalogue's systems in the rail and the system's pages in the sidebar", async () => {
    renderApp("/", repositories());
    const rail = await screen.findByRole("navigation", { name: m.shell_systems() });

    expect(within(rail).getByRole("link", { name: m.nav_home() })).toHaveAttribute(
      "aria-current",
      "page",
    );
    expect(await within(rail).findByRole("button", { name: m.nav_savings() })).toBeInTheDocument();
    expect(await classDeposits()).toHaveAttribute("href", "/finance/savings");
  });

  it("hides the pages the router has no route for yet", async () => {
    renderApp("/", repositories());
    await classDeposits();
    // The person may open Rekening (finance.account), but its screen is not built.
    expect(screen.queryByRole("link", { name: m.nav_accounts() })).not.toBeInTheDocument();
  });

  it("marks the page in view and keeps the unit on its links", async () => {
    renderApp(`/finance/savings?unit=${sd.id}`, repositories());
    const link = await classDeposits();
    expect(link).toHaveAttribute("aria-current", "page");
    expect(link).toHaveAttribute("href", `/finance/savings?unit=${sd.id}`);
  });

  it("shows the 403 forbidden screen on a page the person has no lens on", async () => {
    renderApp("/finance/savings", repositories({ ...depositor, permissions: [] }));
    expect(
      await screen.findByRole("heading", { level: 1, name: m.status_forbidden_title() }),
    ).toBeInTheDocument();
  });

  it("shows the 404 screen for an address that matches no page, inside the shell", async () => {
    renderApp("/no-such-page", repositories());
    expect(
      await screen.findByRole("heading", { level: 1, name: m.not_found() }),
    ).toBeInTheDocument();
    expect(screen.getByRole("navigation", { name: m.shell_systems() })).toBeInTheDocument();
  });

  it("puts focus on the status screen's title, so a screen reader reads why the page did not open", async () => {
    renderApp("/no-such-page", repositories());
    const title = await screen.findByRole("heading", { level: 1, name: m.not_found() });
    expect(title).toHaveFocus();
    expect(title).toHaveAccessibleDescription(m.status_not_found_description());
  });

  it("keeps the workspace on the status screen's way back to Beranda", async () => {
    renderApp(`/no-such-page?unit=${sd.id}`, repositories());
    const main = await screen.findByRole("main");
    expect(await within(main).findByRole("link", { name: m.status_home() })).toHaveAttribute(
      "href",
      `/?unit=${sd.id}`,
    );
  });

  it.each(["/Finance/Savings", "/finance/savings/"])(
    "gives %s the same access check as the route it opens",
    async (address) => {
      renderApp(address, repositories({ ...depositor, permissions: [] }));
      expect(
        await screen.findByRole("heading", { level: 1, name: m.status_forbidden_title() }),
      ).toBeInTheDocument();
      expect(screen.queryByLabelText(m.deposit_account())).not.toBeInTheDocument();
    },
  );

  it("offers the lens switcher only when the person has more than one lens on the page", async () => {
    const homeroomTreasurer: Access = {
      ...depositor,
      permissions: [...depositor.permissions, { key: "finance.deposit.read", relation: "own" }],
    };
    const { router } = renderApp("/finance/savings", repositories(homeroomTreasurer));
    const lens = await screen.findByRole("button", {
      name: m.shell_lens_current({ lens: m.nav_lens_manage() }),
    });

    fireEvent.keyDown(lens, { key: "Enter" });
    fireEvent.click(screen.getByRole("menuitemradio", { name: m.nav_lens_class() }));
    await waitFor(() => expect(router.state.location.search).toMatchObject({ lens: "kelas" }));
    expect(
      screen.getByRole("button", { name: m.shell_lens_current({ lens: m.nav_lens_class() }) }),
    ).toBeInTheDocument();
  });

  it("has no lens switcher for a single lens", async () => {
    renderApp("/finance/savings", repositories());
    await classDeposits();
    expect(screen.queryByRole("button", { name: /^Lensa halaman/ })).not.toBeInTheDocument();
  });

  it("names the one unit of a person who works in it, without a menu", async () => {
    renderApp("/", repositories(depositor, { units: [sd], acrossUnits: false }));
    const scope = await screen.findByRole("navigation", { name: m.shell_workspace() });
    expect(await within(scope).findByText(sd.name)).toBeInTheDocument();
    expect(within(scope).queryByRole("button")).not.toBeInTheDocument();
  });

  it("opens the command palette with Ctrl+K and goes to the page picked", async () => {
    const { router } = renderApp("/", repositories());
    await classDeposits();

    fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
    const search = await screen.findByRole("combobox", { name: m.shell_search_label() });
    fireEvent.change(search, { target: { value: "setoran" } });
    const option = await screen.findByRole("option", { name: new RegExp(m.nav_class_deposits()) });
    fireEvent.click(option);

    await waitFor(() => expect(router.state.location.pathname).toBe("/finance/savings"));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("opens the sidebar as a sheet from the menu button", async () => {
    renderApp("/", repositories());
    await classDeposits();
    fireEvent.click(screen.getByRole("button", { name: m.shell_open_menu() }));
    const sheet = await screen.findByRole("dialog", { name: m.shell_menu() });
    fireEvent.click(await within(sheet).findByRole("link", { name: m.nav_class_deposits() }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("closes the sheet when Beranda is followed and keeps it open when a system is picked", async () => {
    const { router } = renderApp("/finance/savings", repositories());
    await classDeposits();
    fireEvent.click(screen.getByRole("button", { name: m.shell_open_menu() }));
    const sheet = await screen.findByRole("dialog", { name: m.shell_menu() });

    fireEvent.click(within(sheet).getByRole("button", { name: m.nav_savings() }));
    expect(screen.getByRole("dialog", { name: m.shell_menu() })).toBeInTheDocument();

    fireEvent.click(within(sheet).getByRole("link", { name: m.nav_home() }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/"));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("switches the theme from the user menu", async () => {
    renderApp("/", repositories());
    const person = await screen.findByRole("button", { name: workspace.person! });
    const dark = document.documentElement.classList.contains("dark");

    fireEvent.keyDown(person, { key: "Enter" });
    fireEvent.click(
      screen.getByRole("menuitem", { name: dark ? m.shell_theme_light() : m.shell_theme_dark() }),
    );
    expect(document.documentElement.classList.contains("dark")).toBe(!dark);
  });
});
