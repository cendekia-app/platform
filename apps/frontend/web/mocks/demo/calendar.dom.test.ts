import { expect, it, vi } from "vitest";

import { calendarApi } from "~/features/calendar/hooks/calendar-api";

const events = (from: string, to: string) => calendarApi.events("school-c", from, to);

it("serves the same school events in the dashboard and overlapping calendar windows", async () => {
  vi.useFakeTimers({ toFake: ["Date"] });
  try {
    vi.setSystemTime(new Date("2027-01-02T09:00:00+07:00"));
    const upcoming = await events("2027-01-02", "2027-01-15");
    expect(upcoming).toMatchObject([
      { kind: "exam", title: "Ulangan Matematika", startsOn: "2027-01-04" },
      { kind: "meeting", title: "Rapat orang tua murid", startsOn: "2027-01-07" },
    ]);
    expect(await events("2027-01-07", "2027-01-07")).toEqual([upcoming[1]]);
    expect(await events("2027-01-08", "2027-01-15")).toEqual([]);
  } finally {
    vi.useRealTimers();
  }
});
