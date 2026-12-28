import type { GateBook, GateEntry } from "@cendekia/api-client/security";
import { describe, expect, it } from "vitest";

import {
  available,
  work,
  active,
  dutyState,
  timeAt,
  passCode,
  hour,
  minute,
  type Grants,
} from "./register";

const day = "2026-12-26";
const book: GateBook = {
  office: true,
  now: day + "T08:15:00+08:00",
  today: day,
  onDuty: true,
  officers: [],
  rows: [],
  preschool: false,
};
const can: Grants = {
  duty: true,
  cancel: true,
  visit: true,
  finish: true,
  incident: true,
  resolve: true,
  leave: true,
  revoke: true,
  collect: true,
  pickup: true,
};
const e: GateEntry = { id: "id-a123b456", version: 1, officerId: "office", opened: book.now };
describe("gate book", () => {
  it("uses local time and half-open intervals", () => {
    const duty = { officerId: "office", day, start: minute("08:15"), end: minute("09:00") };
    expect(dutyState(book, { ...e, duty })).toBe("on_duty");
    expect(active(book, { record: { ...e, duty: { ...duty, start: 2, end: 495 } } })).toBe(false);
    expect(timeAt(book.now)).toContain("WITA");
    expect(hour(duty.end)).toBe("09.00");
  });
  it("keeps passes separate from collection", () => {
    expect(passCode(e)).toBe("A123B456");
    expect(available(book, can, { record: { ...e, hostId: "staff" } })).toEqual(["finish"]);
    expect(available(book, can, { record: { ...e, hostId: "staff", closed: book.now } })).toEqual(
      [],
    );
  });
  it("requires an active assignment and an identifiable child", () => {
    expect(work({ ...book, onDuty: false }, can, "visits")).toBeUndefined();
    const record = { ...e, studentId: "child" };
    expect(available(book, can, { record })).toEqual(["revoke"]);
    expect(available(book, can, { record, name: "Tia", student: "Rina" })).toEqual([
      "collect",
      "revoke",
    ]);
    expect(work({ ...book, preschool: true }, can, "leaves")).toBeUndefined();
    expect(
      available({ ...book, preschool: true }, can, { record, name: "Tia", student: "Rina" }),
    ).toEqual([]);
  });
});
