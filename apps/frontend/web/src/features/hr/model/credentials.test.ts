import { expect, it } from "vitest";

import { degreeGap, hierarchy } from "./credentials";

const teacher = { staffId: "a", name: "A", positions: ["teacher"] };
it("keeps an unspecified diploma for review and leaves certified teachers out", () => {
  expect(degreeGap(teacher)).toBe("Pendidikan terakhir belum tercatat");
  expect(
    degreeGap({
      ...teacher,
      employment: { status: "contract", education: "diploma", certified: false },
    }),
  ).toBe("Periksa ijazah S1 atau D4");
  expect(
    degreeGap({ ...teacher, employment: { status: "contract", certified: true } }),
  ).toBeUndefined();
  expect(degreeGap({ ...teacher, positions: ["operator"] })).toBeUndefined();
  expect(
    degreeGap({
      ...teacher,
      employment: { status: "contract", education: "s1", certified: false },
    }),
  ).toBeUndefined();
});
it("orders each reporting line from the top", () => {
  const top = { staffId: "b", name: "B", positions: ["principal"] };
  expect(
    hierarchy([{ ...teacher, superiorId: "b" }, top]).map((r) => [
      r.person.staffId,
      r.depth,
      r.superior,
    ]),
  ).toEqual([
    ["b", 0, undefined],
    ["a", 1, "B"],
  ]);
});
