import { expect, test } from "vitest";

import { passageText, surahs } from "./mushaf";

test("the table holds every surah and verse", () => {
  expect(surahs).toHaveLength(114);
  expect(surahs.reduce((sum, { verses }) => sum + verses, 0)).toBe(6236);
  expect(new Set(surahs.map(({ arabic }) => arabic)).size).toBe(114);
  expect(surahs[1]).toEqual({ number: 2, name: "Al-Baqarah", arabic: "البقرة", verses: 286 });
});

test.each([
  [{ surah: 2, ayah: 1 }, { surah: 2, ayah: 5 }, "Al-Baqarah 1–5"],
  [{ surah: 2, ayah: 255 }, { surah: 2, ayah: 255 }, "Al-Baqarah 255"],
  [{ surah: 112, ayah: 1 }, { surah: 114, ayah: 6 }, "Al-Ikhlas 1 – An-Nas 6"],
])("a passage is named by its surahs", (first, last, text) => {
  expect(passageText(first, last)).toBe(text);
});
