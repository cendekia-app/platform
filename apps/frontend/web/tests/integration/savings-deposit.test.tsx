import { m } from "@cendekia/i18n/messages";
import { Toaster } from "@cendekia/ui/components/toaster";
import { QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import { queryClient } from "~/api/query-client";
import { SavingsPage } from "~/features/savings";

import { server } from "../../mocks/server";

// Synthetic account id; the page is rendered with the app's real query client and toaster.
const ACCOUNT = "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5a69";

function submitDeposit(amount: string) {
  render(
    <QueryClientProvider client={queryClient}>
      <SavingsPage />
      <Toaster />
    </QueryClientProvider>,
  );
  fireEvent.change(screen.getByLabelText(m.deposit_account()), { target: { value: ACCOUNT } });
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
});
