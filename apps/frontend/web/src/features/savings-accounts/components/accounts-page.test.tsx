import { formatRupiah } from "@cendekia/i18n";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import type { ReactElement } from "react";
import { describe, expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { liveSavingsAccountsApi } from "../hooks/savings-accounts-api";
import type { SavingsAccountsRepository } from "../model/savings-accounts-repository";
import { AccountsPage } from "./accounts-page";
import { LiveAccounts } from "./live-accounts";

const renderLive = (ui: ReactElement) =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      {ui}
      <Toaster />
    </QueryClientProvider>,
  );
const openMenu = (trigger: HTMLElement) => fireEvent.keyDown(trigger, { key: "Enter" });

describe("AccountsPage", () => {
  it("opens a live account from the list and keeps its internal id off the screen", async () => {
    const row = {
      id: "acc-live-1",
      nis: "student-uuid",
      name: "Siti Rahma",
      classCode: "5A",
      balance: 325000,
      status: "active" as const,
    };
    const getAccount = vi.fn<SavingsAccountsRepository["getAccount"]>().mockResolvedValue(row);
    const liveRepo: SavingsAccountsRepository = {
      listLive: () => Promise.resolve([row]),
      getAccount,
    };
    renderLive(<LiveAccounts repository={liveRepo} unitId="unit-sd" />);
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
      getAccount: () => Promise.resolve(null),
    };
    const row = {
      id: "a1",
      nis: "",
      name: "Aisyah Putri",
      classCode: "4A",
      balance: 47000,
      status: "active" as const,
    };
    const { unmount } = renderLive(
      <LiveAccounts repository={{ ...base, listLive: () => Promise.resolve([row]) }} />,
    );
    expect(await screen.findByRole("button", { name: /Aisyah Putri/ })).toBeVisible();
    expect(screen.getByText(formatRupiah(47000))).toBeVisible();
    unmount();
    renderLive(<LiveAccounts repository={{ ...base, listLive: () => Promise.resolve(null) }} />);
    expect(await screen.findByText(m.savings_accounts_unavailable())).toBeVisible();
  });

  it("uses the account API by default", async () => {
    server.use(
      http.get("*/roster/class-groups", () => HttpResponse.json({ items: [] })),
      http.get("*/savings/accounts", () => HttpResponse.json({ items: [] })),
    );
    renderLive(<AccountsPage />);
    expect(await screen.findByText(m.savings_accounts_empty())).toBeVisible();
  });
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
    <LiveAccounts
      unitId="unit-sd"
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
      <LiveAccounts
        unitId="unit-sd"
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
  renderLive(<LiveAccounts unitId="unit-sd" repository={{ ...liveSavingsAccountsApi, rights }} />);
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
