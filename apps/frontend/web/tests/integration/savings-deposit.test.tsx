import { ApiError } from "@cendekia/api-client";
import type { CollectiveDeposit } from "@cendekia/api-client/finance";
import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { NuqsTestingAdapter } from "nuqs/adapters/testing";
import { describe, expect, it } from "vitest";

import { queryClient } from "~/api/query-client";
import { apiRepositories, type Repositories } from "~/api/repositories";
import { SavingsPage } from "~/features/savings";
import type { DepositForm } from "~/features/savings/model/deposit";
import { RepositoriesProvider } from "~/providers/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { accountsOf, balanceOf } from "../../mocks/demo/savings";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";

// Synthetic account id; the page is rendered with the app's real query client and toaster.
const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";
const OTHER_ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a70";
const UNIT_A = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a01";
const UNIT_B = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a02";

function page(repositories: Repositories, unit: string | null = null) {
  return (
    <QueryClientProvider client={queryClient}>
      <NuqsTestingAdapter searchParams={unit ? { unit } : {}} hasMemory>
        <RepositoriesProvider repositories={repositories}>
          <SavingsPage />
        </RepositoriesProvider>
      </NuqsTestingAdapter>
      <Toaster />
    </QueryClientProvider>
  );
}

/** The account IDs the account field suggests. */
function suggested() {
  const list = screen.getByLabelText(m.deposit_account()).getAttribute("list");
  return [...document.querySelectorAll<HTMLOptionElement>(`[id="${list}"] option`)].map(
    (o) => o.value,
  );
}

const submit = () => screen.getByRole("button", { name: m.deposit_submit() });

// A busy button keeps focus, so it is blocked with aria-disabled rather than the disabled attribute.
const isBlocked = (button: HTMLElement) => button.getAttribute("aria-disabled") === "true";

/** Fills the first line with one synthetic deposit and submits it. */
function fillAndSubmit() {
  fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
  fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
  fireEvent.click(submit());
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

describe("collective deposit", () => {
  it("confirms a saved deposit with its count", async () => {
    submitDeposit("10000");
    expect(await screen.findByText(m.deposit_saved({ count: 1 }))).toBeInTheDocument();
  });

  it("shows the server's reason when the deposit is refused, and keeps the form", async () => {
    server.use(
      http.post("*/savings/deposits/collective", () =>
        HttpResponse.json({ title: "Rekening tabungan tidak ditemukan" }, { status: 404 }),
      ),
    );
    submitDeposit("10000");
    expect(await screen.findByText("Rekening tabungan tidak ditemukan")).toBeInTheDocument();
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);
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
    const ids = (unitId: string) => accountsOf(store.read(), unitId).map((a) => a.id);
    const repositories = createDemoRepositories(store);
    const { rerender } = render(page(repositories, tk!.id));
    await waitFor(() => expect(suggested()).toEqual(ids(tk!.id)));
    const field = screen.getByLabelText(m.deposit_account());
    fireEvent.change(field, { target: { value: ids(tk!.id)[0] } });

    rerender(page(repositories, sd!.id));

    await waitFor(() => expect(suggested()).toEqual(ids(sd!.id)));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
  });

  it("keeps submit disabled while the previous unit's deposit is pending, and its completion leaves the new form alone", async () => {
    queryClient.clear();
    const { promise: pending, resolve: finish } = Promise.withResolvers<CollectiveDeposit>();
    let sends = 0;
    const repositories: Repositories = {
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: () => {
          sends += 1;
          return pending;
        },
      },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "10000" } });
    fireEvent.click(submit());
    await waitFor(() => expect(isBlocked(submit())).toBe(true));

    rerender(page(repositories, UNIT_B));
    const field = screen.getByLabelText(m.deposit_account());
    expect(field).toHaveValue("");
    expect(isBlocked(submit())).toBe(true);
    fireEvent.change(field, { target: { value: OTHER_ACCOUNT } });
    // A press while blocked sends nothing.
    fireEvent.click(submit());
    expect(sends).toBe(1);

    finish({ id: ACCOUNT, total: 10_000, count: 1 });

    // Submit comes back once A's deposit settles; A's own reset then only touches its unmounted form.
    await waitFor(() => expect(isBlocked(submit())).toBe(false));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(OTHER_ACCOUNT);
  });

  it("brings an unconfirmed deposit back, locked, with its key after switching units and back", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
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
    const retry = await screen.findByRole("button", { name: m.deposit_retry() });

    rerender(page(repositories, UNIT_B));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    rerender(page(repositories, UNIT_A));
    // The sent lines are back and locked, so the retry is the same deposit and not new lines under a used key.
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);
    expect(screen.getByLabelText(m.deposit_amount())).toHaveAttribute("readonly");
    expect(screen.getByText(m.deposit_unconfirmed())).toBeInTheDocument();
    expect(retry).not.toBeInTheDocument();
    fireEvent.click(screen.getByRole("button", { name: m.deposit_retry() }));

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
    // Once confirmed, the form empties and unlocks for the next deposit.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    expect(screen.getByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
  });

  it("empties the remounted form when a deposit sent before a unit switch is confirmed", async () => {
    queryClient.clear();
    const { promise: answer, resolve: confirm } = Promise.withResolvers<CollectiveDeposit>();
    const repositories: Repositories = {
      savings: { listAccounts: () => Promise.resolve([]), recordCollectiveDeposit: () => answer },
    };
    const { rerender } = render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(isBlocked(submit())).toBe(true));

    rerender(page(repositories, UNIT_B));
    rerender(page(repositories, UNIT_A));
    // Touching the remounted form must not keep the confirmed lines once the original request succeeds.
    const amount = screen.getByLabelText(m.deposit_amount());
    fireEvent.focus(amount);
    fireEvent.blur(amount);
    confirm({ id: ACCOUNT, total: 10_000, count: 1 });

    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
    expect(screen.getByLabelText(m.deposit_amount())).not.toHaveAttribute("readonly");
  });

  it("retries the original lines even if a field is changed after a lost answer", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          return sent.length === 1
            ? Promise.reject(new Error("network"))
            : Promise.resolve({ id: ACCOUNT, total: 10_000, count: 1 });
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    await screen.findByRole("button", { name: m.deposit_retry() });

    fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: "20000" } });
    fireEvent.click(screen.getByRole("button", { name: m.deposit_retry() }));

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
  });

  it("keeps a deposit unconfirmed when a retry is refused after a lost answer", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          if (sent.length === 1) return Promise.reject(new TypeError("Failed to fetch"));
          if (sent.length === 2) return Promise.reject(new ApiError(403, "Akses ditolak"));
          return Promise.resolve({ id: ACCOUNT, total: 10_000, count: 1 });
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    fireEvent.click(await screen.findByRole("button", { name: m.deposit_retry() }));
    await waitFor(() => expect(sent).toHaveLength(2));

    // The first attempt may have been recorded, so a refusal of the retry must not free its lines or its key.
    const retry = await screen.findByRole("button", { name: m.deposit_retry() });
    expect(screen.getByLabelText(m.deposit_amount())).toHaveAttribute("readonly");
    fireEvent.click(retry);
    await waitFor(() => expect(sent).toHaveLength(3));
    expect(sent[2]?.key).toBe(sent[0]?.key);
    expect(sent[2]?.form).toEqual(sent[0]?.form);
  });

  it("unlocks refused lines for correction and sends them under a new key", async () => {
    queryClient.clear();
    const sent: { key: string; form: DepositForm }[] = [];
    const repositories: Repositories = {
      savings: {
        listAccounts: () => Promise.resolve([]),
        recordCollectiveDeposit: (form, key) => {
          sent.push({ key, form });
          return sent.length === 1
            ? Promise.reject(new ApiError(422, "Nominal setoran tidak valid"))
            : Promise.resolve({ id: ACCOUNT, total: 20_000, count: 1 });
        },
      },
    };
    render(page(repositories, UNIT_A));
    fillAndSubmit();
    await waitFor(() => expect(sent).toHaveLength(1));
    await waitFor(() => expect(isBlocked(submit())).toBe(false));

    const amount = screen.getByLabelText(m.deposit_amount());
    expect(amount).not.toHaveAttribute("readonly");
    fireEvent.change(amount, { target: { value: "20000" } });
    fireEvent.click(submit());

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]?.key).not.toBe(sent[0]?.key);
    expect(sent[1]?.form.lines[0]?.amount).toBe(20_000);
  });
});
