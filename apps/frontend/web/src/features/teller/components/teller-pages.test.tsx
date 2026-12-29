import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../../../mocks/server";
import { LiveHistory as TellerHistoryPage } from "./live-receipts";
import { TellerPage } from "./teller-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));
afterEach(() => {
  vi.restoreAllMocks();
});
function renderDesk(write: boolean) {
  const client = new QueryClient();
  const view = (page: React.ReactNode) => (
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={apiRepositories}>{page}</RepositoriesProvider>
    </QueryClientProvider>
  );
  const { rerender } = render(view(<TellerPage canWrite={write} />));
  return {
    mine: () => rerender(view(<TellerHistoryPage />)),
  };
}
it("requests only the current teller's live receipts", async () => {
  const receipt = {
    id: "r",
    depositId: "d",
    studentName: "Siswa A",
    number: "RC-01",
    amount: 2000,
    balanceAfter: 7000,
    issuedOn: "2026-12-20",
  };
  server.use(
    http.get("*/savings/receipts", ({ request }) => {
      expect(new URL(request.url).searchParams.get("mine")).toBe("true");
      expect(request.headers.get("X-Unit-ID")).toBe("unit-a");
      return HttpResponse.json({ items: [receipt] });
    }),
  );
  const pages = renderDesk(false);
  pages.mine();
  fireEvent.click(await screen.findByRole("button", { name: /RC-01/ }));
  expect(await screen.findByRole("button", { name: /Cetak struk/ })).toBeVisible();
});
it("hides writes from readers", () => {
  renderDesk(false);
  expect(screen.queryByText(/Pindai kartu/)).toBeNull();
  expect(screen.queryByRole("button")).toBeNull();
});
