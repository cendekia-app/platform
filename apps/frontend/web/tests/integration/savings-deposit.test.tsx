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
import { PendingDepositsProvider, SavingsPage } from "~/features/savings";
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
          <PendingDepositsProvider>
            <SavingsPage />
          </PendingDepositsProvider>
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
    await waitFor(() => expect(submit()).toBeEnabled());

    rerender(page(repositories, UNIT_B));
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue("");
    rerender(page(repositories, UNIT_A));
    // The sent lines are back, so the retry is the same deposit and not new lines under a used key.
    expect(screen.getByLabelText(m.deposit_account())).toHaveValue(ACCOUNT);
    expect(screen.getByLabelText(m.deposit_amount())).toHaveValue("10000");
    fireEvent.click(submit());

    await waitFor(() => expect(sent).toHaveLength(2));
    expect(sent[1]).toEqual(sent[0]);
    // Once confirmed, the form empties and the next deposit gets a new key.
    await waitFor(() => expect(screen.getByLabelText(m.deposit_account())).toHaveValue(""));
  });
});
