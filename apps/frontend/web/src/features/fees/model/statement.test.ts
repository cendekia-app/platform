import { describe, expect, it } from "vitest";

import { readStatement, statementHeader } from "./statement";

const row = "0021,2026-12-01,IN_67-12,100000000";
const file = (body: string) => `${statementHeader}\r\n${body}\r\n`;

describe("bank statement", () => {
  it("preserves the account suffix and integer amount", () => {
    expect(readStatement("\uFEFF" + file(row))).toEqual({
      lines: [
        {
          accountLast4: "0021",
          receivedOn: "2026-12-01",
          reference: "IN_67-12",
          amount: 100_000_000,
        },
      ],
    });
  });
  it.each(["100000001", "-1", "0", "1.50", "1e6", "=1", "10,000", "01", "1 "])(
    "rejects %s without returning any earlier rows",
    (amount) => {
      expect(readStatement(file(row + "\n" + row.replace("100000000", amount)))).toEqual({
        problem: "row",
        row: 3,
      });
    },
  );
  it.each([
    row + ",text",
    row.replace("12-01", "02-29"),
    row.replace("0021", "021"),
    row.replace("IN_", "=IN"),
    row.replace("IN_", "IN "),
  ])("rejects malformed credits", (bad) => {
    expect(readStatement(file(bad))).toEqual({ problem: "row", row: 2 });
  });
  it("rejects an extra column, no credits and oversized lists", () => {
    expect(readStatement(file(row).replace("jumlah", "jumlah,catatan"))).toMatchObject({
      problem: "header",
    });
    expect(readStatement(statementHeader + "\n")).toMatchObject({ problem: "size" });
    expect(readStatement(file(Array<string>(201).fill(row).join("\n")))).toMatchObject({
      problem: "size",
    });
    expect(readStatement(file(Array<string>(200).fill(row).join("\n")))).toHaveProperty(
      "lines.length",
      200,
    );
  });
});
