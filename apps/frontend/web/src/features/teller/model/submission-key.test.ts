import { expect, it } from "vitest";

import { keyFor } from "./submission-key";

it("reuses the key for the same submission and renews it for a changed one", () => {
  let n = 0;
  const make = () => `k${++n}`;
  const first = keyFor(undefined, "a:1000", make);
  expect(keyFor(first, "a:1000", make)).toBe(first);
  expect(keyFor(first, "a:2000", make).key).toBe("k2");
});
