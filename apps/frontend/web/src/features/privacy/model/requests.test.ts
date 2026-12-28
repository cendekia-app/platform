import { describe, expect, it } from "vitest";

import { due, receivedAt } from "./requests";

const now = Date.parse("2026-12-24T03:00:00Z");
const at = (hours: number) => new Date(now + hours * 3_600_000).toISOString();

describe("due", () => {
  it("says how long is left or how late it is (UX-004)", () => {
    expect(due(at(5), now)).toEqual({ label: "Jatuh tempo dalam 5 jam", tone: "warning" });
    expect(due(at(-2), now)).toEqual({ label: "Terlambat 2 jam", tone: "danger" });
  });
  it("counts days above two and minutes below an hour, never rounding up", () => {
    expect(due(at(71.9), now)).toEqual({ label: "Jatuh tempo dalam 2 hari", tone: undefined });
    expect(due(at(0.5), now).label).toBe("Jatuh tempo dalam 30 menit");
    expect(due(at(47.9), now).label).toBe("Jatuh tempo dalam 47 jam");
  });
  it("is late from the moment it is due", () => {
    expect(due(at(0), now)).toEqual({ label: "Terlambat 1 menit", tone: "danger" });
  });
});

describe("receivedAt", () => {
  it("reads the day and time as Jakarta's", () => {
    expect(receivedAt("2026-12-24", "09:30", now)).toBe("2026-12-24T02:30:00.000Z");
  });
  it("refuses a moment ahead, one over seven days old and a missing time", () => {
    expect(receivedAt("2026-12-24", "10:01", now)).toBeUndefined();
    expect(receivedAt("2026-12-17", "09:59", now)).toBeUndefined();
    expect(receivedAt("2026-12-24", "", now)).toBeUndefined();
  });
});
