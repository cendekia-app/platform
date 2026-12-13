import { m } from "@cendekia/i18n/messages";
import { describe, expect, it } from "vitest";

import { outsideRange, rangeMessage } from "./number-draft";

describe("outsideRange", () => {
  it.each([
    ["inside the limits", "5", 1, 10, false],
    ["on the lowest count", "1", 1, 10, false],
    ["above the highest count", "25", 1, 10, true],
    ["below the lowest count", "0", 1, 10, true],
    ["no digits", "", 0, 10, true],
    ["no highest count", "999", 1, undefined, false],
    ["too large to hold", "99999999999999999999", 0, undefined, true],
  ])("%s", (_, digits, min, max, outside) => {
    expect(outsideRange(digits, min, max)).toBe(outside);
  });
});

describe("rangeMessage", () => {
  it.each([
    ["no draft", null, 1, 10, ""],
    ["a draft that fits", "5", 1, 10, ""],
    ["a draft outside both limits", "25", 1, 10, m.number_between({ min: 1, max: 10 })],
    ["a draft below a lower limit only", "0", 1, undefined, m.number_at_least({ min: 1 })],
  ])("%s", (_, draft, min, max, message) => {
    expect(rangeMessage(draft, min, max)).toBe(message);
  });
});
