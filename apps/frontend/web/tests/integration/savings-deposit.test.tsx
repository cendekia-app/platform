import { ApiError, configureApi } from "@cendekia/api-client";
import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { NuqsTestingAdapter } from "nuqs/adapters/testing";
import { describe, expect, it, vi } from "vitest";

import { queryClient } from "~/api/query-client";
import { apiRepositories, type Repositories } from "~/api/repositories";
import { PendingDepositsProvider, SavingsPage } from "~/features/savings";
import { accountChoices } from "~/features/savings/model/account-options";
import type { DepositForm } from "~/features/savings/model/deposit";
import { ClassScopeContext } from "~/hooks";
import { draftScope, readDraft, clearDrafts } from "~/lib/deposit-draft";
import { RepositoriesProvider } from "~/providers/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { accountsOf, balanceOf } from "../../mocks/demo/savings";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";

// The receipt links to the handovers page, which needs no router here.
vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => (
    <a href="/savings/handovers">{children}</a>
  ),
}));

// Synthetic account id; the page is rendered with the app's real query client and toaster.
const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
const OTHER_ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70";
const UNIT_A = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a01";
const UNIT_B = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a02";

function page(repositories: Repositories, unit: string | null = null, canDeposit = true) {
  return (
    <QueryClientProvider client={queryClient}>
      <NuqsTestingAdapter searchParams={unit ? { unit } : {}} hasMemory>
        <RepositoriesProvider repositories={repositories}>
          <PendingDepositsProvider>
            <SavingsPage canDeposit={canDeposit} />
          </PendingDepositsProvider>
        </RepositoriesProvider>
      </NuqsTestingAdapter>
      <Toaster />
    </QueryClientProvider>
  );
}

/** The students the account field suggests, by name. */
function suggested() {
  const list = screen.getByLabelText(m.deposit_account()).getAttribute("list");
  return [...document.querySelectorAll<HTMLOptionElement>(`[id="${list}"] option`)].map(
    (o) => o.value,
  );
}

const submit = () => screen.getByRole("button", { name: m.deposit_submit() });

/** Fills the first line with one synthetic deposit and submits it. */
function fillAndSubmit() {
  fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
  fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
  fireEvent.click(submit());
}

function scoped(classGroupId: string) {
  return (
    <ClassScopeContext value={{ chosen: true, className: "x", classGroupId }}>
      {page(apiRepositories)}
    </ClassScopeContext>
  );
}

function submitDeposit(
  amount: string,
  repositories: Repositories = apiRepositories,
  account = ACCOUNT,
) {
  render(page(repositories));
  fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: account } });
  fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: amount } });
  fireEvent.click(submit());
}

/** A promise settled from outside, to hold a response until the test lets it go. */
function deferred() {
  const { promise, resolve } = Promise.withResolvers<void>();
  return { promise, release: resolve };
}

describe("collective deposit", () => {
  it("restores 30 roster amounts and replays an uncertain deposit unchanged after reload", async () => {
    queryClient.clear();
    clearDrafts();
    const items = Array.from({ length: 30 }, (_, i) => ({
      accountId: crypto.randomUUID(),
      accountStatus: "active" as const,
      basis: "student_weekday_median" as const,
      depositedTodayAmount: 0,
      studentId: crypto.randomUUID(),
      studentName: "Murid " + String(i + 1),
      suggestedAmount: 5000,
    }));
    const post = vi
      .fn<Repositories["savings"]["recordCollectiveDeposit"]>()
      .mockRejectedValueOnce(new TypeError("dropped"))
      .mockResolvedValueOnce({
        id: crypto.randomUUID(),
        count: 30,
        total: 155000,
        postedOn: "2027-01-11",
      });
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: async () =>
          items.map((i) => ({
            id: i.accountId,
            studentName: i.studentName,
            nis: "",
            classGroup: "7A",
          })),
        collection: async () => ({ user: ACCOUNT, roster: { items, postedOn: "2027-01-11" } }),
        recordCollectiveDeposit: post,
      },
    };
    const view = () =>
      render(
        <ClassScopeContext value={{ chosen: true, className: "7A", classGroupId: OTHER_ACCOUNT }}>
          {page(repositories, UNIT_A)}
        </ClassScopeContext>,
      );
    const first = view();
    const input = await screen.findByLabelText("Murid 1, baris 1");
    expect(input).toHaveValue("5000");
    fireEvent.change(input, { target: { value: "Rp 10.000" } });
    const scope = draftScope(ACCOUNT, UNIT_A, OTHER_ACCOUNT);
    const draft = readDraft(scope);
    expect(draft?.lines).toHaveLength(30);
    expect(screen.getByText(m.deposit_expiry())).toBeVisible();
    expect(window.dispatchEvent(new Event("beforeunload", { cancelable: true }))).toBe(false);
    expect(sessionStorage.getItem(scope)).not.toContain("Murid");
    expect(readDraft(draftScope(ACCOUNT, UNIT_B, OTHER_ACCOUNT))).toBeNull();
    first.unmount();
    const second = view();
    expect(await screen.findByLabelText("Murid 1, baris 1")).toHaveValue("10000");
    fireEvent.click(screen.getByText(m.deposit_review()));
    expect(post).not.toHaveBeenCalled();
    let offline: ReturnType<typeof view>;
    const online = vi.spyOn(navigator, "onLine", "get").mockReturnValue(false);
    try {
      fireEvent.click(screen.getByText(m.deposit_confirm()));
      await screen.findByText(m.deposit_offline());
      expect(post).not.toHaveBeenCalled();
      second.unmount();
      offline = view();
      await screen.findByText(m.deposit_offline());
      expect(screen.getByLabelText("Murid 1, baris 1")).toHaveValue("10000");
    } finally {
      online.mockRestore();
    }
    fireEvent(window, new Event("online"));
    await screen.findByText(m.deposit_unknown());
    expect(screen.getByLabelText("Murid 1, baris 1")).toHaveAttribute("readonly");
    expect(post).toHaveBeenCalledExactlyOnceWith(
      { classGroupId: OTHER_ACCOUNT, lines: draft?.lines },
      draft?.key,
      UNIT_A,
    );
    offline.unmount();
    view();
    await screen.findByText(m.deposit_receipt_title());
    expect(post).toHaveBeenCalledTimes(2);
    expect(post.mock.calls[1]).toEqual(post.mock.calls[0]);
    expect(readDraft(scope)).toBeNull();
    expect(window.dispatchEvent(new Event("beforeunload", { cancelable: true }))).toBe(true);
  });

  it("names the visible class task and distinguishes repeated fields", async () => {
    render(page(apiRepositories));
    expect(screen.getByRole("heading", { name: m.nav_class_deposits() })).toBeInTheDocument();
    fireEvent.click(screen.getByText(m.deposit_add_line()));
    expect(await screen.findByLabelText("Nominal, baris 2")).toBeInTheDocument();
    expect(screen.getByLabelText("Nama murid, baris 1")).toBeInTheDocument();
  });

  it("focuses the new account field when adding a row without losing values or submitting", async () => {
    queryClient.clear();
    const post = vi.fn<Repositories["savings"]["recordCollectiveDeposit"]>();
    render(
      page({
        ...apiRepositories,
        savings: { ...apiRepositories.savings, recordCollectiveDeposit: post },
      }),
    );
    const firstAccount = screen.getByLabelText(m.deposit_account());
    const firstAmount = screen.getByLabelText(m.deposit_amount());
    expect(firstAccount).not.toHaveFocus();
    fireEvent.change(firstAmount, { target: { value: "15000" } });

    const add = screen.getByRole("button", { name: m.deposit_add_line() });
    add.focus();
    fireEvent.click(add);

    const secondAccount = await screen.findByLabelText("Nama murid, baris 2");
    expect(secondAccount).toHaveFocus();
    expect(screen.getByLabelText("Nominal, baris 1")).toHaveValue("15000");
    expect(post).not.toHaveBeenCalled();
  });

  it("does not grab focus on initial, locked, restored, or reset deposit forms", async () => {
    queryClient.clear();
    const sent: DepositForm[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form) => {
          sent.push(form);
          return sent.length === 1
            ? Promise.reject(new TypeError("Failed to fetch"))
            : Promise.resolve({ id: "deposit-1", total: 10_000, count: 1 });
        },
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    expect(screen.getByLabelText(m.deposit_account())).not.toHaveFocus();

    fillAndSubmit();
    const resend = await screen.findByRole("button", { name: m.deposit_resend() });
    expect(screen.getByLabelText(m.deposit_account())).not.toHaveFocus();

    // Restoring an unconfirmed deposit on return to the unit must not steal focus.
    rerender(page(repositories, UNIT_B));
    rerender(page(repositories, UNIT_A));
    expect(screen.getByLabelText(m.deposit_account())).not.toHaveFocus();

    resend.focus();
    fireEvent.click(screen.getByRole("button", { name: m.deposit_resend() }));
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    expect(screen.getByLabelText(m.deposit_account())).not.toHaveFocus();
  });

  it.each(["Rp 10.000,00", "-5000", "1e3", "١00"])(
    "keeps invalid input %s visible without sending",
    async (raw) => {
      const post = vi.fn<Repositories["savings"]["recordCollectiveDeposit"]>().mockResolvedValue({
        id: crypto.randomUUID(),
        count: 1,
        postedOn: "2027-01-11",
        total: 10000,
      });
      render(
        page({
          ...apiRepositories,
          savings: { ...apiRepositories.savings, recordCollectiveDeposit: post },
        }),
      );
      fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
      const amount = screen.getByLabelText(m.deposit_amount());
      fireEvent.change(amount, { target: { value: "5000" } });
      fireEvent.change(amount, { target: { value: raw } });
      expect(amount).toHaveValue(raw);
      fireEvent.click(submit());
      await waitFor(() => expect(amount).toHaveAttribute("aria-invalid", "true"));
      expect(post).not.toHaveBeenCalled();
      fireEvent.change(amount, { target: { value: "Rp 10.000" } });
      fireEvent.click(submit());
      await waitFor(() =>
        expect(post).toHaveBeenCalledExactlyOnceWith(
          { lines: [{ accountId: ACCOUNT, amount: 10000 }] },
          expect.any(String),
          null,
        ),
      );
    },
  );

  it("shows a reader the page without the deposit form", () => {
    render(page(apiRepositories, null, false));
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();
  });

  it("says the account list is unavailable on a 501 instead of showing an empty unit", async () => {
    queryClient.clear();
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json(
          {
            status: 501,
            type: "https://cendekia.app/problems/not-implemented",
            title: "Fitur ini belum tersedia",
          },
          { status: 501, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    render(page(apiRepositories));
    expect(await screen.findByText(m.savings_accounts_unavailable())).toBeInTheDocument();
    expect(screen.queryByText(/Diperbarui/)).not.toBeInTheDocument();
    expect(screen.queryByText(m.savings_accounts_empty())).not.toBeInTheDocument();
  });

  it("lists the unit's accounts from the API, narrowed by class id", async () => {
    queryClient.clear();
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json({
          items: [{ id: ACCOUNT, studentId: "s1", studentName: "Aisyah Putri", balance: 1000 }],
        }),
      ),
    );
    render(page(apiRepositories));
    expect(await screen.findByText("Aisyah Putri")).toBeInTheDocument();
  });

  it("shows the access state when the API refuses the account list", async () => {
    queryClient.clear();
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json(
          {
            status: 403,
            type: "https://cendekia.app/problems/forbidden",
            title: "Anda tidak punya akses",
          },
          { status: 403, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    render(page(apiRepositories));
    expect(await screen.findByText(m.status_forbidden_title())).toBeInTheDocument();
  });

  it("confirms a saved deposit with its count", async () => {
    submitDeposit("10000");
    expect(await screen.findByText(m.deposit_saved({ count: 1 }))).toBeInTheDocument();
  });

  it("describes rejected fields and submits only the corrected deposit", async () => {
    const sent: { unit: string | null; key: string | null; form: unknown }[] = [];
    server.use(
      http.post("*/savings/deposits/collective", async ({ request }) => {
        sent.push({
          unit: request.headers.get("X-Unit-ID"),
          key: request.headers.get("Idempotency-Key"),
          form: await request.json(),
        });
        return HttpResponse.json({ id: "deposit-1", total: 10_000, count: 1 }, { status: 201 });
      }),
    );
    render(page(apiRepositories, UNIT_A));
    const account = screen.getByLabelText(m.deposit_account());
    const amount = screen.getByLabelText(m.deposit_amount());

    fireEvent.change(account, { target: { value: "bukan-rekening" } });
    fireEvent.change(amount, { target: { value: "0" } });
    fireEvent.click(submit());

    await waitFor(() => expect(account).toHaveAccessibleDescription(m.deposit_account_invalid()));
    expect(amount).toHaveAccessibleDescription(/Masukkan nominal antara.*100\.000\.000/);
    expect(account).toHaveAttribute("aria-invalid", "true");
    expect(amount).toHaveAttribute("aria-invalid", "true");
    expect(account).toHaveValue("bukan-rekening");
    expect(sent).toEqual([]);

    fillAndSubmit();

    expect(await screen.findByText(m.deposit_saved({ count: 1 }))).toBeInTheDocument();
    expect(sent).toEqual([
      {
        unit: UNIT_A,
        key: expect.stringMatching(/.+/),
        form: { lines: [{ accountId: ACCOUNT, amount: 10_000 }] },
      },
    ]);
    await waitFor(() => expect(account).toHaveValue(""));
    expect(amount).toHaveValue("");
    expect(account).not.toHaveAccessibleDescription();
    expect(amount).not.toHaveAccessibleDescription();
  });

  it("shows the receipt from the response with the next step to the treasurer", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json(
          {
            id: "deposit-1",
            count: 1,
            total: 10_000,
            lines: [
              {
                accountId: ACCOUNT,
                amount: 10_000,
                depositLineId: "l1",
                journalId: "j1",
                receiptId: "r1",
                receiptNumber: "RC-0007",
                status: "pending",
              },
            ],
          },
          { status: 201 },
        ),
      ),
    );
    submitDeposit("10000");
    expect(await screen.findByText(m.deposit_receipt_title())).toBeInTheDocument();
    expect(screen.getByText(m.deposit_receipt_number({ number: "RC-0007" }))).toBeInTheDocument();
    expect(screen.getByRole("link", { name: m.deposit_next_step() })).toBeInTheDocument();
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    fireEvent.click(screen.getByRole("button", { name: m.deposit_another() }));
    expect(screen.queryByText(m.deposit_receipt_title())).toBeNull();
  });

  it("lets the wali kelas pick a student by name and sends the account behind it, in the chosen class", async () => {
    queryClient.clear();
    const sent: unknown[] = [];
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json({
          items: [
            {
              id: ACCOUNT,
              studentId: "s1",
              studentName: "Aisyah Putri",
              classGroupId: "c1",
              balance: 0,
            },
          ],
        }),
      ),
      http.post("*/savings/deposits/collective", async ({ request }) => {
        sent.push(await request.json());
        return HttpResponse.json({ id: "d", count: 1, total: 10_000 }, { status: 201 });
      }),
    );
    render(page(apiRepositories));
    await waitFor(() => expect(suggested()).toEqual(["Aisyah Putri"]));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), {
      target: { value: "Aisyah Putri" },
    });
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("Aisyah Putri");
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(submit());
    expect(await screen.findByText(m.deposit_receipt_title())).toBeInTheDocument();
    expect(sent).toEqual([{ lines: [{ accountId: ACCOUNT, amount: 10_000 }] }]);
  });

  it("drops unsent lines when the class changes, so class A's lines never post as class B's", async () => {
    queryClient.clear();
    const { rerender } = render(scoped("0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11"));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    rerender(scoped("0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a12"));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("");
  });

  it("keeps the receipt of a deposit that was recorded while the class was switched, for its own class only", async () => {
    queryClient.clear();
    const CLASS_A = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
    const CLASS_B = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a12";
    const { promise: answer, release } = deferred();
    server.use(
      http.post("*/savings/deposits/collective", async () => {
        await answer;
        return HttpResponse.json(
          {
            id: "deposit-1",
            count: 1,
            total: 10_000,
            classGroupId: CLASS_A,
            lines: [
              {
                accountId: ACCOUNT,
                amount: 10_000,
                depositLineId: "l1",
                journalId: "j1",
                receiptId: "r1",
                receiptNumber: "RC-0099",
                status: "pending",
              },
            ],
          },
          { status: 201 },
        );
      }),
    );
    const { rerender } = render(scoped(CLASS_A));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(submit());
    rerender(scoped(CLASS_B));
    release();
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    // Class B never sees class A's receipt; coming back to class A shows it.
    expect(screen.queryByText(m.deposit_receipt_title())).toBeNull();
    rerender(scoped(CLASS_A));
    expect(await screen.findByText(m.deposit_receipt_number({ number: "RC-0099" }))).toBeVisible();
  });

  it("names the line of a student outside the class", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json(
          {
            status: 422,
            type: "https://cendekia.app/problems/student-not-in-class",
            title: "Ada murid yang bukan anggota kelas ini",
            errors: [{ location: "body.lines[0].accountId", message: "x" }],
          },
          { status: 422, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    submitDeposit("10000");
    const account = screen.getByLabelText(m.deposit_account());
    await waitFor(() => expect(account).toHaveAccessibleDescription(m.deposit_not_in_class()));
    expect(account).toHaveAttribute("aria-invalid", "true");
  });

  it("shows the server's reason when the deposit is refused, and keeps the form", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json({ title: "Rekening tabungan tidak ditemukan" }, { status: 404 }),
      ),
    );
    submitDeposit("10000");
    expect(await screen.findByText("Rekening tabungan tidak ditemukan")).toBeInTheDocument();
    expect(screen.getByLabelText(m.deposit_account())).not.toHaveValue("");
  });

  it("offers the unit's accounts and records the deposit in the demo store in mock mode", async () => {
    queryClient.clear();
    const store = createDemoStore(scenario.tenants[0]!);
    const unit = store.read().units[0]!;
    const accounts = accountsOf(store.read(), unit.id);
    const before = balanceOf(store.read(), accounts[0]!.id);

    submitDeposit("10000", createDemoRepositories(store), accounts[0]!.id);

    expect(await screen.findByText(m.deposit_saved({ count: 1 }))).toBeInTheDocument();
    expect(balanceOf(store.read(), accounts[0]!.id)).toBe(before + 10_000);
    await waitFor(() => expect(suggested()).toHaveLength(accounts.length));
  });

  it("suggests the new unit's accounts and clears the picked ones when the unit switches", async () => {
    queryClient.clear();
    const store = createDemoStore(scenario.tenants[0]!);
    const [tk, sd] = store.read().units;
    const names = (unitId: string) =>
      accountChoices(accountsOf(store.read(), unitId)).map((c) => c.label);
    const repositories = createDemoRepositories(store);
    const { rerender } = render(page(repositories, tk!.id));
    await waitFor(() => expect(suggested()).toEqual(names(tk!.id)));
    const field = screen.getByLabelText(m.deposit_account());
    fireEvent.change(field, { target: { value: names(tk!.id)[0] } });

    rerender(page(repositories, sd!.id));

    await waitFor(() => expect(suggested()).toEqual(names(sd!.id)));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
  });

  it("keeps submit disabled while the previous unit's deposit is pending, and its completion leaves the new form alone", async () => {
    queryClient.clear();
    const { promise: pending, resolve: finish } = Promise.withResolvers<CollectiveDeposit>();
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: () => pending,
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(submit());
    await waitFor(() => expect(submit()).toBeDisabled());

    rerender(page(repositories, UNIT_B));
    const field = screen.getByLabelText(m.deposit_account());
    expect(field).toHaveValue("");
    expect(submit()).toBeDisabled();
    fireEvent.change(field, { target: { value: OTHER_ACCOUNT } });

    finish({ id: ACCOUNT, total: 10_000, count: 1 });

    // Submit comes back once A's deposit settles; A's own reset then only touches its unmounted form.
    await waitFor(() => expect(submit()).toBeEnabled());
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(OTHER_ACCOUNT);
  });

  it("brings an unconfirmed deposit back with its key after switching units and back", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          // The first answer is lost, as if the server committed it but the connection dropped.
          return sent.length === 1
            ? Promise.reject(new Error("network"))
            : Promise.resolve({ id: ACCOUNT, total: 10_000, count: 1 });
        },
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(sent).toHaveLength(1));
    await screen.findByRole("button", { name: m.deposit_resend() });

    rerender(page(repositories, UNIT_B));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    rerender(page(repositories, UNIT_A));
    // The sent lines are back, locked, so the retry is the same deposit and not new lines under a used key.
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("10000");
    fireEvent.click(screen.getByRole("button", { name: m.deposit_resend() }));

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
    // Once confirmed, the form empties and the next deposit gets a new key.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
  });

  it("keeps a restored form empty after its resend is confirmed, so an unedited submit sends nothing", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          return sent.length === 1
            ? Promise.reject(new TypeError("Failed to fetch"))
            : Promise.resolve({ id: "deposit-1", total: 10_000, count: 1 });
        },
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fillAndSubmit();
    await screen.findByRole("button", { name: m.deposit_resend() });
    // A new form opens on the held lines, as after a switch to another unit and back.
    rerender(page(repositories, UNIT_B));
    rerender(page(repositories, UNIT_A));
    fireEvent.click(screen.getByRole("button", { name: m.deposit_resend() }));
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));

    rerender(page(repositories, UNIT_A));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("");
    fireEvent.click(submit());
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(sent).toHaveLength(2);
  });

  it("locks a deposit whose answer was lost and resends exactly the sent lines under the same key", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          // The server committed the first attempt, but its answer was lost on the way back.
          return sent.length === 1
            ? Promise.reject(new TypeError("Failed to fetch"))
            : Promise.resolve({ id: "deposit-1", total: 10_000, count: 1 });
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    const resend = await screen.findByRole("button", { name: m.deposit_resend() });

    // The outcome is unknown, so the sent lines are locked: they cannot be edited into another deposit.
    const amount = screen.getByLabelText(m.deposit_amount());
    expect(amount).toHaveAttribute("readonly");
    expect(screen.getByLabelText(m.deposit_account())).toHaveAttribute("readonly");
    fireEvent.change(amount, { target: { value: "20000" } });
    expect(amount).toHaveValue("10000");
    expect(screen.queryByRole("button", { name: m.deposit_submit() })).not.toBeInTheDocument();

    fireEvent.click(resend);
    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
    expect(sent[1]!.form.lines).toEqual([{ accountId: ACCOUNT, amount: 10_000 }]);
    // Confirmed: the recorded lines leave the form, which unlocks for the next deposit under a new key.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    expect(screen.getByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
    expect(screen.getByRole("button", { name: m.deposit_submit() })).toBeEnabled();
  });

  it.each([401, 403, 404])(
    "keeps a deposit locked when its resend gets a %i, which comes before the key is read",
    async (status) => {
      queryClient.clear();
      const sent: { key: string; form: DepositForm }[] = [];
      const repositories: Repositories = {
        ...apiRepositories,
        savings: {
          listAccounts: () => Promise.resolve([]),
          recordCollectiveDeposit: (form, key) => {
            sent.push({ key, form });
            // The first answer is lost; the resend is turned away before the server looks at its key.
            return Promise.reject(
              sent.length === 1
                ? new TypeError("Failed to fetch")
                : new ApiError(status, `Ditolak ${status}`),
            );
          },
        },
      };
      render(page(repositories, UNIT_A));
      fillAndSubmit();
      fireEvent.click(await screen.findByRole("button", { name: m.deposit_resend() }));
      await waitFor(() => expect(sent).toHaveLength(2));
      expect(await screen.findByText(`Ditolak ${status}`)).toBeInTheDocument();

      // The refusal says nothing about the first attempt, so the lines stay tied to their key.
      expect(screen.getByRole("button", { name: m.deposit_resend() })).toBeInTheDocument();
      expect(screen.getByLabelText(m.deposit_amount())).toHaveAttribute("readonly");
    },
  );

  it.each([401, 403])(
    "releases the key when the first attempt gets a %i, since nothing was sent under it before",
    async (status) => {
      queryClient.clear();
      const repositories: Repositories = {
        ...apiRepositories,
        savings: {
          listAccounts: () => Promise.resolve([]),
          recordCollectiveDeposit: () => Promise.reject(new ApiError(status, `Ditolak ${status}`)),
        },
      };
      render(page(repositories, UNIT_A));
      fillAndSubmit();
      expect(await screen.findByText(`Ditolak ${status}`)).toBeInTheDocument();

      expect(screen.queryByRole("button", { name: m.deposit_resend() })).not.toBeInTheDocument();
      expect(screen.getByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
    },
  );

  it("keeps a deposit locked when its resend is refused with a 422, since the first attempt may have counted", async () => {
    queryClient.clear();
    const sent: string[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (_, key) => {
          sent.push(key);
          // The first answer is lost; by the resend the account was closed, so validation refuses it.
          return Promise.reject(
            sent.length === 1
              ? new TypeError("Failed to fetch")
              : new ApiError(422, "Rekening sudah ditutup"),
          );
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    fireEvent.click(await screen.findByRole("button", { name: m.deposit_resend() }));
    expect(await screen.findByText("Rekening sudah ditutup")).toBeInTheDocument();

    expect(sent).toEqual([sent[0], sent[0]]);
    expect(screen.getByRole("button", { name: m.deposit_resend() })).toBeInTheDocument();
    expect(screen.getByLabelText(m.deposit_amount())).toHaveAttribute("readonly");
  });

  it("resends a held deposit to the unit it was made for, even after the active unit moved", async () => {
    queryClient.clear();
    const units: (string | null)[] = [];
    server.use(
      http.post("*/savings/deposits/collective", ({ request }) => {
        units.push(request.headers.get("X-Unit-ID"));
        return units.length === 1
          ? HttpResponse.error()
          : HttpResponse.json({ id: "deposit-1", total: 10_000, count: 1 }, { status: 201 });
      }),
    );
    configureApi({ getUnitId: () => UNIT_A });
    render(page(apiRepositories, UNIT_A));
    fillAndSubmit();
    const resend = await screen.findByRole("button", { name: m.deposit_resend() });

    // The shell has already moved the API to another unit when the resend goes out.
    configureApi({ getUnitId: () => UNIT_B });
    fireEvent.click(resend);

    await waitFor(() => expect(units).toEqual([UNIT_A, UNIT_A]));
    // Confirmed in its own unit, the form unlocks for the next deposit.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    configureApi({ getUnitId: () => null });
  });

  it("keeps restored lines to correct when their first attempt is refused after a switch back", async () => {
    queryClient.clear();
    const call: { refuse?: (error: Error) => void } = {};
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: () =>
          new Promise((_, reject) => {
            call.refuse = reject;
          }),
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(call.refuse).toBeDefined());
    rerender(page(repositories, UNIT_B));
    rerender(page(repositories, UNIT_A));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);

    call.refuse?.(new ApiError(422, "Nominal terlalu besar"));
    expect(await screen.findByText("Nominal terlalu besar")).toBeInTheDocument();

    // The key is released, and the restored lines stay on the untouched form to be corrected.
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("10000");
    expect(screen.getByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
  });

  it("keeps a restored form empty after its corrected lines are confirmed, so an unedited submit sends nothing", async () => {
    queryClient.clear();
    const call: { refuse?: (error: Error) => void } = {};
    const sent: DepositForm[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form) => {
          sent.push(form);
          if (sent.length > 1) return Promise.resolve({ id: "deposit-1", total: 5_000, count: 1 });
          return new Promise((_, reject) => {
            call.refuse = reject;
          });
        },
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(call.refuse).toBeDefined());
    // A new form opens on the lines in flight, then their first attempt is refused and they are corrected.
    rerender(page(repositories, UNIT_B));
    rerender(page(repositories, UNIT_A));
    call.refuse?.(new ApiError(422, "Nominal terlalu besar"));
    await screen.findByText("Nominal terlalu besar");
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "5000" } });
    fireEvent.click(submit());
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));

    rerender(page(repositories, UNIT_A));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("");
    fireEvent.click(submit());
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(sent).toHaveLength(2);
  });

  it("releases the key of a refused deposit and sends the corrected lines under a new one", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      ...apiRepositories,
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          // The first attempt is refused, so the server recorded nothing under its key.
          return sent.length === 1
            ? Promise.reject(
                new ApiError(422, "Setoran belum bisa dicatat", "nominal terlalu besar"),
              )
            : Promise.resolve({ id: "deposit-1", total: 5_000, count: 1 });
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(sent).toHaveLength(1));
    expect(await screen.findByText("Setoran belum bisa dicatat")).toBeInTheDocument();

    // The person's lines stay, unlocked, so they can correct them.
    const amount = screen.getByLabelText(m.deposit_amount());
    await waitFor(() => expect(amount).not.toHaveAttribute("readonly"));
    expect(amount).toHaveValue("10000");
    fireEvent.change(amount, { target: { value: "5000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]!.form.lines).toEqual([{ accountId: ACCOUNT, amount: 5_000 }]);
    expect(sent[1]!.key).not.toBe(sent[0]!.key);
  });
});

describe("deposit receipt identity and print/share", () => {
  const CLASS = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a11";
  const DEPOSIT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5aaa";
  const OPTION = "Aisyah Putri · Kelas 4A";
  const recorded = {
    id: DEPOSIT,
    count: 1,
    total: 10_000,
    classGroupId: CLASS,
    postedOn: "2027-01-11",
    lines: [
      {
        accountId: ACCOUNT,
        amount: 10_000,
        depositLineId: "l1",
        journalId: "j1",
        receiptId: "r1",
        receiptNumber: "RC-0007",
        status: "pending",
      },
    ],
  };

  const inClass = (name: string) => (
    <ClassScopeContext value={{ chosen: true, className: name, classGroupId: CLASS }}>
      {page(apiRepositories)}
    </ClassScopeContext>
  );

  function recordWithClass(className: string) {
    queryClient.clear();
    server.use(
      http.get("*/savings/accounts", () =>
        HttpResponse.json({
          items: [
            {
              id: ACCOUNT,
              studentId: "s1",
              studentName: "Aisyah Putri",
              classGroupId: CLASS,
              balance: 1000,
            },
          ],
        }),
      ),
      http.get("*/class-groups", () =>
        HttpResponse.json({ items: [{ id: CLASS, name: className }] }),
      ),
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json(recorded, { status: 201 }),
      ),
    );
    const result = render(inClass(className));
    return { ...result, view: inClass };
  }

  async function submitAndWaitForReceipt() {
    await waitFor(() => expect(suggested()).toContain(OPTION));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), {
      target: { value: OPTION },
    });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(submit());
    await screen.findByText(m.deposit_receipt_title());
  }

  it("shows the class, date, deposit code and each student's name, and keeps them after a class switch", async () => {
    const { rerender, view } = recordWithClass("Kelas 4A");
    await submitAndWaitForReceipt();
    const receipt = screen.getByRole("region", { name: m.deposit_receipt_title() });
    expect(receipt).toHaveTextContent("Kelas 4A");
    expect(receipt).toHaveTextContent("11 Januari 2027");
    expect(receipt).toHaveTextContent("0193F1C2");
    expect(receipt).toHaveTextContent("Aisyah Putri");
    expect(receipt).toHaveTextContent("RC-0007");
    // The header now names another class for the same class group: the receipt keeps what it was sent with.
    rerender(view("Kelas 5B"));
    expect(screen.getByRole("region", { name: m.deposit_receipt_title() })).toHaveTextContent(
      "Kelas 4A",
    );
  });

  it("reads the receipts PDF of the deposit and opens it", async () => {
    const asked: string[] = [];
    server.use(
      http.get("*/savings/deposits/:id/receipts", ({ params }) => {
        asked.push(String(params.id));
        return new HttpResponse(new Blob(["%PDF-1.4"]), {
          headers: { "Content-Type": "application/pdf" },
        });
      }),
    );
    const open = vi.spyOn(window, "open").mockReturnValue(null);
    URL.createObjectURL = vi.fn<() => string>(() => "blob:receipt");
    URL.revokeObjectURL = vi.fn<(url: string) => void>();
    recordWithClass("Kelas 4A");
    await submitAndWaitForReceipt();
    fireEvent.click(screen.getByRole("button", { name: m.deposit_receipt_print() }));
    await waitFor(() => expect(open).toHaveBeenCalledWith("blob:receipt", "_blank", "noopener"));
    expect(asked).toEqual([DEPOSIT]);
    open.mockRestore();
  });

  it.each([
    [403, () => m.deposit_receipt_forbidden()],
    [404, () => m.deposit_receipt_missing()],
    [501, () => m.deposit_receipt_unavailable()],
  ])("says what to do when the receipts answer %i", async (status, text) => {
    server.use(
      http.get("*/savings/deposits/:id/receipts", () =>
        HttpResponse.json(
          { status, title: "x", type: "https://cendekia.app/problems/x" },
          { status, headers: { "Content-Type": "application/problem+json" } },
        ),
      ),
    );
    recordWithClass("Kelas 4A");
    await submitAndWaitForReceipt();
    fireEvent.click(screen.getByRole("button", { name: m.deposit_receipt_print() }));
    expect(await screen.findByRole("alert")).toHaveTextContent(text());
    // The receipt itself stays readable on the page.
    expect(screen.getByText(m.deposit_receipt_number({ number: "RC-0007" }))).toBeVisible();
  });
});
