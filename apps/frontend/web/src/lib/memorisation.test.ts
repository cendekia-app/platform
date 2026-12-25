import type { JuzState } from "@cendekia/api-client/tahfizh";
import { expect, test } from "vitest";

import {
  examText,
  goalFacts,
  heardText,
  juzInWords,
  readOnText,
  sharePercent,
} from "./memorisation";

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

const books = [{ id: "b1", name: "Jilid 3", pages: 40, archived: false }];

test("an exam names one juz, several, or a book", () => {
  expect(examText({ juz: { first: 30, last: 30 } }, books)).toBe("Juz 30");
  expect(examText({ juz: { first: 29, last: 30 } }, books)).toBe("Juz 29–30");
  expect(examText({ bookId: "b1" }, books)).toBe("Tes Jilid 3");
});

test("reading is told in pages of a book or in verses", () => {
  const page = { bookId: "b1", page: 40 };
  expect(heardText({ pages: { bookId: "b1", first: 37, last: 38 } }, books)).toBe(
    "Jilid 3, hal. 37–38",
  );
  expect(readOnText({ page, testDue: false }, books)).toBe("Jilid 3, hal. 40");
  expect(readOnText({ page, testDue: true }, books)).toBe("Jilid 3 selesai, siap tes");
  expect(readOnText({ verse: { surah: 2, ayah: 6 }, testDue: false }, books)).toBe("Al-Baqarah 6");
});

test("a goal names whole surahs, and says how far the pupil is", () => {
  const learn = { first: { surah: 87, ayah: 1 }, last: { surah: 114, ayah: 6 } };
  const facts = goalFacts(
    { learn, read: { bookId: "b1", page: 20 }, by: "2027-06-20", known: 144, size: 288 },
    books,
    () => "20 Juni",
  );
  expect(facts.map(({ value }) => value)).toEqual([
    "Al-A'la – An-Nas, 50% (sampai 20 Juni)",
    "Jilid 3, hal. 20 (sampai 20 Juni)",
  ]);
  expect(goalFacts(undefined, books, String)).toEqual([]);
});
