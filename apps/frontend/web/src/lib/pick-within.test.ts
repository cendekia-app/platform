import { expect, test } from "vitest";

import { pickWithin } from "./pick-within";

test("a choice in one class keeps the pupils picked in another", () => {
  expect(pickWithin(["a", "b", "x"], ["a", "b", "c"], ["b", "c"])).toEqual(["x", "b", "c"]);
});
