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
  const report = { ...teacher, superiorId: "b" };
  expect(hierarchy([report, top])).toEqual({
    teams: [{ person: top, reports: [{ person: report, reports: [] }] }],
    unassigned: [],
  });
});
it("keeps four levels together and groups people with neither a superior nor reports", () => {
  const second = { ...teacher, staffId: "b", superiorId: "a" };
  const third = { ...teacher, staffId: "c", superiorId: "b" };
  const fourth = { ...teacher, staffId: "d", superiorId: "c" };
  const alone = { ...teacher, staffId: "e" };
  const { teams, unassigned } = hierarchy([fourth, third, alone, teacher, second]);
  expect(teams).toHaveLength(1);
  expect(teams[0]?.reports[0]?.reports[0]?.reports[0]?.person).toEqual(fourth);
  expect(unassigned).toEqual([{ person: alone, reports: [] }]);
});
