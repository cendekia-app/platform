import { formatDate, formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import type { ReactElement } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { demoSavingsAccounts } from "../hooks/demo-savings-accounts";
import { liveSavingsAccountsApi } from "../hooks/savings-accounts-api";
import type { SavingsAccountsRepository } from "../model/savings-accounts-repository";
import { AccountsPage, AccountsScreen } from "./accounts-page";

afterEach(() => vi.unstubAllEnvs());

const renderLive = (ui: ReactElement) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      {ui}
      <Toaster />
    </QueryClientProvider>,
  );
const openMenu = (trigger: HTMLElement) => fireEvent.keyDown(trigger, { key: "Enter" });

describe("AccountsPage", () => {
  it("keeps selected accounts across pages and returns to page one on search", () => {
    render(<AccountsScreen repository={demoSavingsAccounts()} lens="kelola" canAct />);
    const next = screen.getByRole("button", { name: m.kit_page_next() });
    fireEvent.click(screen.getAllByRole("checkbox")[1]!);
    next.focus();
    fireEvent.click(next);
    expect(next).toHaveAttribute("aria-disabled", "true");
    expect(next).toHaveFocus();
    expect(screen.queryByRole("button", { name: /Rizky Maulana/ })).toBeNull();
    fireEvent.click(screen.getAllByRole("checkbox")[0]!);
    fireEvent.change(screen.getByRole("textbox", { name: m.savings_accounts_search_by_class() }), {
      target: { value: "Rizky" },
    });
    expect(screen.getByRole("button", { name: /Rizky Maulana/ })).toBeVisible();
    expect(screen.getAllByRole("checkbox")[1]).toBeChecked();
  });

  it("opens a live account from the list and keeps its internal id off the screen", async () => {
    const row = {
      id: "acc-live-1",
      nis: "student-uuid",
      name: "Siti Rahma",
      classCode: "5A",
      balance: 325000,
      spent: 0,
      last: "2026-07-15",
      status: "active" as const,
      canteenLimit: 15000,
    };
    const getAccount = vi.fn<SavingsAccountsRepository["getAccount"]>().mockResolvedValue(row);
    const liveRepo: SavingsAccountsRepository = {
      mode: "live",
      updatedAt: "",
      list: () => null,
      listLive: () => Promise.resolve([row]),
      getAccount,
      getHistory: () => [],
      setStatus: () => [],
    };
    renderLive(<AccountsScreen repository={liveRepo} unitId="unit-sd" canAct />);
    fireEvent.click(await screen.findByRole("button", { name: /Siti Rahma/ }));
    const sheet = within(await screen.findByRole("dialog"));
    expect(sheet.getByRole("heading", { name: "Siti Rahma" })).toBeVisible();
    expect(sheet.getByText(formatRupiah(325000))).toBeVisible();
    expect(getAccount).toHaveBeenCalledWith("acc-live-1", "unit-sd");
    expect(document.body.textContent).not.toMatch(/acc-live-1|student-uuid/);
    // Nothing to print or change without the server's commands.
    expect(sheet.queryByRole("button", { name: m.savings_accounts_manage() })).toBeNull();
    expect(sheet.queryByRole("button", { name: m.savings_accounts_print_full() })).toBeNull();
  });

  it("lists the live accounts and says so when the server has no list", async () => {
    const base: SavingsAccountsRepository = {
      mode: "live",
      updatedAt: "",
      list: () => null,
      getAccount: () => Promise.resolve(null),
      getHistory: () => [],
      setStatus: () => [],
    };
    const row = {
      id: "a1",
      nis: "",
      name: "Aisyah Putri",
      classCode: "4A",
      balance: 47000,
      spent: 0,
      last: "—",
      status: "active" as const,
      canteenLimit: 15000,
    };
    const { unmount } = renderLive(
      <AccountsScreen repository={{ ...base, listLive: () => Promise.resolve([row]) }} canAct />,
    );
    expect(await screen.findByRole("button", { name: /Aisyah Putri/ })).toBeVisible();
    expect(screen.getByText(formatRupiah(47000))).toBeVisible();
    unmount();
    renderLive(
      <AccountsScreen repository={{ ...base, listLive: () => Promise.resolve(null) }} canAct />,
    );
    expect(await screen.findByText(m.savings_accounts_unavailable())).toBeVisible();
  });

  it("defaults to live mode when VITE_API_MOCK is false", async () => {
    vi.stubEnv("VITE_API_MOCK", "false");
    server.use(
      http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
      http.get("*/savings/accounts", () => HttpResponse.json({ items: [] })),
    );
    renderLive(<AccountsPage canAct />);
    expect(await screen.findByText(m.savings_accounts_empty())).toBeVisible();
  });

  it("renders pantau lens overview with per-class balances and closing steps", () => {
    render(<AccountsScreen repository={demoSavingsAccounts()} lens="pantau" canAct={false} />);

    expect(screen.getByText(m.savings_accounts_overview_total())).toBeVisible();
    expect(
      screen.getByRole("table", { name: m.savings_accounts_overview_by_class() }),
    ).toBeVisible();
    expect(screen.getByText(m.savings_accounts_overview_closing())).toBeVisible();
  });

  it("renders the opening actor and date supplied by the repository", () => {
    const repository = demoSavingsAccounts("principal");
    const account = repository.list()![0]!;
    account.opening = { actor: "Bu Rini", date: "2024-08-02" };
    render(<AccountsScreen repository={repository} lens="kelola" canAct />);
    fireEvent.click(screen.getByRole("button", { name: m.kit_page_next() }));
    fireEvent.click(screen.getByRole("button", { name: new RegExp(account.name) }));
    const sheet = within(screen.getByRole("dialog"));
    expect(sheet.getByText("Bu Rini")).toBeVisible();
    expect(sheet.getByText(formatDate(new Date("2024-08-02"), { month: "short" }))).toBeVisible();
  });

  it("filters accounts, opens passbook sheet, and allows freezing when writer submits a reason", () => {
    render(<AccountsScreen repository={demoSavingsAccounts("principal")} lens="kelola" canAct />);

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
    fireEvent.click(screen.getByRole("button", { name: m.kit_page_next() }));
    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    const sheet = within(screen.getByRole("dialog"));
    expect(sheet.queryByRole("button", { name: m.savings_accounts_freeze() })).toBeNull();
  });
});

it("keeps closed passbooks printable and blocks their cards", () => {
  render(<AccountsScreen repository={demoSavingsAccounts()} canAct />);
  fireEvent.click(screen.getByRole("tab", { name: /Tutup/ }));
  fireEvent.click(screen.getByRole("button", { name: /Nayla/ }));
  const sheet = within(screen.getByRole("dialog"));
  expect(sheet.getByRole("button", { name: m.savings_accounts_print_full() })).toBeVisible();
  expect(sheet.queryByRole("button", { name: m.savings_accounts_reopen() })).toBeNull();
  fireEvent.mouseDown(sheet.getByRole("tab", { name: m.savings_accounts_tab_card() }));
  expect(sheet.getByText(m.savings_accounts_card_blocked())).toBeVisible();
});

it("prints every movement from the summary without unrelated accounts", () => {
  const repo = demoSavingsAccounts();
  const doc = document.implementation.createHTMLDocument();
  const print = vi.fn<Window["print"]>();
  const popup = {
    document: doc,
    print,
    addEventListener: vi.fn<Window["addEventListener"]>(),
  } as unknown as Window;
  const open = vi.spyOn(window, "open").mockReturnValue(popup);
  try {
    render(<AccountsScreen repository={repo} canAct={false} />);
    fireEvent.click(screen.getByRole("button", { name: m.kit_page_next() }));
    fireEvent.click(screen.getByRole("button", { name: /Aisyah Putri/ }));
    fireEvent.click(screen.getByRole("button", { name: m.savings_accounts_print_full() }));
    expect(print).toHaveBeenCalledOnce();
    expect(doc.body.textContent).toContain("Aisyah Putri");
    expect(doc.body.textContent).not.toContain("Dimas");
    expect(doc.querySelectorAll("tbody tr")).toHaveLength(repo.getHistory(repo.list()![0]!).length);
  } finally {
    open.mockRestore();
  }
});

it("keeps freeze and reopen reasons in order and restricts reopening to principals", () => {
  for (const role of ["treasurer", "principal"] as const) {
    const repo = demoSavingsAccounts(role);
    const nis = "2401001";
    repo.setStatus(nis, "frozen", "Lost card");
    const row = repo.setStatus(nis, "active", "Found card").find((a) => a.nis === nis);
    expect(row?.status).toBe(role === "principal" ? "active" : "frozen");
    expect(row?.events?.map((e) => e.reason)).toEqual(
      role === "principal" ? ["Found card", "Lost card"] : ["Lost card"],
    );
  }
});

it("reconciles each demo balance without counting pending deposits", () => {
  const repo = demoSavingsAccounts();
  for (const account of repo.list()!) {
    const posted = repo.getHistory(account).filter((item) => item.status !== "pending");
    expect(posted.reduce((sum, item) => sum + BigInt(item.amount), 0n)).toBe(
      BigInt(account.balance),
    );
  }
});

it("does not expose reopening to a treasurer with update permission", () => {
  render(<AccountsScreen repository={demoSavingsAccounts("treasurer")} canAct />);
  fireEvent.click(screen.getByRole("tab", { name: /Beku/ }));
  fireEvent.click(screen.getByRole("button", { name: /Galih/ }));
  const sheet = within(screen.getByRole("dialog"));
  expect(sheet.getByText(m.savings_lost_card())).toBeVisible();
  expect(sheet.queryByRole("button", { name: m.savings_accounts_reopen() })).toBeNull();
});

it("shows awaiting-count wording and hides close when pendingAmount is omitted", async () => {
  const row = {
    id: "a",
    studentId: "s",
    studentName: "Siti",
    balance: 0,
    status: "active",
    version: 2,
    openedOn: "2026-07-15",
  };
  server.use(
    http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
    http.get("*/savings/accounts", () => HttpResponse.json({ items: [row] })),
    http.get("*/savings/accounts/a", () => HttpResponse.json(row)),
    http.get("*/savings/accounts/a/movements", () => HttpResponse.json({ items: [] })),
  );
  renderLive(
    <AccountsScreen
      unitId="unit-sd"
      canAct
      repository={{
        ...liveSavingsAccountsApi,
        rights: {
          treasurer: true,
          principal: false,
          status: true,
          issue: true,
          block: true,
          sheet: true,
          passbook: true,
          create: true,
        },
      }}
    />,
  );
  fireEvent.click(await screen.findByRole("button", { name: /Siti/ }));
  expect(await screen.findByText(m.savings_movement_pending())).toBeVisible();
  openMenu(screen.getByRole("button", { name: m.savings_accounts_manage() }));
  expect(
    await screen.findByRole("menuitem", { name: new RegExp(m.savings_accounts_close()) }),
  ).toHaveAttribute("aria-disabled", "true");
});

it.each(["freeze", "close"] as const)(
  "rechecks cash and version before confirming %s",
  async (action) => {
    const row = {
      id: "a",
      studentId: "s",
      studentName: "Siti",
      balance: 0,
      pendingAmount: 0,
      status: "active",
      version: 2,
      openedOn: "2026-07-15",
    };
    let pending = 0;
    const writes: string[] = [];
    server.use(
      http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
      http.get("*/savings/accounts", () => HttpResponse.json({ items: [row] })),
      http.get("*/savings/accounts/a", () => HttpResponse.json({ ...row, pendingAmount: pending })),
      http.get("*/savings/accounts/a/movements", () => HttpResponse.json({ items: [] })),
      http.post("*/savings/accounts/a/" + action, async ({ request }) => {
        writes.push(
          [
            request.headers.get("If-Match"),
            request.headers.get("X-Unit-ID"),
            await request.text(),
          ].join("|"),
        );
        return HttpResponse.json(row);
      }),
    );
    renderLive(
      <AccountsScreen
        unitId="unit-sd"
        canAct
        repository={{
          ...liveSavingsAccountsApi,
          rights: {
            treasurer: true,
            principal: false,
            status: true,
            issue: true,
            block: true,
            sheet: true,
            passbook: true,
            create: true,
          },
        }}
      />,
    );
    const label =
      action === "freeze" ? m.savings_accounts_freeze_title() : m.savings_accounts_close();
    fireEvent.click(await screen.findByRole("button", { name: /Siti/ }));
    openMenu(await screen.findByRole("button", { name: m.savings_accounts_manage() }));
    fireEvent.click(await screen.findByRole("menuitem", { name: label }));
    const dialog = within(await screen.findByRole("dialog", { name: label }));
    if (action === "close") pending = 500;
    else
      fireEvent.change(dialog.getByLabelText(m.savings_accounts_reason_label()), {
        target: { value: "Periksa akun ini" },
      });
    expect(writes).toEqual([]);
    fireEvent.click(dialog.getByRole("button", { name: label }));
    expect(
      await screen.findByText(
        action === "close" ? m.savings_accounts_changed() : m.savings_accounts_saved(),
      ),
    ).toBeVisible();
    expect(writes).toEqual(action === "close" ? [] : ['"2"|unit-sd|{"reason":"Periksa akun ini"}']);
  },
);

const startOpening = async () => {
  fireEvent.click(await screen.findByRole("button", { name: m.savings_accounts_new() }));
  fireEvent.change(await screen.findByLabelText(m.savings_accounts_pupil()), {
    target: { value: "Si" },
  });
};

it("opens an account for a student found by name, and leads to the account a student already has", async () => {
  const siti = {
    id: "a",
    studentId: "s1",
    studentName: "Siti",
    balance: 0,
    status: "active",
    version: 1,
  };
  const created: { body: unknown; key: string | null }[] = [];
  server.use(
    http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
    http.get("*/savings/accounts", () => HttpResponse.json({ items: [siti] })),
    http.get("*/savings/accounts/:id", ({ params }) =>
      HttpResponse.json(
        params.id === "a" ? siti : { ...siti, id: "b", studentId: "s2", studentName: "Sinta" },
      ),
    ),
    http.get("*/savings/accounts/:id/movements", () => HttpResponse.json({ items: [] })),
    http.get("*/people/students", ({ request }) => {
      const url = new URL(request.url);
      expect(url.searchParams.get("status")).toBe("active");
      return HttpResponse.json({
        items: [
          { id: "s1", fullName: "Siti", gender: "female", status: "active", version: 1 },
          { id: "s2", fullName: "Sinta", gender: "female", status: "active", version: 1 },
        ],
      });
    }),
    http.post("*/savings/accounts", async ({ request }) => {
      created.push({ body: await request.json(), key: request.headers.get("Idempotency-Key") });
      return HttpResponse.json({ id: "b" }, { status: 201 });
    }),
  );
  const rights = {
    treasurer: true,
    principal: false,
    status: true,
    issue: true,
    block: true,
    sheet: true,
    passbook: true,
    create: true,
  };
  renderLive(
    <AccountsScreen unitId="unit-sd" canAct repository={{ ...liveSavingsAccountsApi, rights }} />,
  );
  await startOpening();
  fireEvent.click(await screen.findByRole("button", { name: /Siti.*Sudah punya rekening/ }));
  expect(
    await screen.findByRole("dialog", { name: m.savings_accounts_sheet_title() }),
  ).toBeVisible();
  expect(created).toEqual([]);
  fireEvent.click(screen.getByRole("button", { name: m.dialog_close() }));
  await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  await startOpening();
  fireEvent.click(await screen.findByRole("button", { name: /Sinta/ }));
  fireEvent.click(await screen.findByRole("button", { name: m.savings_accounts_new() }));
  expect(await screen.findByText(m.savings_accounts_opened())).toBeVisible();
  expect(created).toEqual([{ body: { studentId: "s2" }, key: expect.any(String) }]);
});
