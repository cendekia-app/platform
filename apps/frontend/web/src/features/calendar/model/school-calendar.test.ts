import type { SchoolEvent, SchoolYear } from "@cendekia/api-client/roster";
import { expect, it } from "vitest";

import { hijriBy } from "~/lib/hijri";

import {
  fromEvents,
  fromHolidays,
  fromYears,
  hijriMonths,
  isMonth,
  monthSpan,
  monthTitle,
  moveMonth,
  spanText,
  weeksOf,
  within,
} from "./school-calendar";

const event = (id: string, startsOn: string, endsOn = startsOn): SchoolEvent => ({
  id,
  title: id,
  kind: "exam",
  startsOn,
  endsOn,
  note: "",
  version: 1,
});

it("reads neighbouring days off as one break", () => {
  const breaks = fromHolidays(["2026-12-25", "2026-12-24", "2026-12-31"]);
  expect(breaks.map(spanText)).toEqual(["24 sampai 25 Desember 2026", "31 Desember 2026"]);
});

it("marks where each semester begins and ends", () => {
  const year = {
    name: "2026/2027",
    semesters: [
      { id: "a", number: 1, startsOn: "2026-07-13", endsOn: "2026-12-18" },
      { id: "b", number: 2, startsOn: "2027-01-04", endsOn: "2027-06-25" },
    ],
  } as SchoolYear;
  const december = within(fromYears([year]), "2026-12-01", "2026-12-31");
  expect(december.map(({ title, note }) => [title, note])).toEqual([
    ["Semester 1 berakhir", "Tahun ajaran 2026/2027"],
  ]);
});

it("keeps what only touches the span, earliest first", () => {
  const entries = fromEvents([
    event("sesudah", "2027-01-01"),
    event("tengah", "2026-12-10"),
    event("dari-november", "2026-11-30", "2026-12-04"),
    event("sebelum", "2026-11-29", "2026-11-30"),
  ]);
  const { from, through } = monthSpan("2026-12");
  expect(within(entries, from, through).map(({ key }) => key)).toEqual(["dari-november", "tengah"]);
});

it("moves between months across a year and shows only the weeks of the month", () => {
  expect(moveMonth("2026-12", 1)).toBe("2027-01");
  expect(monthSpan("2028-02")).toEqual({ from: "2028-02-01", through: "2028-02-29" });
  expect(monthTitle("2027-02")).toBe("Februari 2027");
  // February 2027 begins on a Monday and fills exactly four weeks.
  expect(weeksOf("2027-02")).toHaveLength(4);
  expect(weeksOf("2026-08")).toHaveLength(6);
});

it("says a shared month or year once", () => {
  const text = (from: string, through: string) => spanText({ from, through });
  expect(text("2026-11-30", "2026-12-04")).toBe("30 November sampai 4 Desember 2026");
  expect(text("2026-12-28", "2027-01-02")).toBe("28 Desember 2026 sampai 2 Januari 2027");
});

it("refuses a month that does not exist", () => {
  expect([isMonth("2026-12"), isMonth("2026-13"), isMonth("desember")]).toEqual([
    true,
    false,
    false,
  ]);
});

it("names the Hijri months a month touches", () => {
  expect(hijriMonths("2026-12", hijriBy("official"))).toBe("Jumadil Akhir 1448 H dan Rajab 1448 H");
  expect(hijriMonths("2026-12", hijriBy("hidden"))).toBe("");
  // The list ends inside January 2028: only what is known shows.
  expect(hijriMonths("2028-01", hijriBy("official"))).toBe("Syakban 1449 H");
});
