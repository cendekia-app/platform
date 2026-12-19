import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { afterEach, expect, it, vi } from "vitest";

import { ReconciliationPage } from "./reconciliation-page";
import { ReportsPage } from "./reports-page";
import { WeeklyReportPage } from "./weekly-report-page";

vi.mock("~/hooks", () => ({ useActiveUnit: () => ["unit-a"] }));

afterEach(() => {
  vi.unstubAllEnvs();
});

function renderWithQuery(node: React.ReactNode) {
  return render(<QueryClientProvider client={new QueryClient()}>{node}</QueryClientProvider>);
}

it("keeps ReportsPage unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  renderWithQuery(<ReportsPage canExport />);
  expect(await screen.findByText("Laporan belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("button", { name: /Unduh/ })).toBeNull();
});

it("keeps ReconciliationPage unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  renderWithQuery(<ReconciliationPage canExport />);
  expect(await screen.findByText("Rekonsiliasi belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("status")).toBeNull();
});

it("keeps WeeklyReportPage unavailable without a live API", async () => {
  vi.stubEnv("VITE_API_MOCK", "false");
  renderWithQuery(<WeeklyReportPage canExport />);
  expect(await screen.findByText("Laporan mingguan belum tersedia.")).toBeVisible();
  expect(screen.queryByRole("table")).toBeNull();
});

it("renders ReportsPage in demo mode and switches periods", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderWithQuery(<ReportsPage canExport showSummary unitLabel="SD Bina Bangsa" />);

  expect(await screen.findByText("Pratinjau kas harian")).toBeVisible();
  expect(screen.getByText("SD Bina Bangsa")).toBeVisible();
  expect(screen.getByText("2–9 November")).toBeVisible();

  fireEvent.click(screen.getByRole("tab", { name: "Minggu ini" }));
  expect(screen.getByText("Senin 9 Nov")).toBeVisible();
});

it("renders ReconciliationPage balanced status and dormant accounts in demo mode", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderWithQuery(<ReconciliationPage canExport />);

  expect(await screen.findByText("Seimbang")).toBeVisible();
  expect(screen.getByText("Yang menjadi kewajiban sekolah")).toBeVisible();
  expect(screen.getByText("Yang dipegang sekolah")).toBeVisible();
  expect(screen.getByRole("heading", { name: "Rekening tidak aktif" })).toBeVisible();
});

it("renders WeeklyReportPage sorted by staff signals in demo mode", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderWithQuery(<WeeklyReportPage canExport={false} />);

  expect(await screen.findByRole("heading", { name: "Catatan per petugas" })).toBeVisible();
  expect(screen.getAllByText("Budi Santoso").length).toBeGreaterThan(0);
  expect(screen.getAllByText("4 catatan").length).toBeGreaterThan(0);
  expect(screen.queryByRole("button", { name: /Unduh/ })).toBeNull();
});

it("offers only the daily download and hides the period picker without a summary", async () => {
  vi.stubEnv("VITE_API_MOCK", "true");
  renderWithQuery(<ReportsPage canExport />);
  await screen.findByText("Laporan kas harian");
  expect(screen.getAllByRole("button", { name: /Unduh/ })).toHaveLength(1);
  expect(screen.queryByRole("tab", { name: "Minggu ini" })).toBeNull();
});
