import { expect, it } from "vitest";

import { closing, firstWhen, fits, toArrangement, whenOf } from "./arrangement";

const zone = "Asia/Makassar";

it("closes a quarter of an hour after the first pupil ends, until somebody chooses a time", () => {
  const when = { ...firstWhen("2027-02-10"), onScreen: true, opens: "08:00" };
  expect(closing(when, 90)).toEqual({ day: "2027-02-10", clock: "09:45" });
  expect(closing({ ...when, opens: "23:00" }, 90).clock).toBe("23:59");
  expect(closing({ ...when, closes: "12:00" }, 90).clock).toBe("12:00");
});

it("never closes on a day before it opens", () => {
  const when = { ...firstWhen("2027-02-10"), closesDay: "2027-02-08" };
  expect(closing(when, 60).day).toBe("2027-02-10");
});

it("sends the clock of the school and reads it back", () => {
  const when = {
    onScreen: true,
    day: "2027-02-10",
    opens: "07:30",
    closesDay: "2027-02-11",
    closes: "10:00",
    shuffled: false,
    guard: "focus" as const,
  };
  const sent = toArrangement(when, 60, zone);
  expect(sent.screen).toEqual({
    opensAt: "2027-02-10T07:30:00+08:00",
    closesAt: "2027-02-11T10:00:00+08:00",
    shuffled: false,
    guard: "focus",
  });
  const screen = { ...sent.screen!, code: "ABC234" };
  expect(whenOf({ heldOn: sent.heldOn, screen }, zone)).toEqual(when);
});

it("sends only the day of an exam on paper", () => {
  expect(toArrangement(firstWhen("2027-02-10"), 60, zone)).toEqual({ heldOn: "2027-02-10" });
});

it("knows when the hours are too short for the exam", () => {
  const when = { ...firstWhen("2027-02-10"), onScreen: true, closes: "08:29" };
  expect(fits(toArrangement(when, 60, zone), 60)).toBe(false);
  expect(fits(toArrangement({ ...when, closes: "08:30" }, 60, zone), 60)).toBe(true);
});
