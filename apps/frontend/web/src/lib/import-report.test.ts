import { expect, it } from "vitest";

import { percentage } from "./import-report";
it("shows the reported tenth without rounding across the activation line", () => {
  expect([0, 949, 950, 963, 1000].map(percentage)).toEqual([
    "0,0%",
    "94,9%",
    "95,0%",
    "96,3%",
    "100,0%",
  ]);
});
