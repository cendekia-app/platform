import assert from "node:assert/strict";
import test from "node:test";

import { createElement } from "react";
import { renderToStaticMarkup } from "react-dom/server";
import { createServer } from "vite";

test("activation history shows frozen figures and only offers the latest record for correction", async (t) => {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
  });
  t.after(() => vite.close());
  const { ActivationHistory } = await vite.ssrLoadModule(
    "/src/features/activation/components/activation-history.tsx",
  );
  const { activationRefusal } = await vite.ssrLoadModule(
    "/src/features/activation/model/refusal.ts",
  );
  assert.equal(
    activationRefusal("idempotency-key-reused", 409),
    "Permintaan ini sudah digunakan untuk data lain. Periksa riwayat lalu coba lagi.",
  );
  const original = {
    id: "first",
    activatedOn: "2027-01-02",
    unitId: "unit",
    studentCompleteness: 9740,
    classGroupCompleteness: 10000,
    studentsSubmitted: 1000,
    studentsRecorded: 974,
    classGroupsRecorded: 30,
    classGroupsSubmitted: 30,
  };
  const items = [{ ...original, id: "second", supersedes: original.id }, original];
  const html = renderToStaticMarkup(
    createElement(ActivationHistory, { history: { page: { items } } }),
  );
  assert.match(html, /Siswa 97,4% \(974 dari 1\.000\)/);
  assert.match(html, /Rombel 100% \(30 dari 30\)/);
  assert.match(html, /Aturan daerah terpenuhi saat aktivasi/);
  assert.equal(html.match(/>Koreksi</g)?.length, 1);
  assert.match(html, /Sudah dikoreksi/);
});

test("only one nonempty PDF up to 10 MiB", async () => {
  const { validPdf } = await import("../src/features/activation/model/evidence.ts");
  const pdf = { type: "application/pdf", size: 10485760 };
  assert.ok(validPdf([pdf]));
  for (const files of [
    [],
    [pdf, pdf],
    [{ ...pdf, size: 0 }],
    [{ ...pdf, size: pdf.size + 1 }],
    [{ ...pdf, type: "image/jpeg" }],
  ]) {
    assert.equal(validPdf(files), false);
  }
});
