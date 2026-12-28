import { m } from "@cendekia/i18n/messages";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { afterEach, expect, it, vi } from "vitest";

import { server } from "../../../../mocks/server";
import { CashClosingPage } from "./cash-closing-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));
vi.mock("@tanstack/react-router", () => ({
  Link: ({ children, to }: { children: React.ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
}));

afterEach(() => {
  vi.unstubAllEnvs();
});

function renderPage(props?: {
  readHandovers?: boolean;
  canCount?: boolean;
  canLock?: boolean;
  canDemoWrite?: boolean;
}) {
  return render(
    <QueryClientProvider client={new QueryClient()}>
      <CashClosingPage {...props} />
    </QueryClientProvider>,
  );
}

it("stays unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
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

it("enforces blind count, requires a difference note, and locks the day in demo mode", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderPage({ canCount: true, canLock: true });

  // Step 0 -> Step 1 -> Step 2 (Hitung kas)
  fireEvent.click(await screen.findByRole("button", { name: "Lanjut" }));
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));

  // Blind count (UX-003): expected balance is hidden and Lanjut is disabled until count is saved.
  expect(screen.getByText("Hitung dulu tanpa melihat angka buku")).toBeVisible();
  expect(screen.getByRole("button", { name: "Lanjut" })).toBeDisabled();

  // Save physical count -> reveals reconciliation and enables Lanjut.
  fireEvent.click(screen.getByRole("button", { name: "Simpan hitungan" }));
  expect(screen.getByText("Seharusnya di brankas")).toBeVisible();
  expect(screen.getByRole("button", { name: "Lanjut" })).toBeEnabled();

  // Step 2 -> Step 3 (Catat selisih): shortage of Rp100.000 requires >= 10 char note (FR-024).
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
  expect(screen.getByRole("button", { name: "Lanjut" })).toBeDisabled();
  fireEvent.change(screen.getByLabelText("Penyebab selisih"), {
    target: { value: "Uang kembalian setoran kelas 5B belum dicatat" },
  });
  expect(screen.getByRole("button", { name: "Lanjut" })).toBeEnabled();

  // Step 3 -> Step 4 (Tutup hari) -> Lock day (UX-004).
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
  fireEvent.click(screen.getByRole("button", { name: "Kunci hari ini" }));
  expect(
    screen.getByText(
      "Kas hari ini sudah ditutup. Transaksi baru dicatat untuk tanggal Selasa, 10 November 2026.",
    ),
  ).toBeVisible();
  expect(screen.getByRole("button", { name: "Sudah dikunci" })).toBeDisabled();
});

it("prevents locking for read-only roles", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderPage({ canCount: true, canLock: false });

  fireEvent.click(await screen.findByRole("button", { name: "Lanjut" }));
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
  fireEvent.click(screen.getByRole("button", { name: "Simpan hitungan" }));
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
  fireEvent.change(screen.getByLabelText("Penyebab selisih"), {
    target: { value: "Uang kembalian setoran kelas 5B belum dicatat" },
  });
  fireEvent.click(screen.getByRole("button", { name: "Lanjut" }));
  expect(screen.getByRole("button", { name: "Kunci hari ini" })).toBeDisabled();
});

it("points a returned envelope back to the handovers", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderPage({ readHandovers: true, canCount: true, canLock: true });
  fireEvent.click(await screen.findByRole("button", { name: "Lanjut" }));
  expect(screen.getByRole("link", { name: /Kelas 5B.*755.000/ })).toBeVisible();
  expect(screen.getByText(m.closing_returned_hint())).toBeVisible();
  expect(screen.getByRole("link", { name: m.closing_open_handovers() })).toHaveAttribute(
    "href",
    "/savings/handovers",
  );
});
