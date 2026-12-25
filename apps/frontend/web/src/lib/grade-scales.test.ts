import { expect, test } from "vitest";

import { gradeOf, limited, type ScaleKey, scales } from "./grade-scales";

test("suggested limits fit their scale and fall from the best grade down", () => {
  for (const key of Object.keys(scales) as ScaleKey[]) {
    const usual = scales[key].usual;
    if (!usual) continue;
    expect(usual).toHaveLength(limited(key).length);
    expect(usual).toEqual([...new Set(usual)].toSorted((a, b) => b - a));
  }
});

test("a score earns the best grade whose limit it reaches", () => {
  const grades = [
    { grade: "A*", from: 90 },
    { grade: "A", from: 80 },
    { grade: "U", from: 0 },
  ];
  expect([100, 90, 89, 80, 79, 0].map((score) => gradeOf(grades, score))).toEqual([
    "A*",
    "A*",
    "A",
    "A",
    "U",
    "U",
  ]);
  expect(gradeOf(grades, undefined)).toBeUndefined();
  expect(gradeOf(undefined, 90)).toBeUndefined();
});
