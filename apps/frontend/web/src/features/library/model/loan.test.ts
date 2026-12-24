import type { LibraryLoan } from "@cendekia/api-client/library";
import { expect, test } from "vitest";

import { loanTable, scanned } from "./loan";

test("one field tells a card from the code on a book", () => {
  const card = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
  expect(scanned(`CDK1:${card}`)).toEqual({ card });
  expect(scanned(` ${card.toLowerCase()} `)).toEqual({ card });
  expect(scanned("b000012")).toEqual({ copy: "B000012" });
  expect(scanned("2019/PERP-7.1")).toEqual({ copy: "2019/PERP-7.1" });
  for (const nothing of ["", "  ", "B 12", "https://example.invalid/B12", "-1", "9".repeat(33)])
    expect(scanned(nothing)).toBeUndefined();
});

test("the list of loans goes by class, then by name", () => {
  const loan = (name: string, className: string, more = {}): LibraryLoan => ({
    id: name,
    reader: { id: name, kind: "student", name, nis: "", className, left: false, ...more },
    bookId: "b",
    title: "Buku",
    code: "0012",
    borrowedOn: "2027-01-05",
    dueOn: "2027-01-12",
    lateDays: 3,
    renewals: 0,
    version: 1,
  });
  const { rows, text, header } = loanTable([
    loan("Dewi", "10A"),
    loan("Citra", "2B"),
    loan("Ayu", "2B"),
    loan("Budi", "", { left: true }),
  ]);
  expect(rows.map(([group, name]) => `${group} ${name}`)).toEqual([
    "2B Ayu",
    "2B Citra",
    "10A Dewi",
    "Keluar Budi",
  ]);
  expect(header[text?.[0] ?? -1]).toBe("Kode");
});
