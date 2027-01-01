import { expect, it, vi } from "vitest";

import { downloadTable, readTable } from "./spreadsheet";

async function csvOf(row: (string | number)[]) {
  let saved: Blob | undefined;
  vi.spyOn(URL, "createObjectURL").mockImplementation((blob) => {
    saved = blob as Blob;
    return "blob:test";
  });
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
  await downloadTable({ header: ["Isi"], rows: [row] }, "uji", "csv");
  return (await saved!.text()).split("\r\n").slice(1).join("\r\n");
}

it("keeps text that looks like a formula as text", async () => {
  expect(
    await csvOf(['=HYPERLINK("x";"y")', "+cmd|' /C calc'!A0", "-2+3", "@SUM(A1)", "\t=1", "\r=1"]),
  ).toBe(`"'=HYPERLINK(""x"";""y"")",'+cmd|' /C calc'!A0,'-2+3,'@SUM(A1),'\t=1,"'\r=1"`);
});

it("leaves names, dashes and signed numbers as they are", async () => {
  expect(await csvOf(["Siti Nur'aini", "-", "-5000", "+628111", -5000, "Lulus; naik"])).toBe(
    `Siti Nur'aini,-,-5000,+628111,-5000,"Lulus; naik"`,
  );
});

it("reads an Excel file back with its days, sums, zeros in front and gaps", async () => {
  const { Workbook } = await import("exceljs");
  const book = new Workbook();
  const sheet = book.addWorksheet("Isi");
  sheet.addRow(["NIS", "Jatuh tempo", "Sisa"]);
  sheet.addRow([]);
  sheet.addRow([
    "0012",
    new Date("2026-11-30T00:00:00Z"),
    { formula: "150000*2", result: 300_000 },
  ]);
  sheet.addRow([undefined, { richText: [{ text: "30/11/" }, { text: "2026" }] }, "300.000"]);
  const file = new File([await book.xlsx.writeBuffer()], "isi.XLSX");
  expect(await readTable(file)).toEqual([
    ["NIS", "Jatuh tempo", "Sisa"],
    [],
    ["0012", new Date("2026-11-30T00:00:00Z"), 300_000],
    ["", "30/11/2026", "300.000"],
  ]);
});

it("reads a CSV with either mark, quotes and a line break inside a cell", async () => {
  expect(await readTable(new File(['\uFEFFa;b\r\n"x;""y""";"1\n2"'], "isi.csv"))).toEqual([
    ["a", "b"],
    ['x;"y"', "1\n2"],
  ]);
  expect(await readTable(new File(["a,b\n1,"], "isi.csv"))).toEqual([
    ["a", "b"],
    ["1", ""],
  ]);
});

const sheets = async (base: string) => {
  let saved: Blob | undefined;
  vi.spyOn(URL, "createObjectURL").mockImplementation((blob) => {
    saved = blob as Blob;
    return "blob:test";
  });
  vi.spyOn(HTMLAnchorElement.prototype, "click").mockImplementation(() => {});
  await downloadTable({ header: ["Nama"], rows: [["Ani"]] }, base, "xlsx");
  const { Workbook } = await import("exceljs");
  const book = new Workbook();
  if (!saved) throw new Error("The workbook download did not supply a Blob");
  await book.xlsx.load(await saved.arrayBuffer());
  return book.worksheets.map(({ name }) => name);
};

it("downloads an Excel file whose name Excel would refuse for a sheet", async () => {
  expect(await sheets("rekap-presensi-VII/A-2026-2027-1")).toEqual([
    "rekap-presensi-VII-A-2026-2027-",
  ]);
  expect(await sheets("'a\\b?c*d:e[f]'")).toEqual(["a-b-c-d-e-f-"]);
  expect(await sheets("'")).toEqual(["Data"]);
  expect(await sheets("4A")).toEqual(["4A"]);
});
