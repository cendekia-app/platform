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
  expect(render("never_run")).toContain("Pemeriksaan saldo otomatis belum pernah berjalan.");
  expect(render("ok")).toContain("Sabtu, 9 Januari 2027 01.04 WIB.");
  expect(render("ok")).toContain("Semua cocok.");
  expect(render("ok")).toContain("lebih dari sehari");
  expect(render("difference")).toContain("Ada selisih.");
  expect(render("failed")).toContain("Pemeriksaan gagal.");
});

it("formats each reconciliation count in Indonesian", () => {
  const html = renderToStaticMarkup(
    <LedgerSummary
      run={{
        status: "ok",
        journalsChecked: 1001,
        accountsChecked: 1002,
        postingsChecked: 1003,
        differenceCount: 1004,
      }}
      now={0}
      detail
    />,
  );
  for (const count of ["1.001", "1.002", "1.003", "1.004"]) expect(html).toContain(count);
});
