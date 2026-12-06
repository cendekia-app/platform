import { expect, it } from "vitest";

import { formatNumber } from "./number";

it("writes numbers with dots and a decimal comma", () => {
  expect(formatNumber(1_250_000)).toBe("1.250.000");
  expect(formatNumber(12.5)).toBe("12,5");
});
