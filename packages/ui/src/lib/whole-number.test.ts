import { describe, expect, it } from "vitest";

import { caretAfterDigits, editDigits, parseWholeNumber } from "./whole-number";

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

describe("editDigits", () => {
  it.each([
    // shown, edited, caret, forward Delete, digits, digits before the caret
    ["1.250", "1250", 1, true, "150", 1],
    ["1.250.000", "1.250000", 5, true, "125000", 4],
    ["1.250", "1.50", 2, true, "150", 1],
    ["1.250", "1250", 1, false, "1250", 1],
    ["1.250", "1.2550", 4, false, "12550", 3],
    ["", "7", 1, false, "7", 1],
    ["1.250", "0.250", 1, false, "250", 0],
    ["1.250", "00250", 3, false, "250", 1],
  ])(
    "%j edited to %j at %d (Delete %s) leaves %j with %d before",
    (shown, edited, caret, del, digits, before) => {
      expect(editDigits(shown, edited, caret, del)).toEqual({ digits, before });
    },
  );
});
