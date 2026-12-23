import assert from "node:assert/strict";
import test from "node:test";

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";

test("support sees exact signed evidence and a link to the incident procedure", async (t) => {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
  });
  t.after(() => vite.close());
  const { Run } = await vite.ssrLoadModule("/src/features/reconciliation/run-details.tsx");
  const html = renderToStaticMarkup(
    createElement(Run, {
      run: {
        unitId: "unit",
        startedAt: "2027-01-09T01:00:00Z",
        status: "difference",
        differenceCount: 2,
        differences: [
          {
            check: "balance_mismatch",
            accountId: "unsafe",
            amountOutOfRange: true,
            expected: null,
            actual: null,
          },
          {
            check: "balance_mismatch",
            accountId: "acct",
            expected: -9007199254740991,
            actual: -9007199254740990,
          },
        ],
      },
    }),
  );
  for (const value of [
    "-Rp 9.007.199.254.740.991",
    "-Rp 9.007.199.254.740.990",
    "acct",
    "Nominal di luar batas",
    "ledger-difference.md",
  ])
    assert.ok(html.includes(value));
});
