import assert from "node:assert/strict";
import test from "node:test";

import { createServer } from "vite";

test("a reply stays unsure until the server says what happened to it", async (t) => {
  const vite = await createServer({
    server: { middlewareMode: true, hmr: false },
    appType: "custom",
  });
  t.after(() => vite.close());
  const { isUnsure } = await vite.ssrLoadModule("/src/features/support/model/outcome.ts");
  const { ApiError } = await vite.ssrLoadModule("@cendekia/api-client");
  const refused = (status) => new ApiError(status, "Ditolak");
  assert.ok(isUnsure(new TypeError("offline"), false));
  assert.ok(isUnsure(refused(503), false));
  assert.equal(isUnsure(refused(422), false), false);
  assert.equal(isUnsure(refused(429), false), false);
  // These come before the server looks for the first request, so they settle nothing.
  for (const status of [401, 403, 429]) assert.ok(isUnsure(refused(status), true));
  assert.equal(isUnsure(refused(409), true), false);
});
