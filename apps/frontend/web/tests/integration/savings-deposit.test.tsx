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
import { RepositoriesProvider } from "~/providers/repositories";

import { createDemoRepositories } from "../../mocks/demo/repositories";
import { accountsOf, balanceOf } from "../../mocks/demo/savings";
import { scenario } from "../../mocks/demo/scenario";
import { createDemoStore } from "../../mocks/demo/store";
import { server } from "../../mocks/server";

// Synthetic account id; the page is rendered with the app's real query client and toaster.
const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";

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

function submitDeposit(
  amount: string,
  repositories: Repositories = apiRepositories,
  account = ACCOUNT,
) {
  render(page(repositories));
  fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: account } });
  fireEvent.change(screen.getByLabelText(m.deposit_amount()), { target: { value: amount } });
  fireEvent.click(screen.getByRole("button", { name: m.deposit_submit() }));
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
});
