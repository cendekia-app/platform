import assert from "node:assert/strict";
import test from "node:test";

import { UpdateClassGroupBody } from "./src/gen/roster.ts";

test("a class group edit rejects an undeclared field", () => {
  assert.equal(UpdateClassGroupBody.safeParse({ name: "7B" }).success, true);
  assert.equal(UpdateClassGroupBody.safeParse({ name: "7B", seats: 32 }).success, false);
});
