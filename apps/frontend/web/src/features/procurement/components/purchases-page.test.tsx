import type { PurchaseRegister, SchoolPurchase } from "@cendekia/api-client/procurement";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { server } from "../../../../mocks/server";
import { PurchasesPage } from "./purchases-page";

const request: SchoolPurchase = {
  id: "0193f1c2-7d1e-7a42-9b1e-6f2d3c4b5b01",
  version: 1,
  state: "pending",
  submittedOn: "2026-12-28",
  requester: { id: "guru", name: "Guru Contoh" },
  total: 50_000,
  needsComparison: false,
  needsFoundation: false,
  policy: { reference: "SK 1" },
  request: {
    budget: "Alat tulis",
    reason: "Untuk kelas",
    lines: [{ item: "Spidol", quantity: 5, unitAmount: 10_000 }],
  },
  corrections: [],
  deliveries: [],
};
const none = {
  managesRules: false,
  setPurchaseRules: false,
  requestPurchase: false,
  recordFoundationDecision: false,
  orderPurchase: false,
  receivePurchase: false,
  invoicePurchase: false,
  recordPurchasePayment: false,
  correctPurchasePayment: false,
  reviewPurchaseCorrection: false,
};

it("decides on the request as it reads now, not as it was when opened", async () => {
  const seen: (string | null)[] = [];
  server.use(
    http.post("*/procurement/requests/*/decide", ({ request: sent }) => {
      seen.push(sent.headers.get("If-Match"));
      return HttpResponse.json({ id: request.id });
    }),
  );
  const client = new QueryClient({ defaultOptions: { queries: { staleTime: Infinity } } });
  const register = (row: SchoolPurchase) =>
    client.setQueryData<PurchaseRegister>(["procurement", "school", "purchases"], {
      items: [row],
      rulesVersion: 1,
      staffId: "kepala",
      today: "2026-12-29",
    });
  register(request);
  render(
    <QueryClientProvider client={client}>
      <PurchasesPage unit="school" can={{ ...none, decidePurchase: true }} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByText("Spidol"));
  act(() => {
    register({
      ...request,
      version: 2,
      request: { ...request.request, reason: "Untuk kelas empat" },
    });
  });
  await screen.findByText("Untuk kelas empat");
  fireEvent.click(screen.getByRole("button", { name: "Periksa pengajuan" }));
  fireEvent.keyDown(screen.getByRole("combobox", { name: "Keputusan" }), { key: "Enter" });
  fireEvent.click(await screen.findByRole("option", { name: "Setujui" }));
  fireEvent.click(screen.getByRole("button", { name: "Periksa pengajuan" }));
  await waitFor(() => expect(seen).toEqual(['"2"']));
});
