import { describe, expect, it } from "vitest";

import { byState, periodOf, quotaOf } from "./subscription-figures";

const agreement = {
  reference: "PKS/1",
  planCode: "tahunan",
  startsOn: "2026-12-15",
  endsOn: "2027-12-15",
  studentQuota: 300,
  activeCount: 0,
};
const quota = { agreementId: "a", limit: 300, agreementEndsOn: "2027-12-15" };

describe("subscription figures", () => {
  it.each([
    ["2026-12-15", 365, 0],
    ["2027-12-15", 0, 100],
    ["2028-01-01", 0, 100],
  ])("counts the days left on %s", (today, left, passed) => {
    expect(periodOf(agreement, today)).toEqual({ left, passed });
  });
  it("has no student count before the first one", () => {
    expect(quotaOf({ agreement, quota })).toBeNull();
  });
  it("tells a school over its quota by how many", () => {
    const counted = { ...quota, activeCount: 312, countedAt: "2026-12-20T00:00:00Z" };
    expect(quotaOf({ agreement, quota: counted })).toMatchObject({ over: 12, left: 0, used: 100 });
  });
  it("lists usable modules first", () => {
    const row = (title: string, state: "active" | "read_only" | "not_active") => ({
      module: title.toLowerCase(),
      title,
      state,
    });
    expect(
      byState([
        row("Absensi", "not_active"),
        row("Rapor", "active"),
        row("Asrama", "read_only"),
        row("Kantin", "active"),
      ]).map((item) => item.title),
    ).toEqual(["Kantin", "Rapor", "Asrama", "Absensi"]);
  });
});
