import { formatHijri } from "@cendekia/i18n";
import { expect, test } from "vitest";

import { hijriBy } from "./hijri";

test("a school's choice moves the date by a day, and a hidden calendar gives none", () => {
  const dates = ["official", "earlier", "later"].map((choice) =>
    formatHijri(hijriBy(choice)("2026-12-25")!),
  );
  expect(dates).toEqual(["16 Rajab 1448 H", "17 Rajab 1448 H", "15 Rajab 1448 H"]);
  expect(hijriBy("hidden")("2026-12-25")).toBeNull();
  expect(hijriBy(undefined)("2026-12-25")).toBeNull();
});
