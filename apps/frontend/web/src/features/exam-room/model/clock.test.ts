import { expect, it } from "vitest";

import { clockText, secondsUntil } from "./clock";

it("shows hours only when there are any", () => {
  expect(clockText(3909)).toBe("1:05:09");
  expect(clockText(309)).toBe("05:09");
  expect(clockText(0)).toBe("00:00");
});

it("stops at the end", () => {
  const now = new Date("2027-02-10T01:00:00Z");
  expect(secondsUntil(now.getTime() + 1200, now)).toBe(2);
  expect(secondsUntil(now.getTime() - 1, now)).toBe(0);
});
