import type { ClassTeaching, Subject } from "@cendekia/api-client/academic";
import { expect, test } from "vitest";

import { matching, nextPosition, postsOf, teachers, toItems } from "./subject";

const subject = (id: string, position: number, archived = false): Subject => ({
  id,
  code: id.toUpperCase(),
  name: `Mapel ${id}`,
  category: "general",
  reporting: "score",
  position,
  archived,
  version: 1,
});
const rows = [subject("mtk", 1), subject("ipa", 7), subject("tik", 90, true)];

test("a new subject goes after the last one in use", () => {
  expect(nextPosition(rows)).toBe(8);
  expect(nextPosition([])).toBe(1);
  expect(nextPosition([subject("x", 200)])).toBe(200);
});

test("search looks in the name and the code", () => {
  expect(matching(rows, " IPA ").map(({ id }) => id)).toEqual(["ipa"]);
  expect(matching(rows, "")).toHaveLength(3);
});

test("a copied list leaves out subjects without a teacher and archived ones", () => {
  const from: ClassTeaching = {
    classGroupId: "4a",
    classGroupName: "4A",
    gradeLevelName: "Kelas 4",
    version: 1,
    items: ["mtk", "ipa", "tik"].map((subjectId) => ({
      id: `t-${subjectId}`,
      subjectId,
      subjectName: subjectId,
      staffId: "rina",
    })),
  };
  expect(teachers(from)).toBe(1);
  expect(toItems({ ...postsOf(from), ipa: "" }, rows)).toEqual([
    { subjectId: "mtk", staffId: "rina" },
  ]);
});
