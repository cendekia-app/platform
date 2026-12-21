import { m } from "@cendekia/i18n/messages";
import { act, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";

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
  trial: null,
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
      ...apiRepositories.shell,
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
  it.each(["foundation_board", "principal", "superadmin"] as const)(
    "matches the school approval shortcut to navigation for %s",
    async (role) => {
      renderApp(
        `/?unit=${sd.id}`,
        repositories({
          roles: [role],
          readOnly: role === "foundation_board",
          permissions: [],
        }),
      );
      const main = within(await screen.findByRole("main"));
      await main.findByRole("heading", { name: /Sari/ });
      const shortcuts = main.queryAllByRole("link", { name: m.nav_approvals() });
      expect(shortcuts.map((link) => link.getAttribute("href"))).toEqual(
        role === "foundation_board" ? [] : [`/approvals?unit=${sd.id}`],
      );
    },
  );

  it("opens Beranda on its dashboard, and a system picked in the rail on its first page", async () => {
    const { router } = renderApp("/", repositories());
    const rail = await screen.findByRole("navigation", { name: m.shell_systems() });

    expect(within(rail).getByRole("button", { name: m.nav_home() })).toHaveAttribute(
      "aria-current",
      "true",
    );
    expect(await screen.findByRole("link", { name: m.nav_summary() })).toHaveAttribute(
      "aria-current",
      "page",
    );
    const savings = await within(rail).findByRole("button", { name: m.nav_savings() });
    expect(savings.querySelector("svg")).toHaveAttribute("viewBox", "0 0 24 24");
    fireEvent.click(savings);
    await waitFor(() => expect(router.state.location.pathname).toBe("/finance/savings"));
    expect(await classDeposits()).toHaveAttribute("aria-current", "page");
    expect(within(rail).getByRole("button", { name: m.nav_savings() })).toHaveAttribute(
      "aria-current",
      "true",
    );
  });

  it("lets an operator discover the existing Calendar route without changing units", async () => {
    const { router } = renderApp(
      `/?unit=${sd.id}`,
      repositories({ roles: ["operator"], readOnly: false, permissions: [] }),
    );
    const links = await screen.findAllByRole("link", { name: m.nav_calendar() });
    expect(links).toHaveLength(1);
    fireEvent.click(links[0]!);
    await waitFor(() => expect(router.state.location.pathname).toBe("/calendar"));
    expect(router.state.location.search).toMatchObject({ unit: sd.id });
    expect(
      await within(screen.getByRole("main")).findByRole("heading", { name: m.nav_calendar() }),
    ).toBeInTheDocument();
  });

  it("keeps the systems the person cannot open in the rail, locked with the reason", async () => {
    renderApp("/", repositories());
    const rail = await screen.findByRole("navigation", { name: m.shell_systems() });
    expect(
      await within(rail).findByRole("button", {
        name: m.shell_locked({ system: m.nav_library(), reason: m.shell_locked_unbought() }),
      }),
    ).toBeInTheDocument();
  });

  it("sizes a locked system's card on the popover, so the card shrinks with it on a 320 px screen", async () => {
    renderApp("/", repositories());
    const rail = await screen.findByRole("navigation", { name: m.shell_systems() });
    fireEvent.click(
      await within(rail).findByRole("button", {
        name: m.shell_locked({ system: m.nav_library(), reason: m.shell_locked_unbought() }),
      }),
    );
    const card = await screen.findByRole("dialog");
    // The popover caps its own width at the space available; a fixed-width child would overflow it.
    expect(card).toHaveClass("w-72");
    expect(card.firstElementChild).toHaveClass("w-full");
    expect(card.firstElementChild).not.toHaveClass("w-72");
  });

  it("lists every page the person may open, and one not built yet opens a page that says so", async () => {
    const withBilling: Access = {
      ...depositor,
      permissions: [
        ...depositor.permissions,
        { key: "finance.fee_plan.read", relation: "all" },
        { key: "finance.fee_invoice.read", relation: "all" },
      ],
    };
    const { router } = renderApp("/billing/fees", repositories(withBilling));
    fireEvent.click(await screen.findByRole("link", { name: m.nav_invoicing() }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/billing/invoices"));
    expect(
      await screen.findByRole("heading", { level: 1, name: m.nav_invoicing() }),
    ).toBeInTheDocument();
    expect(screen.getByText(m.shell_upcoming())).toBeInTheDocument();
    expect(screen.getByRole("link", { name: m.nav_invoicing() })).toHaveAttribute(
      "aria-current",
      "page",
    );
  });

  it("lists Beranda's dashboards and shared pages, with the work waiting behind them", async () => {
    const counted: Repositories = {
      ...repositories(),
      shell: {
        ...repositories().shell,
        getCounts: () => Promise.resolve({ "/tasks": { count: 5 } }),
      },
    };
    renderApp("/", counted);
    const beranda = await screen.findByRole("navigation", { name: m.nav_home() });
    const dashboards = within(beranda).getByRole("region", { name: m.nav_dashboards() });
    expect(
      within(dashboards)
        .getAllByRole("link")
        .map((l) => l.textContent),
    ).toEqual([m.nav_summary(), m.nav_topic_finance(), m.nav_topic_savings()]);
    const work = within(beranda).getByRole("region", { name: m.nav_work() });
    const tasks = within(work).getByRole("link", { name: new RegExp(`^${m.nav_tasks()}`) });
    await waitFor(() => expect(tasks).toHaveTextContent(m.shell_waiting({ count: 5 })));
  });

  it.each(["/finance/savings", "/Finance/Savings", "/finance/savings/"])(
    "marks the matched sidebar page exactly once for %s",
    async (address) => {
      const { router } = renderApp(
        `${address}?unit=${sd.id}&lens=kelola#account-list`,
        repositories(),
      );
      expect(await screen.findByLabelText(m.deposit_account())).toBeInTheDocument();
      const link = await classDeposits();
      expect(screen.getAllByRole("link", { current: "page" })).toEqual([link]);
      const url = new URL(link.getAttribute("href")!, "http://localhost");
      expect(url.pathname).toBe("/finance/savings");
      expect(url.searchParams.get("unit")).toBe(sd.id);
      expect(url.searchParams.get("lens")).toBe("kelola");
      expect(router.state.location.hash).toBe("account-list");
      expect(router.state.location.pathname.replace(/\/$/, "")).toBe(address.replace(/\/$/, ""));
    },
  );

  it("keeps exactly the page still on screen current while a sibling page loads", async () => {
    const { router } = renderApp("/Finance/Savings", repositories());
    const current = await classDeposits();
    const sidebar = within(screen.getByRole("complementary"));
    const target = sidebar.getByRole("link", { name: m.nav_accounts() });
    const gate = Promise.withResolvers<void>();
    const started = Promise.withResolvers<void>();
    // The test router shares the generated route definitions. Restore both options after this fixture.
    const options = router.routesById["/savings/accounts"].options;
    const previous = { loader: Reflect.get(options, "loader"), pendingMs: options.pendingMs };
    Object.assign(options, {
      loader: async () => {
        started.resolve();
        await gate.promise;
      },
      pendingMs: 60_000,
    });

    try {
      fireEvent.click(target);
      await started.promise;
      expect(screen.getByLabelText(m.deposit_account())).toBeInTheDocument();
      expect(sidebar.getAllByRole("link", { current: "page" })).toEqual([current]);
      gate.resolve();
      expect(
        await screen.findByRole("heading", { level: 1, name: m.nav_accounts() }),
      ).toBeInTheDocument();
      expect(sidebar.getAllByRole("link", { current: "page" })).toEqual([target]);
    } finally {
      gate.resolve();
      Object.assign(options, previous);
    }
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
    expect(screen.getByRole("menu")).toHaveClass(
      "min-w-0",
      "max-w-(--radix-dropdown-menu-content-available-width)",
    );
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
    await screen.findByRole("button", { name: m.nav_savings() });

    fireEvent.keyDown(document.body, { key: "k", code: "KeyK", ctrlKey: true });
    const search = await screen.findByRole("combobox", { name: m.shell_search_label() });
    fireEvent.change(search, { target: { value: "setoran" } });
    const option = await screen.findByRole("option", { name: new RegExp(m.nav_class_deposits()) });
    fireEvent.click(option);

    await waitFor(() => expect(router.state.location.pathname).toBe("/finance/savings"));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("opens the sidebar as a sheet from the menu button", async () => {
    renderApp("/finance/savings", repositories());
    await classDeposits();
    fireEvent.click(screen.getByRole("button", { name: m.shell_open_menu() }));
    const sheet = await screen.findByRole("dialog", { name: m.shell_menu() });
    fireEvent.click(await within(sheet).findByRole("link", { name: m.nav_class_deposits() }));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("closes the sheet when a system is picked, on that system's first page", async () => {
    const { router } = renderApp("/finance/savings", repositories());
    await classDeposits();
    fireEvent.click(screen.getByRole("button", { name: m.shell_open_menu() }));
    const sheet = await screen.findByRole("dialog", { name: m.shell_menu() });

    const savings = within(sheet).getByRole("button", { name: m.nav_savings() });
    expect(savings.querySelector("svg")).toHaveAttribute("viewBox", "0 0 24 24");
    fireEvent.click(within(sheet).getByRole("button", { name: m.nav_home() }));
    await waitFor(() => expect(router.state.location.pathname).toBe("/"));
    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
  });

  it("folds the sidebar to the rail from the header and opens it again", async () => {
    renderApp("/finance/savings", repositories());
    await classDeposits();
    fireEvent.click(screen.getByRole("button", { name: m.shell_collapse_sidebar() }));
    // Folded, the page is an icon in the rail, named by its tooltip label.
    expect(await screen.findByRole("link", { name: m.nav_class_deposits() })).toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { level: 2, name: m.nav_savings() }),
    ).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: m.shell_expand_sidebar() }));
    expect(
      await screen.findByRole("heading", { level: 2, name: m.nav_savings() }),
    ).toBeInTheDocument();
    localStorage.clear();
  });

  it("counts the unread notices on the bell and marks them read", async () => {
    let unread = true;
    const repos = repositories();
    repos.shell = {
      ...repos.shell,
      getNotices: () =>
        Promise.resolve([
          {
            id: "n1",
            kind: "money",
            title: "Setoran kelas tercatat",
            body: "Setoran hari ini sudah masuk buku kas.",
            at: "2026-12-12T09:15:00+07:00",
            unread,
          },
        ]),
      markNoticesRead: () => {
        unread = false;
        return Promise.resolve();
      },
    };
    renderApp("/", repos);
    const bell = await screen.findByRole("button", {
      name: m.shell_notifications_unread({ count: 1 }),
    });
    // The badge spells the unread count out, as the prototype's bell does.
    expect(bell).toHaveTextContent("1");
    fireEvent.click(bell);
    expect(await screen.findByText("Setoran kelas tercatat")).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: m.shell_mark_read() }));
    const confirm = await screen.findByRole("alertdialog");
    fireEvent.click(within(confirm).getByRole("button", { name: m.shell_mark_read() }));
    expect(await screen.findByRole("button", { name: m.shell_notifications() })).toHaveTextContent(
      "",
    );
  });

  it("says the notices are loading or failed instead of calling the inbox empty, and retries", async () => {
    let fail = true;
    let settle: (() => void) | undefined;
    const repos = repositories();
    repos.shell = {
      ...repos.shell,
      getNotices: () =>
        fail
          ? Promise.reject(new Error("offline"))
          : new Promise((resolve) => {
              settle = () => resolve([]);
            }),
    };
    renderApp("/", repos);
    fireEvent.click(await screen.findByRole("button", { name: m.shell_notifications() }));
    const retry = await screen.findByRole("button", { name: m.shell_nav_retry() });
    expect(screen.getByText(m.shell_notifications_failed())).toBeInTheDocument();
    expect(screen.queryByText(m.shell_no_notifications())).not.toBeInTheDocument();

    fail = false;
    fireEvent.click(retry);
    expect(
      await screen.findByRole("status", { name: m.shell_notifications_loading() }),
    ).toBeInTheDocument();
    expect(screen.queryByText(m.shell_no_notifications())).not.toBeInTheDocument();
    settle?.();
    expect(await screen.findByText(m.shell_no_notifications())).toBeInTheDocument();
  });

  it("answers a suggested question in the assistant and says so when it has no answer", async () => {
    const repos = repositories();
    repos.shell = {
      ...repos.shell,
      getAssistant: () =>
        Promise.resolve({
          suggestions: [{ prompt: "Apa kabar sekolah?", answer: "Semua lancar." }],
        }),
    };
    renderApp("/", repos);
    fireEvent.click(await screen.findByRole("button", { name: m.shell_assistant() }));
    fireEvent.click(await screen.findByRole("button", { name: "Apa kabar sekolah?" }));
    expect(await screen.findByText("Semua lancar.")).toBeInTheDocument();

    fireEvent.change(screen.getByLabelText(m.shell_assistant_message()), {
      target: { value: "Berapa saldo kas?" },
    });
    fireEvent.click(screen.getByRole("button", { name: m.shell_send() }));
    expect(await screen.findByText(m.shell_assistant_unknown())).toBeInTheDocument();
  });

  it("keeps the assistant's conversation and draft when the window crosses 1280 px", async () => {
    // A window whose width the test sets; the shell follows it through matchMedia.
    const wide = { matches: false, listeners: new Set<() => void>() };
    vi.stubGlobal("matchMedia", (query: string) => ({
      get matches() {
        return query.includes("1280") ? wide.matches : false;
      },
      addEventListener: (_: string, listener: () => void) => wide.listeners.add(listener),
      removeEventListener: (_: string, listener: () => void) => wide.listeners.delete(listener),
    }));
    const resize = (matches: boolean) =>
      act(() => {
        wide.matches = matches;
        for (const listener of wide.listeners) listener();
      });
    const repos = repositories();
    repos.shell = {
      ...repos.shell,
      getAssistant: () =>
        Promise.resolve({
          suggestions: [{ prompt: "Apa kabar sekolah?", answer: "Semua lancar." }],
        }),
    };
    renderApp("/", repos);
    fireEvent.click(await screen.findByRole("button", { name: m.shell_assistant() }));
    fireEvent.click(await screen.findByRole("button", { name: "Apa kabar sekolah?" }));
    fireEvent.change(await screen.findByLabelText(m.shell_assistant_message()), {
      target: { value: "Berapa saldo kas?" },
    });

    resize(true);
    expect(await screen.findByRole("complementary", { name: m.shell_assistant() })).toBeVisible();
    expect(await screen.findByText("Semua lancar.")).toBeInTheDocument();
    expect(screen.getByLabelText(m.shell_assistant_message())).toHaveValue("Berapa saldo kas?");

    resize(false);
    expect(await screen.findByText("Semua lancar.")).toBeInTheDocument();
    expect(screen.getByLabelText(m.shell_assistant_message())).toHaveValue("Berapa saldo kas?");
    vi.unstubAllGlobals();
  });

  it("shows the foundation's trial with its modules", async () => {
    renderApp(
      "/",
      repositories(depositor, {
        trial: { plan: "Pembelajaran", system: "learning", until: "2026-12-21", elapsed: 80 },
      }),
    );
    expect(
      await screen.findByText(m.shell_trial_until({ date: "21 Des 2026" })),
    ).toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: m.shell_see_modules() }));
    const dialog = await screen.findByRole("dialog", { name: m.shell_modules_title() });
    expect(within(dialog).getAllByText(m.shell_module_trial())).toHaveLength(1);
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

describe("account workspace memory", () => {
  it.each([
    ["alice", "/", "unit-sd", "unit-sd"],
    ["bob", "/", "unit-sd", "overview"],
    ["alice", "/?unit=unit-tk", "unit-sd", "unit-tk"],
    ["alice", "/?unit=overview", "unit-sd", "overview"],
    ["alice", "/", "revoked", "overview"],
  ])("resolves %s at %s after %s", async (accountId, path, previous, expected) => {
    localStorage.setItem("workspace:alice", previous);
    const repo = repositories(depositor, { accountId });
    const get = vi.spyOn(repo.shell, "getContext");
    const { history } = renderApp(path, repo);
    await waitFor(() =>
      expect(get).toHaveBeenCalledWith(expected === "overview" ? null : expected),
    );
    await waitFor(() => expect(history.location.search).toBe("?unit=" + expected));
    expect(localStorage.getItem("workspace:" + accountId)).toBe(expected);
    localStorage.removeItem("workspace:alice");
    localStorage.removeItem("workspace:bob");
  });
  it("keeps an explicit link usable when storage is blocked", async () => {
    const blocked = vi.spyOn(Storage.prototype, "getItem").mockImplementation(() => {
      throw new Error("blocked");
    });
    try {
      const repo = repositories(depositor, { accountId: "blocked" });
      const get = vi.spyOn(repo.shell, "getContext");
      renderApp("/?unit=unit-sd", repo);
      await waitFor(() => expect(get).toHaveBeenCalledWith("unit-sd"));
    } finally {
      blocked.mockRestore();
    }
  });
});
