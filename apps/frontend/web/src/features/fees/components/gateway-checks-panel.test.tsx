import { http, HttpResponse } from "msw";
import { expect, it } from "vitest";

import { momentText, shortPlainDay } from "~/lib/day-text";

import { server } from "../../../../mocks/server";
import { gatewayCheckTable } from "./gateway-checks-panel";

it("exports every page of the selected school's reconciliation history", async () => {
  const unit = crypto.randomUUID();
  const check = {
    id: crypto.randomUUID(),
    throughOn: "2026-12-10",
    checkedAt: "2026-12-11T01:00:00Z",
    source: "nightly",
    status: "matched",
    captured: 170003,
    applied: 150003,
    refunded: 20000,
    gross: 170003,
    cost: 4000,
    withheld: 20000,
    bank: 146003,
    issueCount: 0,
    issues: [],
  };
  const issue = { kind: "bank", reference: crypto.randomUUID(), wanted: check.bank };
  const earlier = {
    ...check,
    id: crypto.randomUUID(),
    checkedAt: "2026-12-10T10:00:00Z",
    source: "retry",
    status: "review",
    bank: 0,
    issueCount: 1,
    issues: [issue],
  };
  const calls: unknown[] = [];
  server.use(
    http.get("*/api/v1/finance/gateway-reconciliations", ({ request }) => {
      const params = new URL(request.url).searchParams;
      const cursor = params.get("cursor");
      calls.push([request.headers.get("X-Unit-ID"), params.get("history"), cursor]);
      return HttpResponse.json(
        cursor ? { items: [earlier] } : { items: [check], nextCursor: check.id },
      );
    }),
  );
  const table = await gatewayCheckTable(unit, true);
  expect(calls).toEqual([
    [unit, "true", null],
    [unit, "true", check.id],
  ]);
  expect(table.rows).toEqual([
    [
      shortPlainDay(check.throughOn),
      momentText(check.checkedAt),
      "Otomatis",
      "Selisih Rp 0",
      170003,
      150003,
      20000,
      170003,
      4000,
      20000,
      146003,
      0,
      "",
    ],
    [
      shortPlainDay(earlier.throughOn),
      momentText(earlier.checkedAt),
      "Pemeriksaan ulang",
      "Perlu diperiksa",
      170003,
      150003,
      20000,
      170003,
      4000,
      20000,
      0,
      1,
      expect.stringContaining(issue.reference),
    ],
  ]);
});
