import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { CashClosingPage } from "./cash-closing-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));

function renderPage(props?: { readHandovers?: boolean; canCount?: boolean; canLock?: boolean }) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <CashClosingPage {...props} />
    </QueryClientProvider>,
  );
}

it("stays unavailable without a live API", async () => {
  server.use(
    http.get(
      "*/api/v1/finance/savings/business-day",
      () => new HttpResponse(null, { status: 501 }),
    ),
  );
  renderPage({ canCount: true, canLock: true });
  expect(await screen.findByText("Tutup kas belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("button", { name: "Kunci hari ini" })).toBeNull();
});
