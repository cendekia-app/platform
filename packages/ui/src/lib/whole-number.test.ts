import { describe, expect, it } from "vitest";

import { caretAfterDigits, parseWholeNumber } from "./whole-number";

describe("parseWholeNumber", () => {
  it.each([
    ["1.250.000", 1_250_000],
    ["Rp 75.000", 75_000],
    ["12,5", 125],
    ["-300", 300],
    ["", 0],
    ["abc", 0],
  ])("reads %j as %d", (text, want) => {
    expect(parseWholeNumber(text)).toBe(want);
  });

  it("refuses a number too large to hold exactly", () => {
    expect(parseWholeNumber("99999999999999999")).toBeNull();
  });
});

describe("caretAfterDigits", () => {
  it.each([
    ["12.550.000", 3, 4],
    ["12.550.000", 2, 2],
    ["12.550.000", 0, 0],
    ["12.550.000", 7, 9],
    ["12.550.000", 8, 10],
    ["12.550.000", 9, 10],
  ])("in %j, after digit %d is position %d", (text, digits, want) => {
    expect(caretAfterDigits(text, digits)).toBe(want);
  });
});
