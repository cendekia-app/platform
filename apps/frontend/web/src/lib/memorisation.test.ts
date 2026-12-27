import type { JuzState } from "@cendekia/api-client/tahfizh";
import { expect, test } from "vitest";

import { examText, juzInWords, sharePercent } from "./memorisation";

const verse = { surah: 1, ayah: 1 };
const state = (juz: number, memorised: number): JuzState => ({
  juz,
  first: verse,
  last: verse,
  memorised,
  size: 200,
});

test.each([
  [0, 0],
  [1, 1],
  [199, 99],
  [200, 100],
])("%i of 200 verses is %i percent, so one missing verse is never complete", (known, percent) => {
  expect(sharePercent(state(1, known))).toBe(percent);
});

test("the bars say the same in words", () => {
  expect(juzInWords([state(1, 0), state(29, 100), state(30, 200)])).toEqual({
    done: "30",
    partial: "29 (50%)",
  });
  expect(juzInWords([state(1, 0)])).toEqual({ done: undefined, partial: undefined });
});

test("an exam names one juz or several", () => {
  expect(examText({ firstJuz: 30, lastJuz: 30 })).toBe("Juz 30");
  expect(examText({ firstJuz: 29, lastJuz: 30 })).toBe("Juz 29–30");
});
