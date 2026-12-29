import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { BillDialog } from "./bill-dialog";

it("shows preparation without a payable instrument until issuance answers", async () => {
  const bill = {
    id: crypto.randomUUID(),
    version: 1,
    title: "SPP",
    dueOn: "2026-12-10",
    balance: 150003,
  };
  const instruction = {
    id: crypto.randomUUID(),
    invoiceId: bill.id,
    status: "pending",
    channel: "va",
    merchant: "Sekolah Uji",
    amount: bill.balance,
    expiresAt: new Date(Date.now() + 3600000).toISOString(),
    virtualAccount: "UJI-001",
  };
  const answer = Promise.withResolvers<void>();
  const path = "*/api/v1/finance/collection-instructions";
  server.use(
    http.post(path, async () => {
      await answer.promise;
      return HttpResponse.json(instruction, { status: 201 });
    }),
    http.get(`${path}/${instruction.id}`, () => HttpResponse.json(instruction)),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <BillDialog child={crypto.randomUUID()} bill={bill} canPay close={() => undefined} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Lihat petunjuk" }));
  try {
    expect(await screen.findByRole("status")).toHaveTextContent("Menyiapkan cara bayar");
    expect(screen.queryByText(instruction.virtualAccount)).not.toBeInTheDocument();
    expect(screen.queryByRole("img", { name: /Kode QR/ })).not.toBeInTheDocument();
  } finally {
    answer.resolve();
  }
  expect(await screen.findByText(instruction.virtualAccount)).toBeVisible();
  expect(screen.queryByText("Menyiapkan cara bayar")).not.toBeInTheDocument();
});
