import { describe, expect, it } from "vitest";

import {
  activeGrant,
  clampHours,
  maxHours,
  minHours,
  reasonError,
  remainingText,
  type SupportGrant,
} from "./support-grant";

const at = (iso: string) => new Date(iso);
const grant = (over: Partial<SupportGrant>): SupportGrant => ({
  id: "g",
  level: "read",
  reason: "Memeriksa laporan",
  startsAt: at("2027-01-04T00:00:00Z"),
  expiresAt: at("2027-01-04T04:00:00Z"),
  active: true,
  ...over,
});

describe("clampHours (spec 0005 NFR-004)", () => {
  it.each([
    [0, minHours],
    [-5, minHours],
    [1, 1],
    [72, 72],
    [73, maxHours],
    [200, maxHours],
    [2.6, 3],
    [Number.NaN, minHours],
  ])("%s hours becomes %s", (input, expected) => {
    expect(clampHours(input)).toBe(expected);
  });
});

describe("reasonError", () => {
  it("asks for 5 to 500 characters, ignoring surrounding spaces", () => {
    expect(reasonError("    abc  ")).not.toBeNull();
    expect(reasonError("abcde")).toBeNull();
    expect(reasonError("a".repeat(500))).toBeNull();
    expect(reasonError("a".repeat(501))).not.toBeNull();
  });
});

describe("remainingText", () => {
  const now = at("2027-01-04T00:00:00Z");
  it.each([
    ["2027-01-04T02:05:00Z", "Sisa 2 jam 5 menit"],
    ["2027-01-04T03:00:00Z", "Sisa 3 jam"],
    // Read by a clock that is half a minute behind: never more than was given.
    ["2027-01-04T04:00:30Z", "Sisa 4 jam"],
    ["2027-01-04T00:45:00Z", "Sisa 45 menit"],
    ["2027-01-04T00:00:10Z", "Sisa 1 menit"],
    ["2027-01-04T00:00:00Z", "Sudah berakhir"],
    ["2027-01-03T20:00:00Z", "Sudah berakhir"],
  ])("until %s reads %s", (expiresAt, text) => {
    expect(remainingText(at(expiresAt), now)).toBe(text);
  });
});

describe("activeGrant", () => {
  const now = at("2027-01-04T01:00:00Z");
  it("is the first grant that is active and not yet past its end", () => {
    const live = grant({ id: "live" });
    const grants = [
      grant({ id: "ended", expiresAt: at("2027-01-04T00:30:00Z") }),
      grant({ id: "revoked", active: false }),
      live,
    ];
    expect(activeGrant(grants, now)).toBe(live);
  });
  it("is null when nothing is in force", () => {
    expect(activeGrant([grant({ active: false })], now)).toBeNull();
    expect(activeGrant([], now)).toBeNull();
  });
});
