import { LEVELS } from "@cendekia/core/organization";
import { describe, expect, it } from "vitest";

import { hasNsm, levelOptions, newUnit, requestOf, studentCount } from "./draft";

describe("studentCount", () => {
  it.each([
    ["60", 60],
    ["1.250", 1250],
    ["100000", 100_000],
    ["100001", undefined],
    ["0", undefined],
    ["", undefined],
    ["enam", undefined],
  ])("reads %j", (typed, count) => {
    expect(studentCount(typed)).toBe(count);
  });
});

it("sends numbers the server knows, and an NSM only for a madrasah", () => {
  const unit = {
    ...newUnit(),
    name: " SD Uji ",
    npsn: "2010a001",
    nsm: "111122223333",
    students: "60",
  };
  const draft = { foundation: " Yayasan Uji ", units: [unit], plan: "p", needs: [], note: " " };
  const contact = { name: "Orang Uji", role: "Kepala", phone: "0812-3456-7890" };
  const sent = requestOf(draft, contact);
  expect(sent).toMatchObject({
    foundationName: "Yayasan Uji",
    note: undefined,
    contact: { phone: "+6281234567890" },
    units: [{ name: "SD Uji", npsn: "2010A001", nsm: undefined, students: 60 }],
  });
  expect(hasNsm("mi")).toBe(true);
  const madrasah = requestOf({ ...draft, units: [{ ...unit, level: "mi" }] }, contact);
  expect(madrasah.units[0]?.nsm).toBe("111122223333");
});

it("offers every kind of school and no office of a foundation", () => {
  const offered = levelOptions.map(({ value }) => value);
  expect(offered).toEqual(LEVELS.filter((level) => level !== "office"));
});
