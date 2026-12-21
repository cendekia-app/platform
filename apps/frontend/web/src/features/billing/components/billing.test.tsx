import { ApiError } from "@cendekia/api-client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { expect, it } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { demoBilling } from "../../../../mocks/demo/billing";
import type { billingApi } from "../hooks/billing-api";
import { CreditsPage } from "./credits-page";
import { SubscriptionPage } from "./subscription-page";

function show(billing: typeof billingApi, subscription = false) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <RepositoriesProvider repositories={{ ...apiRepositories, billing }}>
        {subscription ? (
          <SubscriptionPage unit="demo" />
        ) : (
          <CreditsPage unit="demo" canWrite={false} />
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
it("renders no placeholder figures while waiting or without an agreement", async () => {
  show({ ...demoBilling(), subscription: async () => null }, true);
  expect(screen.getByLabelText("Memuat data")).toBeInTheDocument();
  expect(screen.queryByText(/0/)).toBeNull();
  expect(await screen.findByText(/Belum ada langganan aktif/)).toBeInTheDocument();
  expect(screen.queryByRole("meter")).toBeNull();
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
  expect(screen.getByRole("button", { name: "Coba lagi" })).toBeInTheDocument();
});
