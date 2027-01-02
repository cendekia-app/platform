import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, fireEvent } from "@testing-library/react";
import { it, expect, vi } from "vitest";

import { CashStatus } from "./cash-status";
import { LiveReports } from "./live-reports";
import { LiveWeekly } from "./weekly-signals";

const totals = {
  openingBalance: 10,
  depositAmount: 5,
  deductionAmount: 0,
  withdrawalAmount: 0,
  correctionNetAmount: 0,
  closingBalance: 15,
};
vi.mock("~/hooks", () => ({
  useActiveUnit: () => ["unit"],
  useClassScope: () => ({ classGroupId: "group", className: "7A" }),
}));
vi.mock("@cendekia/api-client/finance", () => ({
  listClassGroupReport: () => ({
    status: 200,
    data: { totals, items: [{ accountId: "a", studentName: "Contoh", totals }] },
  }),
  getStudentStatement: () => ({ status: 200, data: { totals, studentName: "Contoh" } }),
  listAccountStatement: () => ({ status: 200, data: { items: [] } }),
  getReconciliationSummary: () => ({
    status: 200,
    data: {
      asOfDate: "2026-01-02",
      bankBalances: [],
      closeStatus: "locked",
      physicalDifference: -100,
      differenceAmount: 0,
      responsibleRole: "principal",
    },
  }),
  listWeeklyReports: () => ({
    status: 200,
    data: { items: [{ id: "w", weekStart: "2026-01-05", weekEnd: "2026-01-11" }] },
  }),
  getWeeklyReport: () => ({
    status: 200,
    data: {
      weekStart: "2026-01-05",
      weekEnd: "2026-01-11",
      staff: [
        { staffId: "calm", staffName: "Petugas Tenang", reversalCount: 0 },
        { staffId: "asked", staffName: "Petugas Ditanya", shortageCount: 2, shortageAmount: 5000 },
      ],
    },
  }),
  listFoundationReport: () => ({
    status: 200,
    data: {
      coverage: "partial",
      items: [
        {
          unitName: "Unit A",
          unitId: "a",
          closeStatus: "unavailable",
          responsibleRole: "treasurer",
        },
      ],
    },
  }),
}));
vi.mock("@tanstack/react-router", () => ({
  Link: ({ children }: { children: React.ReactNode }) => <a href="/">{children}</a>,
}));
vi.mock("@cendekia/api-client/org", () => ({
  listMyUnits: () => ({
    status: 200,
    data: { items: [{ unit: { foundationId: "f" }, roles: ["foundation_board"] }] },
  }),
}));
function show(view: React.ReactNode) {
  render(<QueryClientProvider client={new QueryClient()}>{view}</QueryClientProvider>);
}
it("allows a reader to open an empty statement without offering an export", async () => {
  show(<LiveReports recap canExport={false} />);
  fireEvent.click(await screen.findByRole("button", { name: /Contoh/ }));
  expect(await screen.findByText("Belum ada data pada periode ini.")).toBeVisible();
  expect(screen.queryByText("Unduh laporan")).toBeNull();
});
it("distinguishes physical and ledger differences on the principal dashboard", async () => {
  show(<CashStatus unit="unit" today="2026-01-02" />);
  expect(await screen.findByText("Selisih kas fisik")).toBeVisible();
  expect(screen.getByText("Selisih pembukuan")).toBeVisible();
  expect(screen.getByText("Seimbang")).toBeVisible();
  expect(screen.getByText("Kas dikunci sampai 2 Januari 2026")).toBeVisible();
  expect(screen.queryByText("Terkunci")).toBeNull();
  expect(screen.getByText(/Kepala sekolah/)).toBeVisible();
});
it("keeps an unavailable unit visible without reporting a zero balance", async () => {
  show(<LiveReports board canExport={false} />);
  expect(await screen.findByText("Unit A")).toBeVisible();
  expect(screen.getByText(/belum lengkap/)).toBeVisible();
  expect(screen.queryByText(/Rp/)).toBeNull();
});
it("lists people with something to ask about first and never turns an unknown count into zero", async () => {
  show(<LiveWeekly />);
  const people = await screen.findAllByRole("button", { name: /Petugas/ });
  expect(people[0]).toHaveTextContent("Petugas Ditanya");
  expect(people[0]).toHaveTextContent("Uang kurang 2");
  expect(people[1]).toHaveTextContent("Tidak ada catatan");
  fireEvent.click(screen.getByRole("button", { name: /Petugas Ditanya/ }));
  const sheet = await screen.findByRole("dialog", { name: "Petugas Ditanya" });
  expect(sheet).toHaveTextContent(/Rp\s5\.000/);
  expect(sheet).toHaveTextContent("—");
});
