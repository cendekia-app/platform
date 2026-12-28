import { describe, expect, it } from "vitest";

import { available, checklist } from "./actions";

const can = {
  create: true,
  edit: true,
  cancel: true,
  approve: true,
  mark: true,
  withdraw: true,
  task: true,
  book: true,
  report: true,
};
const today = "2027-02-15";
const head = {
  id: "A",
  version: 1,
  title: "Pentas",
  startsOn: today,
  endsOn: today,
  capacity: 2,
  seats: 1,
  stage: "open" as const,
};
const desk = {
  head,
  today,
  changed: false,
  seats: [{ id: "B", status: "waiting" as const }],
  done: [true],
};

describe("event desk", () => {
  it("keeps the original mark index when showing my tasks first", () => {
    const tasks = ["other", "me", "other", "me"].map((staffId, i) => ({
      staffId,
      due: today,
      work: String(i),
    }));
    expect(checklist(tasks, "me").map((t) => t.index)).toEqual([1, 3, 0, 2]);
    expect(tasks[0]?.staffId).toBe("other");
  });
  it("closes registration and marks when the public calendar changes", () => {
    expect(available(desk, can)).toMatchObject({
      book: true,
      mark: true,
      report: false,
      remaining: 1,
    });
    expect(available({ ...desk, changed: true }, can)).toMatchObject({
      book: false,
      mark: false,
      withdraw: true,
    });
  });
  it("leaves attendance open when the seats fill up", () => {
    expect(available({ ...desk, head: { ...head, capacity: 1 } }, can)).toMatchObject({
      book: false,
      mark: true,
    });
  });
  it("requires all marks, tasks and the final day for reporting", () => {
    const complete = { ...desk, seats: [{ id: "B", status: "absent" as const }] };
    expect(available(complete, can).report).toBe(true);
    expect(available({ ...complete, done: [false] }, can).report).toBe(false);
    expect(available({ ...complete, today: "2027-02-14" }, can).report).toBe(false);
    expect(available({ ...complete, head: { ...head, stage: "reported" } }, can).report).toBe(
      false,
    );
  });
});
