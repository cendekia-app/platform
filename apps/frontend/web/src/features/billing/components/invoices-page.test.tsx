import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within, waitFor } from "@testing-library/react";
import { NuqsTestingAdapter } from "nuqs/adapters/testing";
import { expect, it } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoBilling } from "../../../../mocks/demo/billing";
import type { BillingRepository } from "../model/billing-repository";
import { splitInvoices } from "../model/invoices";
import { InvoicesPage } from "./invoices-page";

const all = { unit: null, foundation: "demo-foundation" };
const show = (over: Partial<BillingRepository> = {}) =>
  render(
    <NuqsTestingAdapter hasMemory>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <RepositoriesProvider
          repositories={{ ...apiRepositories, billing: { ...demoBilling(), ...over } }}
        >
          <InvoicesPage from={all} />
        </RepositoriesProvider>
      </QueryClientProvider>
    </NuqsTestingAdapter>,
  );

it("puts what is due first and opens an invoice with its calculation and payments", async () => {
  show();
  const due = await screen.findByRole("button", { name: /CDK-2026-0002/ });
  expect(due).toHaveTextContent(/Rp\s580\.000/);
  fireEvent.click(due);
  expect(await screen.findByRole("heading", { level: 1, name: /CDK-2026-0002/ })).toBeVisible();
  expect(await screen.findAllByText(/Rata-rata 216 murid × Rp\s2\.500/)).toHaveLength(2);
  expect(await screen.findByText("TRF-1214")).toBeVisible();
  fireEvent.click(screen.getByRole("button", { name: m.sub_inv_back() }));
  expect(await screen.findByText(m.sub_inv_history())).toBeVisible();
});

it("prints the invoice in full", async () => {
  show();
  fireEvent.click(await screen.findByRole("button", { name: /CDK-2026-0001/ }));
  const print = await screen.findByRole("button", { name: m.sub_inv_print() });
  await waitFor(() => expect(print).toBeEnabled());
  fireEvent.click(print);
  const sheet = within(await screen.findByRole("article"));
  expect(sheet.getByText(m.sub_inv_onboarding())).toBeInTheDocument();
  expect(sheet.getAllByText(/Rp\s1\.537\.500/)).toHaveLength(2);
});

it("says so when there is no invoice yet or nothing is due", async () => {
  const { unmount } = show({ invoices: async () => [] });
  expect(await screen.findByText(m.sub_inv_none())).toBeVisible();
  unmount();
  show({ invoices: async () => (await demoBilling().invoices(all)).slice(1) });
  expect(await screen.findByText(m.sub_inv_nothing_due())).toBeVisible();
});

it("orders what is due by its day and leaves cancelled invoices out of it", async () => {
  const [one] = await demoBilling().invoices(all);
  if (!one) throw new Error("no demo invoice");
  const at = (id: string, dueOn: string, state: typeof one.state) => ({ ...one, id, dueOn, state });
  const { due, done } = splitInvoices([
    at("late", "2027-02-01", "open"),
    at("gone", "2026-01-01", "cancelled"),
    at("first", "2027-01-01", "overdue"),
  ]);
  expect(due.map(({ id }) => id)).toEqual(["first", "late"]);
  expect(done.map(({ id }) => id)).toEqual(["gone"]);
});
