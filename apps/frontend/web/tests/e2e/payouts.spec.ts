import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("savings are planned, approved and handed to a guardian at " + width, async ({ page }) => {
    test.setTimeout(90_000);
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    await page.goto(`/savings/payouts?unit=${unit}`);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");
    await expect(main.getByText("11 murid siap dibayar")).toBeVisible();
    await shoot(page, "daftar-" + width);
    await fits(page, width);

    // A pupil who left collects the whole balance; the guardian confirms and cannot be made to refuse.
    await main.getByRole("listitem").filter({ hasText: "612.000" }).getByRole("button").click();
    await expect(dialog.getByText("Tanggal keluar")).toBeVisible();
    await shoot(page, "bayar-" + width);
    await dialog.getByRole("button", { name: "Konfirmasi PIN wali" }).click();
    await expect(dialog.getByRole("button", { name: "Wali menolak" })).toHaveCount(0);
    await shoot(page, "wali-" + width);
    await dialog.getByRole("button", { name: "Serahkan ke wali" }).click();
    await type(page, "000000");
    await expect(dialog.getByText(/Sisa percobaan: 4/)).toBeVisible();
    await type(page, "135790");
    await expect(dialog.getByText("Tabungan dibayarkan")).toBeVisible();
    await shoot(page, "hasil-" + width);
    const download = page.waitForEvent("download");
    await dialog.getByRole("button", { name: "Cetak kuitansi" }).click();
    expect((await download).suggestedFilename()).toMatch(/\.pdf$/);
    await dialog.getByRole("button", { name: "Kembali ke daftar" }).click();
    await expect(main.getByText("10 murid siap dibayar")).toBeVisible();

    await main.getByRole("tab", { name: "Sudah dibayar" }).click();
    await main.getByRole("listitem").filter({ hasText: "612.000" }).getByRole("button").click();
    await expect(dialog.getByText("Ditutup")).toBeVisible();
    await shoot(page, "dibayar-" + width);
    await page.keyboard.press("Escape");

    // Plan another day; the classes of an unfinished day are not offered.
    await main
      .getByRole("button", { name: "Rencanakan pembagian" })
      .filter({ visible: true })
      .click();
    await dialog.getByRole("button", { name: "Ajukan ke kepala sekolah" }).click();
    await expect(dialog.getByText("Wajib diisi.")).toBeVisible();
    await expect(dialog.getByRole("checkbox").first()).toBeVisible();
    await shoot(page, "rencana-" + width);
    await page.keyboard.press("Escape");

    await main.getByRole("button", { name: /Menunggu/ }).click();
    await shoot(page, "jadwal-" + width);
    await dialog.getByRole("button", { name: "Kembalikan" }).click();
    await dialog.getByRole("textbox", { name: "Alasan" }).fill("pendek");
    await dialog.getByRole("button", { name: "Kembalikan" }).click();
    await expect(dialog.getByRole("alert")).toBeVisible();
    await shoot(page, "kembalikan-" + width);
    await dialog.getByRole("button", { name: "Batal" }).click();
    await dialog.getByRole("button", { name: "Setujui" }).click();
    await expect(dialog.getByText("Berjalan")).toBeVisible();
    await dialog.getByRole("button", { name: "Akhiri pembagian" }).click();
    const ask = page.getByRole("alertdialog");
    await expect(ask.getByText(/tetap di tabungan mereka/)).toBeVisible();
    await shoot(page, "akhiri-" + width);
    await ask.getByRole("button", { name: "Akhiri pembagian" }).click();
    await expect(dialog.getByText("Selesai")).toBeVisible();
    await fits(page, width);
  });
}

async function type(page: Page, digits: string) {
  await page.keyboard.type(digits, { delay: 20 });
}

async function shoot(page: Page, name: string) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/pembagian-${name}.png` });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
}
