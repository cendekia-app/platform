import { type Browser, expect, type Page, test } from "@playwright/test";

import { asRole, type Role, school } from "./stack";

const shot = async (page: Page, width: number, name: string) => {
  const dir = process.env.CDK_LIVE_SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/${width}-naik-${name}.png`, animations: "disabled" });
};

for (const [index, width] of [360, 1280].entries()) {
  test(`a school year closes and the next one opens at ${width} px`, async ({ browser }) => {
    test.setTimeout(180_000);
    const unit = school().closing[index]!;
    const url = `/people-data/promotion?unit=${unit}`;

    // The operator prepares: grade 6 finishes school, one pupil stays in grade 4.
    const operator = await as(browser, "closing_operator", width);
    const main = operator.getByRole("main");
    const sheet = operator.getByRole("dialog");
    await operator.goto(url);
    await shot(operator, width, "1-mulai");
    await main.getByRole("button", { name: "Siapkan kenaikan kelas" }).click();
    await expect(main.getByText("2 murid belum diputuskan")).toBeVisible();
    await shot(operator, width, "2-draf");

    await main.getByRole("button", { name: /^6A/ }).click();
    await sheet.getByRole("button", { name: "Putuskan semua" }).click();
    await sheet.getByRole("button", { name: /Tanggal lulus/ }).click();
    await operator.getByRole("button", { name: "Bulan sebelumnya" }).click();
    await operator.getByRole("button", { name: /^15 / }).click();
    await sheet.getByRole("textbox", { name: "Nomor surat keputusan" }).fill("SK 421.2/015");
    await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
    await expect(sheet.getByText("2 lulus")).toBeVisible();
    await operator.keyboard.press("Escape");

    await main.getByRole("button", { name: /^4A/ }).click();
    await sheet.getByRole("button", { name: /Beni Kurniawan/ }).click();
    await sheet.getByRole("radio", { name: "Tinggal kelas" }).click();
    await sheet.getByRole("combobox", { name: "Alasan" }).click();
    await operator.getByRole("option", { name: "Kehadiran kurang" }).click();
    await sheet.getByRole("textbox", { name: "Nomor keputusan" }).fill("Rapat 12");
    await sheet.getByRole("button", { name: "Simpan keputusan" }).click();
    await expect(sheet.getByText("Tinggal di 4A")).toBeVisible();
    await shot(operator, width, "3-rombel");
    await operator.keyboard.press("Escape");

    await button(operator, "Ajukan ke kepala sekolah").click();
    await expect(main.getByText("Diajukan", { exact: true })).toBeVisible();
    await expect(main.getByRole("button", { name: "Buka tahun ajaran" })).toHaveCount(0);

    // Another person opens the year, with the letter that decides it.
    const principal = await as(browser, "closing_principal", width);
    const desk = principal.getByRole("main");
    await principal.goto(url);
    await expect(desk.getByRole("button", { name: /^Ajukan/ })).toHaveCount(0);
    await button(principal, "Buka tahun ajaran").click();
    const approval = principal.getByRole("dialog");
    await approval.getByRole("button", { name: "Buka tahun ajaran" }).click();
    await expect(approval.getByText("Wajib diisi.")).toBeVisible();
    await approval.getByRole("textbox", { name: "Nomor surat keputusan" }).fill("SK 421.2/016");
    await shot(principal, width, "4-buka");
    await approval.getByRole("button", { name: "Buka tahun ajaran" }).click();
    await expect(approval).toHaveCount(0);
    await expect(desk.getByText("Sudah dibuka")).toBeVisible();
    await shot(principal, width, "5-dibuka");

    // The class list of the new year holds the ones who moved and the one who stayed, and no graduate.
    await operator.goto(`/people-data/enrolments?unit=${unit}`);
    await expect(main.getByRole("listitem").filter({ hasText: "Beni Kurniawan" })).toContainText(
      "4A",
    );
    await expect(main.getByRole("listitem").filter({ hasText: "Alma Prasetyo" })).toContainText(
      "5A",
    );
    await expect(main.getByRole("listitem").filter({ hasText: "Cahya Wibawa" })).toContainText(
      "6A",
    );
    await expect(main.getByText("Dinar Hapsari")).toHaveCount(0);
    await shot(operator, width, "6-daftar-kelas");

    for (const page of [operator, principal])
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
    for (const page of [operator, principal]) await page.context().close();
  });
}

const button = (page: Page, name: string) =>
  page.getByRole("main").getByRole("button", { name }).filter({ visible: true });

async function as(browser: Browser, role: Role, width: number) {
  const page = await asRole(browser, role, { width });
  page.setDefaultTimeout(15_000);
  return page;
}
