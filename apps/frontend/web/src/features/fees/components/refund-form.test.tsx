import type { GatewayPayment } from "@cendekia/api-client/finance";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { RefundForm } from "./refund-form";

const payment: GatewayPayment = {
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b01",
  channel: "va",
  receivedAt: "2026-12-29T03:00:00Z",
  amount: 130_360,
  applied: 0,
  held: 130_360,
  available: 130_360,
  reason: "duplicate",
  disputed: false,
};

it.each([
  ["fee-count-pending", "Tunggu sampai uang tunai selesai dihitung"],
  ["refund-unavailable", "Pengajuan sudah berubah. Tutup lalu periksa lagi."],
])("says what holds a return refused with %s", async (code, text) => {
  server.use(
    http.post("*/api/v1/finance/collection-refunds", () =>
      HttpResponse.json(
        { type: `https://cendekia.app/problems/${code}`, title: "Ditolak", status: 409 },
        { status: 409, headers: { "Content-Type": "application/problem+json" } },
      ),
    ),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RefundForm
        unit="0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b02"
        payment={payment}
        onClose={() => undefined}
        onSaved={() => undefined}
      />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("button", { name: "Ajukan pengembalian" }));
  expect(await screen.findByRole("alert")).toHaveTextContent(text);
});
