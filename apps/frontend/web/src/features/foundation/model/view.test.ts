import type { UnitPulse } from "@cendekia/api-client/consolidation";
import { describe, expect, it } from "vitest";

import { leftOpen, schoolsOf, shareText, totalsOf } from "./view";

const unit = (name: string, more: Partial<UnitPulse> = {}): UnitPulse => ({
  unitId: name,
  name,
  level: "sd",
  pupils: 100,
  staff: 10,
  ...more,
});
const overview = (...units: UnitPulse[]) => ({ today: "2027-02-12", month: "2027-02-01", units });

describe("the figures of a foundation", () => {
  it("does not count the office as a school", () => {
    const units = [unit("SD"), unit("Kantor", { level: "office", pupils: 0 })];
    expect(schoolsOf(units).map(({ name }) => name)).toEqual(["SD"]);
  });

  it("adds up what is known and leaves out what no school uses", () => {
    const totals = totalsOf(
      overview(
        unit("SD", { attendance: { day: "2027-02-11", present: 90, counted: 100 }, savings: 0 }),
        unit("SMP", { attendance: { day: "2027-02-10", present: 40, counted: 60 } }),
        unit("TK"),
      ),
    );
    expect(totals).toMatchObject({
      pupils: 300,
      staff: 30,
      present: 130,
      counted: 160,
      registerDay: "2027-02-10",
      savings: 0,
    });
    expect(totals.unpaid).toBeUndefined();
  });

  it("names the school whose cash waits longest first", () => {
    const open = leftOpen(
      overview(
        unit("SD", { unlockedSince: "2027-02-10" }),
        unit("TK"),
        unit("SMP", { unlockedSince: "2027-02-01" }),
      ),
    );
    expect(open.map(({ name }) => name)).toEqual(["SMP", "SD"]);
  });

  it("has no share of nothing", () => {
    expect(shareText(964, 1000)).toBe("96,4%");
    expect(shareText(0, 0)).toBeUndefined();
  });
});
