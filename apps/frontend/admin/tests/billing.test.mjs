import assert from "node:assert/strict";
import test from "node:test";

import { createServer } from "vite";

test("plan edits submit the displayed revision and never change the code", async (t) => {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
  });
  t.after(() => vite.close());
  const { planDecision } = await vite.ssrLoadModule("/src/features/billing/plan-decision.tsx");
  const form = new FormData();
  for (const [name, value] of Object.entries({
    code: "other",
    name: "Sekolah",
    term: "semester",
    onboardingFee: "0",
    unitFloorMonth: "0",
    ratePerStudentMonth: "2500",
    termMultiplierBp: "10000",
  }))
    form.set(name, value);
  const decision = planDecision(form, { id: "plan", code: "original", version: 7 });
  assert.ok(decision);
  t.mock.method(globalThis, "fetch", async (url, options) => {
    assert.match(url, /plans\/plan$/);
    assert.equal(options.headers.get("If-Match"), '"7"');
    assert.equal(options.headers.get("Idempotency-Key"), "same");
    assert.equal(options.method, "PATCH");
    assert.equal(Object.hasOwn(JSON.parse(options.body), "code"), false);
    return Response.json({ title: "Revision changed" }, { status: 412 });
  });
  await assert.rejects(decision.submit("same"), { status: 412 });
  form.set("ratePerStudentMonth", "2.5");
  assert.equal(planDecision(form), null);
});
