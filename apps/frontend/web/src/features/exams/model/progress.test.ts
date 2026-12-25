import type { ExamSeat, ExamSeatProgress } from "@cendekia/api-client/exam";
import { expect, it } from "vitest";

import { byNeed, eventText, isWorking, workState } from "./progress";

const seat: ExamSeat = {
  away: 0,
  signals: 0,
  connected: true,
  trace: 1,
  over: false,
  startedAt: "2027-02-10T01:00:00Z",
  endsAt: "2027-02-10T02:00:00Z",
};
const pupil = (name: string, part?: Partial<ExamSeat>): ExamSeatProgress => ({
  studentId: name,
  name,
  absent: false,
  answered: 0,
  secondsLeft: 0,
  seat: part && { ...seat, ...part },
});

it("puts who waits for the teacher first and keeps the class order behind them", () => {
  const items = [
    pupil("Ani"),
    pupil("Budi", { away: 1 }),
    pupil("Citra", {}),
    pupil("Dewi", { heldAt: seat.startedAt }),
  ];
  expect(byNeed(items).map(({ name }) => name)).toEqual(["Dewi", "Budi", "Ani", "Citra"]);
});

it("counts a locked pupil as still working, until their time is over", () => {
  const held = pupil("Dewi", { heldAt: seat.startedAt });
  expect(workState(held)).toBe("held");
  expect(isWorking(held)).toBe(true);
  expect(workState(pupil("Dewi", { heldAt: seat.startedAt, over: true }))).toBe("finished");
});

it("says how long a departure took once that is known", () => {
  const event = { id: "1", kind: "left", happenedAt: seat.startedAt } as const;
  expect(eventText({ ...event, seconds: 12 })).toContain("12");
  expect(eventText(event)).not.toMatch(/[0-9]/);
});
