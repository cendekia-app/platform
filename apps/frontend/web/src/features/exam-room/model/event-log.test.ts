import { afterEach, beforeEach, expect, it, vi } from "vitest";

import { createEventLog } from "./event-log";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

it("keeps an event until it has arrived, and says how long ago it was", () => {
  const log = createEventLog();
  log.note("copied");
  vi.advanceTimersByTime(4000);
  expect(log.batch().events).toMatchObject([{ kind: "copied", ago: 4 }]);
  log.batch().arrived();
  expect(log.batch().events).toEqual([]);
});

it("sends a departure again with its length when it ended while the first report was on its way", () => {
  const log = createEventLog();
  const at = Date.now();
  const id = log.note("left")!;
  const first = log.batch();
  vi.advanceTimersByTime(7000);
  log.ended(id, { kind: "left", at });
  first.arrived();
  expect(log.batch().events).toEqual([{ id, kind: "left", seconds: 7, ago: 7 }]);
});

it("counts a key that is held down once", () => {
  const log = createEventLog();
  expect(log.note("pasted")).toBeDefined();
  expect(log.note("pasted")).toBeUndefined();
  expect(log.note("copied")).toBeDefined();
  vi.advanceTimersByTime(3000);
  expect(log.note("pasted")).toBeDefined();
});
