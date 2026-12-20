import { renderToStaticMarkup } from "react-dom/server";
import { expect, it } from "vitest";

import { LedgerSummary } from "./ledger-status";

const render = (status: "ok" | "difference" | "never_run" | "failed") =>
  renderToStaticMarkup(
    <LedgerSummary
      run={status === "never_run" ? { status } : { status, finishedAt: "2027-01-08T18:04:00Z" }}
      now={Date.parse("2027-01-10T18:04:00Z")}
    />,
  );
it("distinguishes never checked, stale matches and differences in Jakarta time", () => {
  expect(render("never_run")).toContain("Belum pernah diperiksa.");
  expect(render("ok")).toContain("Sabtu, 9 Januari 2027 01.04 WIB.");
  expect(render("ok")).toContain("Semua cocok.");
  expect(render("ok")).toContain("lebih dari sehari");
  expect(render("difference")).toContain("Ada selisih.");
  expect(render("failed")).toContain("Pemeriksaan gagal.");
});
