import type { RepairJob } from "@cendekia/api-client/procurement";
import { expect, it } from "vitest";

import { jobList, jobStatus, months } from "./jobs";

const job: RepairJob = {
  id: "1",
  version: 1,
  place: "Aula",
  issue: "Kabel terkelupas",
  reporter: { id: "2", name: "Guru" },
  danger: true,
  reported: "2026-12-26",
  planned: false,
  hasPhoto: false,
};
const assigned = { ...job, assignment: { due: "2027-01-01", urgent: true, workerId: "3" } };
const plan = {
  ...job,
  id: "4",
  place: "Lorong",
  planned: true,
  danger: false,
  assignment: { ...assigned.assignment, urgent: false, due: "2026-12-28" },
};

it("keeps the danger signal until closure even after a deadline", () => {
  expect(jobStatus(assigned, "2027-01-02")).toBe("danger");
  expect(jobStatus({ ...assigned, closed: "2027-01-01" }, "2027-01-02")).toBe("completed");
  expect(jobStatus(plan, "2027-01-01")).toBe("overdue");
  expect(jobList([assigned, plan, { ...job, closed: "2026-12-26" }], "", "danger", "")).toEqual([
    assigned,
  ]);
});

it("orders calendar work by date across years without changing priority order", () => {
  const queue = [assigned, plan, job];
  expect(months(queue)).toEqual(["2026-12", "2027-01"]);
  expect(jobList(queue, "", "calendar", "")).toEqual([plan, assigned]);
  expect(jobList(queue, "", "calendar", "2027-01")).toEqual([assigned]);
  expect(jobList(queue, "  LORONG ", "open", "")).toEqual([plan]);
  expect(queue[0]).toBe(assigned);
});
