import { describe, expect, it } from "vitest";

import { draftOf, policyOf, readRules } from "./policy";

describe("school rules", () => {
  it("keep their identity through an edit", () => {
    const draft = draftOf({
      version: 3,
      rules: [{ id: "a", title: "Terlambat", points: 5 }],
      steps: [{ points: 25, action: "Memanggil wali" }],
    });
    draft.rules.push({ key: "x", text: " Membolos ", points: "10" });
    expect(policyOf(draft)).toEqual({
      rules: [
        { id: "a", title: "Terlambat", points: 5 },
        { title: "Membolos", points: 10 },
      ],
      steps: [{ points: 25, action: "Memanggil wali" }],
    });
  });

  it("start with one empty line", () => {
    expect(draftOf({ version: 1, rules: [], steps: [] }).rules).toHaveLength(1);
  });

  it("come from a spreadsheet without what is there already", () => {
    const known = [{ key: "a", text: "Terlambat", points: "5" }];
    const table =
      'Poin;Aturan\r\n5;terlambat\r\n10;"Membolos"\r\n;Merokok\r\n101;Merokok\r\n10;Membolos';
    const found = readRules(table, known);
    expect(found?.rules.map(({ text, points }) => [text, points])).toEqual([["Membolos", "10"]]);
    expect(found?.skipped).toBe(4);
    expect(readRules("Terlambat\t5", known)).toBeUndefined();
  });
});
