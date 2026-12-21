import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";

import { apiRepositories } from "~/api/repositories";
import { RepositoriesProvider } from "~/providers/repositories";

import { server } from "../../../../mocks/server";
import { TellerCashPage } from "./teller-cash-page";
import { TellerHistoryPage } from "./teller-history-page";
import { TellerPage } from "./teller-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", async (importOriginal) => ({
  ...(await importOriginal<Record<string, unknown>>()),
  Link: ({ children }: { children: React.ReactNode }) => <span>{children}</span>,
}));
afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
});
function renderDesk(mock = true, write = true) {
  vi.stubEnv("VITE_API_MOCK", String(mock));
  const client = new QueryClient();
  const view = (page: React.ReactNode) => (
    <QueryClientProvider client={client}>
      <RepositoriesProvider repositories={apiRepositories}>{page}</RepositoriesProvider>
    </QueryClientProvider>
  );
  const { rerender } = render(view(<TellerPage canWrite={write} />));
  return {
    mine: () => rerender(view(<TellerHistoryPage />)),
    cash: () => rerender(view(<TellerCashPage canWrite={write} />)),
  };
}
it("requests only the current teller's live receipts and keeps cash handover unavailable", async () => {
  const receipt = {
    id: "r",
    depositId: "d",
    studentName: "Siswa A",
    number: "RC-01",
    amount: 2000,
    balanceAfter: 7000,
  };
  server.use(
    http.get("*/savings/receipts", ({ request }) => {
      expect(new URL(request.url).searchParams.get("mine")).toBe("true");
      expect(request.headers.get("X-Unit-ID")).toBe("unit-a");
      return HttpResponse.json({ items: [receipt] });
    }),
    http.get("*/savings/receipts/r", () => HttpResponse.json(receipt)),
  );
  const pages = renderDesk(false, false);
  pages.mine();
  fireEvent.click(await screen.findByRole("button", { name: /RC-01/ }));
  expect(await screen.findByRole("button", { name: /Cetak struk/ })).toBeVisible();
  pages.cash();
  expect(screen.getByText(/Layanan kasir belum/)).toBeVisible();
  expect(screen.queryByRole("button")).toBeNull();
});
it("hides writes from readers", () => {
  const pages = renderDesk(true, false);
  expect(screen.queryByText(/Pindai kartu/)).toBeNull();
  pages.cash();
  expect(screen.queryByRole("button")).toBeNull();
});
it("finds by NIS and name, moves focus and offers a receipt before updating history", async () => {
  const pages = renderDesk();
  const search = screen.getByRole("textbox");
  fireEvent.change(search, { target: { value: "xx" } });
  expect(screen.getByText(/Murid tidak ditemukan/)).toBeVisible();
  fireEvent.change(search, { target: { value: "4101" } });
  expect(screen.getByRole("button", { name: /Aisyah/ })).toBeVisible();
  fireEvent.change(search, { target: { value: "bima" } });
  fireEvent.click(screen.getByRole("button", { name: /Bima/ }));
  expect(screen.getByRole("textbox")).toHaveFocus();
  const record = screen.getByText("Catat setoran");
  expect(record).toBeDisabled();
  fireEvent.click(screen.getByRole("button", { name: /10.000/ }));
  fireEvent.click(record);
  expect(screen.getByText("Cetak struk")).toHaveFocus();
  const slip = document.implementation.createHTMLDocument();
  const print = vi.fn<() => void>();
  vi.spyOn(window, "open").mockReturnValue({
    document: slip,
    print,
    close: vi.fn<() => void>(),
  } as unknown as Window);
  fireEvent.click(screen.getByText("Cetak struk"));
  expect(print).toHaveBeenCalledOnce();
  expect(slip.title).toBe("Struk setoran uji coba");
  pages.mine();
  expect(await screen.findByText("13.42")).toBeVisible();
  expect(screen.getByText("365.000")).toBeVisible();
});
it("simulates scanning and blocks a mismatched handover", async () => {
  const pages = renderDesk();
  fireEvent.click(screen.getByText(/Pindai kartu/));
  expect(screen.getByText("Citra Lestari", { selector: "strong" })).toBeVisible();
  pages.cash();
  const send = screen.getByRole("button", { name: "Serahkan ke bendahara" });
  const add = screen.getByRole("button", { name: /Tambah Rp\s*100.000/ });
  fireEvent.click(add);
  expect(send).toBeDisabled();
  fireEvent.click(screen.getByRole("button", { name: /Kurangi Rp\s*100.000/ }));
  fireEvent.click(send);
  expect(await screen.findByText(/Sudah diserahkan/)).toBeVisible();
  pages.mine();
  pages.cash();
  const expected = within(screen.getByText("Seharusnya").closest<HTMLElement>("[data-slot=card]")!);
  expect(expected.queryByText(/Kurang|Lebih|Cocok/)).toBeNull();
  expect(expected.getByText("Menunggu hitungan bendahara")).toBeVisible();
  expect(screen.queryByRole("button")).toBeNull();
});
it("includes opening change and hides unavailable shortcuts", () => {
  renderDesk();
  expect(screen.getByText("555.000")).toBeVisible();
  expect(screen.queryByText("Mutasi saya")).toBeNull();
  expect(screen.queryByText("Hitung dan serahkan")).toBeNull();
});
