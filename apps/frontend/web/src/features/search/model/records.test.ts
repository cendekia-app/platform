import type { FollowUpTask, TimelineEntry } from "@cendekia/api-client/search";
import { expect, it } from "vitest";

import { conversation, datedRecords, matchingTasks } from "./records";

it("keeps dates in server order and groups facts without inventing categories", () => {
  const items: TimelineEntry[] = [
    { day: "2027-01-12", kind: "late" },
    { day: "2027-01-12", kind: "visit" },
    { day: "2027-01-10", kind: "score", detail: "IPA" },
  ];
  expect(datedRecords(items)).toEqual([
    { day: "2027-01-12", entries: items.slice(0, 2) },
    { day: "2027-01-10", entries: items.slice(2) },
  ]);
  expect(datedRecords([])).toEqual([]);
});

it("combines the name, reason and completion filters", () => {
  const task: FollowUpTask = {
    id: "a",
    name: "Dian",
    studentId: "p",
    classId: "A",
    kind: "late",
    day: "2027-01-12",
    week: "2027-01-11",
    observed: 1,
    days: 1,
    done: false,
  };
  const rows = [
    task,
    { ...task, id: "b", done: true },
    { ...task, id: "c", kind: "alpa" as const },
    { ...task, id: "d", name: "Rina", className: "4B" },
  ];
  expect(matchingTasks(rows, " dIA ", "late", "open")).toEqual([task]);
  expect(matchingTasks(rows, "", "all", "done")).toEqual([rows[1]]);
  expect(matchingTasks(rows, "", "all", "all")).toHaveLength(4);
  expect(matchingTasks(rows, " 4b", "all", "open")).toEqual([rows[3]]);
  expect(matchingTasks(rows, "Rina", "alpa", "open")).toEqual([]);
});

it("keeps other same-day facts and exposes no category without a record", () => {
  const items: TimelineEntry[] = [
    { day: "2027-01-12", kind: "hadir" },
    { day: "2027-01-12", kind: "visit" },
    { day: "2027-01-11", kind: "hadir" },
    { day: "2027-01-10", kind: "alpa" },
  ];
  expect(conversation(items, false)).toEqual({
    present: 2,
    hasBills: false,
    dates: datedRecords([items[1]!, items[3]!]),
  });
  expect(conversation(items, true).dates).toEqual(datedRecords(items));
  expect(conversation([{ day: "2027-01-12", kind: "due", balance: 1000 }], false)).toMatchObject({
    present: 0,
    hasBills: true,
  });
  expect(conversation([], false)).toEqual({ present: 0, hasBills: false, dates: [] });
});
