import { expect, it } from "vitest";

import { insert } from "./writing";

const half = { formula: true, before: "\\frac{", hold: () => "1", after: "}{2}" };

it("puts a mark around the selected words", () => {
  const bold = { before: "**", hold: () => "kata", after: "**" };
  expect(insert("yang bukan pokok", 5, 10, bold)).toMatchObject({
    text: "yang **bukan** pokok",
    select: [7, 12],
  });
  expect(insert("", 0, 0, bold).text).toBe("**kata**");
});

it("opens a formula only outside of one", () => {
  const { text, select } = insert("Hitung ", 7, 7, half);
  expect(text).toBe(String.raw`Hitung \(\frac{1}{2}\)`);
  expect(text.slice(...select)).toBe("1");
  expect(insert(String.raw`\(a+\)`, 4, 4, half).text).toBe(String.raw`\(a+\frac{1}{2}\)`);
});

it("starts a table on its own line and keeps what was selected", () => {
  const table = { line: true, before: "", hold: () => "a\tb", after: "\n1\t2\n" };
  expect(insert("Data", 4, 4, table).text).toBe("Data\na\tb\n1\t2\n");
});
