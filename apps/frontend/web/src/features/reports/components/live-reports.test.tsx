import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen, fireEvent } from "@testing-library/react";
import { it, expect, vi } from "vitest";

import { LiveReports } from "./live-reports";
import { CashStatus } from "./oversight";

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
      closeStatus: "locked",
      physicalDifference: -100,
      differenceAmount: 0,
      responsibleRole: "principal",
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
  show(<LiveReports recap label="" canExport={false} />);
  fireEvent.click(await screen.findByRole("button", { name: "Contoh" }));
  expect(await screen.findByText("Belum ada data pada periode ini.")).toBeVisible();
  expect(screen.queryByText("Unduh laporan")).toBeNull();
});
it("distinguishes physical and ledger differences on the principal dashboard", async () => {
  show(<CashStatus />);
  expect(await screen.findByText("Selisih kas fisik")).toBeVisible();
  expect(screen.getByText("Selisih pembukuan")).toBeVisible();
  expect(screen.getByText("Seimbang")).toBeVisible();
  expect(screen.getByText(/Kepala sekolah/)).toBeVisible();
});
it("keeps an unavailable unit visible without reporting a zero balance", async () => {
  show(<LiveReports board label="" canExport={false} />);
  expect(await screen.findByText("Unit A")).toBeVisible();
  expect(screen.getByText(/Cakupan sebagian/)).toBeVisible();
  expect(screen.queryByText(/Rp/)).toBeNull();
});
