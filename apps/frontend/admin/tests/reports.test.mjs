import assert from "node:assert/strict";
import test from "node:test";

import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";

test("monthly reports render each list and detail state", async (t) => {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
    optimizeDeps: { noDiscovery: true },
  });
  t.after(() => vite.close());
  const { MonthlyReports } = await vite.ssrLoadModule("/src/features/reports/monthly-reports.tsx");
  const { ReportDetail } = await vite.ssrLoadModule("/src/features/reports/report-detail.tsx");
  const { ApiError } = await vite.ssrLoadModule("@cendekia/api-client");
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, retryOnMount: false } },
  });
  const props = { foundationId: "foundation", id: "report", back() {} };
  const render = (component) =>
    renderToStaticMarkup(
      createElement(QueryClientProvider, { client }, createElement(component, props)),
    );
  const list = ["client-reports", props.foundationId];
  const detail = ["client-report", props.foundationId, props.id];
  for (const [component, queryKey] of [
    [MonthlyReports, list],
    [ReportDetail, detail],
  ]) {
    assert.match(render(component), /aria-busy="true"/);
    for (const status of [403, 503]) {
      await client.prefetchQuery({
        queryKey,
        queryFn: () => Promise.reject(new ApiError(status, "Ditolak")),
      });
      const html = render(component);
      assert.match(html, /role="alert"/);
      assert.match(html, status === 403 ? /tidak memiliki akses/ : /Coba lagi/);
    }
  }
  const page = (items) => ({ pages: [{ items }], pageParams: [undefined] });
  client.setQueryData(list, page([]));
  assert.match(render(MonthlyReports), /Belum ada laporan bulanan/);
  const report = {
    ...props,
    month: "2027-01",
    availability: 9987,
    backupDaysSucceeded: 31,
    restoreDrillOutcome: "passed",
    figures: {
      weeks: [],
      incidents: {
        month: "2027-01",
        criticalOpened: 0,
        criticalOverThreeWorkingDays: 0,
        maxCriticalAgeWorkingDays: 0,
      },
      supportContacts: 0,
      medianFirstResponseWorkingMinutes: null,
      completeness: [],
    },
  };
  client.setQueryData(list, page([report]));
  assert.match(render(MonthlyReports), /Januari 2027/);
  client.setQueryData(detail, report);
  const draft = render(ReportDetail);
  for (const label of ["99,87%", "belum terukur", "Unduh PDF", "Catat pengiriman"]) {
    assert.ok(draft.includes(label), label);
  }
  client.setQueryData(detail, { ...report, sentAt: "2027-02-01T00:00:00Z", sentChannel: "email" });
  const sent = render(ReportDetail);
  assert.match(sent, /Dikirim melalui Email/);
  assert.doesNotMatch(sent, /Catat pengiriman/);
});
