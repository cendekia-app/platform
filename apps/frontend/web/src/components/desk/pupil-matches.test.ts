import { expect, it } from "vitest";

import { pupilMatches } from "./pupil-matches";

it("needs two characters and offers Enter only for one visible, open match", () => {
  const a = { key: "a", name: "Ayu Contoh", className: "4A" };
  const b = { key: "b", name: "Ayu Contoh", className: "4B", closed: true };
  expect(pupilMatches([a, b], " A ").matches).toEqual([]);
  expect(pupilMatches([a, b], "  ayU ").matches).toEqual([a, b]);
  expect(pupilMatches([a, b], "Ayu").single).toBeUndefined();
  expect(pupilMatches([a, b], "4b").single).toBeUndefined();
  expect(pupilMatches([a, b], "contoh 4a").single).toBe(a);
  expect(pupilMatches([{ ...a, className: null }], "null").matches).toEqual([]);
});
