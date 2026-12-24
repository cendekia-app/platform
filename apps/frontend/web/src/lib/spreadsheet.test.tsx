import { expect, it, vi } from "vitest";

import { downloadTable } from "./spreadsheet";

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
