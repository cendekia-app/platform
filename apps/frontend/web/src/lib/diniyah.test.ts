import { expect, test } from "vitest";

import { mannerRows, standing } from "./diniyah";

test("the words of an MDT read as text, and another school has none", () => {
  expect(mannerRows({ conduct: "A", diligence: "B", cleanliness: "K" })).toEqual([
    ["Kelakuan", "A (Baik sekali)"],
    ["Kerajinan", "B (Baik)"],
    ["Kebersihan", "K (Kurang)"],
  ]);
  expect(mannerRows({})).toEqual([]);
});

test("a score stands beside the class only when the class is large enough", () => {
  expect(standing({ letter: "B", classAverage: 78 })).toBe("Huruf B, rata-rata kelas 78");
  expect(standing({ letter: "B" })).toBe("Huruf B");
  expect(standing({})).toBe("");
});
