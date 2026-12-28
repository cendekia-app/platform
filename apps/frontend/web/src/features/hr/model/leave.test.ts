import type { StaffLeave } from "@cendekia/api-client/hr";
import { expect, it } from "vitest";

import { leaveTable } from "./leave";
import { period } from "./period";

it("writes a period the short way when it can", () => {
  expect(period("2027-03-01", "2027-03-05")).toBe("1 sampai 5 Maret 2027");
  expect(period("2027-03-28", "2027-04-02")).toBe("28 Maret 2027 sampai 2 April 2027");
  expect(period("2026-03-01", "2027-03-05")).toBe("1 Maret 2026 sampai 5 Maret 2027");
  expect(period("2027-03-01", "2027-03-01")).toBe("1 Maret 2027");
  expect(period("2027-03-01")).toBe("Sejak 1 Maret 2027");
});

it("leaves the reason and the note out of an export", () => {
  const leave: StaffLeave = {
    id: "1",
    staffId: "2",
    name: "Sari Contoh",
    kind: "sick",
    startsOn: "2027-03-01",
    endsOn: "2027-03-02",
    days: 2,
    reason: "Rahasia",
    substitute: "",
    state: "approved",
    note: "Rahasia",
    canDecide: false,
    canWithdraw: false,
    version: 2,
  };
  const { header, rows } = leaveTable([leave]);
  expect(rows[0]).toHaveLength(header.length);
  expect(JSON.stringify(rows)).not.toContain("Rahasia");
});
