import { ApiError } from "@cendekia/api-client";
import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoBilling } from "../../../../mocks/demo/billing";
import type { billingApi } from "../hooks/billing-api";
import { CreditsPage } from "./credits-page";
import { SubscriptionPage } from "./subscription-page";

function show(billing: typeof billingApi, subscription = false, canWrite = false) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <RepositoriesProvider repositories={{ ...apiRepositories, billing }}>
        {subscription ? (
          <SubscriptionPage unit="demo" />
        ) : (
          <CreditsPage unit="demo" canWrite={canWrite} />
        )}
      </RepositoriesProvider>
    </QueryClientProvider>,
  );
}
it("keeps the board read-only even with pending requests", async () => {
  const billing = demoBilling();
  await billing.request("demo", 200000, "12345678");
  show(billing);
  expect(await screen.findByText(/KRD-12345678/)).toBeInTheDocument();
  expect(screen.queryByText("Ajukan isi ulang")).toBeNull();
  expect(screen.queryByText("Batalkan")).toBeNull();
  expect(screen.getByText(/Saldo kredit hampir habis/)).toBeInTheDocument();
});
it("shows the plan, term, measured quota and each module state together", async () => {
  show(demoBilling(), true);
  expect(await screen.findByText("Sekolah Mandiri")).toBeVisible();
  expect(screen.getByText(m.prepaid_starts())).toBeVisible();
  expect(screen.getByText(m.prepaid_ends())).toBeVisible();
  expect(screen.getByRole("progressbar", { name: m.prepaid_quota() })).toHaveAttribute(
    "value",
    "72",
  );
  expect(screen.getByText(m.prepaid_quota_of({ limit: "300" }))).toBeVisible();
  for (const state of [m.prepaid_active(), m.prepaid_readonly(), m.prepaid_inactive()]) {
    expect(screen.getByText(state)).toBeVisible();
  }
});

it("renders no placeholder figures while waiting or without an agreement", async () => {
  show({ ...demoBilling(), subscription: async () => null }, true);
  expect(screen.getByLabelText("Memuat data")).toBeInTheDocument();
  expect(screen.queryByText(/0/)).toBeNull();
  expect(await screen.findByText(/Belum ada langganan aktif/)).toBeInTheDocument();
  expect(screen.queryByRole("progressbar")).toBeNull();
});
it("distinguishes unavailable entitlement reads from no agreement", async () => {
  show(
    {
      ...demoBilling(),
      subscription: async () => {
        throw new ApiError(501, "Unavailable");
      },
    },
    true,
  );
  expect(await screen.findByText(/Data langganan belum tersedia/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: m.error_retry() })).toBeInTheDocument();
});

it("keeps the period, quota and modules when the plan has no details yet", async () => {
  const demo = demoBilling();
  const data = await demo.subscription("demo");
  show({ ...demo, subscription: async () => data && { ...data, plan: null } }, true);
  expect(await screen.findByText(m.prepaid_plan_missing())).toBeVisible();
  expect(screen.getByText(m.prepaid_quota_of({ limit: "300" }))).toBeVisible();
  expect(screen.getByText("Perpustakaan")).toBeVisible();
});
it("asks for a top-up inside the allowed range and names its reference", async () => {
  show(demoBilling(), false, true);
  fireEvent.click((await screen.findAllByRole("button", { name: m.prepaid_request() }))[0]!);
  const amount = screen.getByRole("textbox", { name: m.prepaid_request_amount() });
  fireEvent.change(amount, { target: { value: "5000" } });
  fireEvent.click(screen.getByRole("button", { name: m.prepaid_request_submit() }));
  expect(screen.getByText(m.prepaid_request_amount_error())).toBeVisible();
  fireEvent.change(amount, { target: { value: "200000" } });
  fireEvent.click(screen.getByRole("button", { name: m.prepaid_request_submit() }));
  expect(await screen.findByText(/Pengajuan KRD-.* terkirim/)).toBeVisible();
  expect(await screen.findByText(m.prepaid_sent())).toBeVisible();
});
