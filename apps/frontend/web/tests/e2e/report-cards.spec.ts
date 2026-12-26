import { expect, test, type Page } from "@playwright/test";

import { openSchoolHome, pick } from "./workspace-helpers";

for (const width of [360, 1280]) {
  test("a class goes from subjects to printed report cards at " + width, async ({ page }) => {
    test.setTimeout(150_000);
    await page.setViewportSize({ width, height: 900 });
    const unit = await openSchoolHome(page);
    const main = page.getByRole("main");
    const dialog = page.getByRole("dialog");

    await page.goto(`/institution/subjects?unit=${unit}`);
    await expect(main.getByText("Matematika")).toBeVisible();
    await shoot(page, "1-mapel-" + width);
    await fits(page, width);
    await button(page, "Tambah mapel").click();
    await dialog.getByRole("button", { name: "Tambah mapel" }).click();
    await expect(dialog.getByText("Wajib diisi.").first()).toBeVisible();
    await shoot(page, "2-mapel-baru-" + width);
    await dialog.getByRole("textbox", { name: "Nama mapel" }).fill("Bahasa Sunda");
    await dialog.getByRole("textbox", { name: "Kode" }).fill("sunda");
    await pick(dialog, "Kelompok", "Muatan lokal");
    await dialog.getByRole("button", { name: "Tambah mapel" }).click();
    await expect(main.getByText("Bahasa Sunda")).toBeVisible();

    await page.goto(`/institution/teaching?unit=${unit}`);
    await shoot(page, "3-pengajar-" + width);
    await main.getByRole("button", { name: /5A/ }).click();
    await pick(dialog, "Salin dari rombel lain", "4A");
    await shoot(page, "4-pengajar-5a-" + width);
    await dialog.getByRole("button", { name: "Simpan" }).click();
    await expect(main.getByRole("button", { name: /5A/ })).toContainText("8 mapel");

    // The teacher fills in one column and what is typed stays until it is saved.
    await page.goto(`/assessment/gradebook?unit=${unit}`);
    await expect(main.getByRole("button", { name: /4A/ })).toBeVisible();
    await shoot(page, "5-nilai-" + width);
    await fits(page, width);
    await main.getByRole("button", { name: /4A/ }).click();
    await expect(main.getByText("Murid")).not.toHaveCount(0);
    await shoot(page, "6-nilai-murid-" + width);
    await fits(page, width);
    await button(page, "Kirim nilai").click();
    await expect(page.getByRole("alertdialog")).toContainText("3 murid belum lengkap");
    await page.getByRole("button", { name: "Lengkapi dulu" }).click();
    for (const title of ["Tugas luas", "Ujian akhir semester"]) {
      if (width < 768) await pick(page, "Penilaian", title);
      const cells = main.getByRole("textbox", { name: new RegExp("^" + title) });
      await cells.nth(5).click();
      for (const score of ["81", "68", "90"]) {
        await page.keyboard.type(score);
        await page.keyboard.press("Enter");
      }
    }
    await expect(main.getByText("6 perubahan belum disimpan")).toBeVisible();
    await shoot(page, "7-belum-simpan-" + width);
    await button(page, "Kembali ke daftar nilai").click();
    await expect(page.getByRole("alertdialog")).toContainText("Tinggalkan nilai ini?");
    await page.getByRole("button", { name: "Tetap di sini" }).click();
    await button(page, "Simpan nilai").click();
    await expect(main.getByText("6 perubahan belum disimpan")).toHaveCount(0);
    const low =
      (await main
        .getByRole("textbox", { name: /^Ujian/ })
        .nth(6)
        .getAttribute("aria-label")) ?? "";
    const pupil = low.split(", ").at(-1) ?? "";
    await main.getByRole("button", { name: pupil, exact: true }).click();
    await dialog.getByRole("textbox", { name: "Setelah remedial" }).last().fill("78");
    await shoot(page, "8-remedial-" + width);
    await dialog.getByRole("button", { name: "Simpan nilai" }).click();
    await expect(main.getByText("Remedial 78")).toBeVisible();
    await button(page, "Atur penilaian").click();
    await shoot(page, "9-atur-" + width);
    await dialog.getByRole("button", { name: "Batal" }).click();
    await button(page, "Kirim nilai").click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Kirim nilai" }).click();
    await expect(main.getByText("Terkirim")).toBeVisible();
    await shoot(page, "10-terkirim-" + width);

    // The homeroom teacher takes the absences from the register, adds a note and sends the class on.
    await openReports(page);
    await shoot(page, "11-rapor-" + width);
    await main.getByRole("button", { name: /4A/ }).click();
    await expect(main.getByText("Nilai dari pengajar")).toBeVisible();
    await shoot(page, "12-rapor-4a-" + width);
    await fits(page, width);
    await button(page, "Pakai data presensi").click();
    await expect(main.getByText("Belum diisi")).toHaveCount(0);
    await main.getByRole("button", { name: /Sakit/ }).first().click();
    await shoot(page, "13-lengkapi-" + width);
    await dialog.getByRole("textbox", { name: /Catatan/ }).fill("Tekun dan berani bertanya.");
    await dialog.getByRole("button", { name: "Simpan dan lanjut" }).click();
    await expect(dialog.getByText("2 dari 8 murid")).toBeVisible();
    await dialog.getByRole("button", { name: "Batal" }).click();
    await button(page, "Kirim ke kepala sekolah").click();
    await page
      .getByRole("alertdialog")
      .getByRole("button", { name: "Kirim ke kepala sekolah" })
      .click();
    await expect(main.getByText("Menunggu kepala sekolah")).toBeVisible();

    await button(page, "Terbitkan rapor").click();
    await shoot(page, "14-terbitkan-" + width);
    await page.getByRole("alertdialog").getByRole("button", { name: "Terbitkan rapor" }).click();
    await expect(main.getByText("Terbit", { exact: true })).toBeVisible();
    await button(page, "Lihat rapor").click();
    await expect(main.getByText("Laporan Hasil Belajar")).toBeVisible();
    await expect(main.getByText(/^Revisi 1/)).toBeVisible();
    await shoot(page, "15-kertas-" + width, true);
    await fits(page, width);

    await page.evaluate(() => {
      window.print = () => undefined;
    });
    await button(page, "Cetak semua (8)").click();
    await expect(page.locator(".doc-print .doc-sheet")).toHaveCount(8);
    await page.emulateMedia({ media: "print" });
    await expect(page.locator(".doc-print .doc-sheet").first()).toBeVisible();
    await expect(page.getByRole("main")).toBeHidden();
    await shoot(page, "16-cetak-" + width);
    await page.emulateMedia({ media: null });
    if (width === 1280 && process.env.SHOTS)
      await page.pdf({ path: `${process.env.SHOTS}/rapor-cetak.pdf`, preferCSSPageSize: true });
    await page.evaluate(() => window.dispatchEvent(new Event("afterprint")));
    await expect(page.locator(".doc-print")).toHaveCount(0);
  });
}

/** The mock keeps its state in memory, so the page changes inside the app. */
async function openReports(page: Page) {
  const menu = page.getByRole("button", { name: "Buka menu" });
  if (await menu.isVisible()) await menu.click();
  const link = page.getByRole("link", { name: "Rapor", exact: true }).filter({ visible: true });
  await link.first().click();
  await expect(page).toHaveURL(/report-cards/);
}

const button = (page: Page, name: string) =>
  page.getByRole("main").getByRole("button", { name }).filter({ visible: true }).first();

async function shoot(page: Page, name: string, fullPage = false) {
  const dir = process.env.SHOTS;
  if (!dir) return;
  await page.waitForTimeout(350);
  await page.screenshot({ path: `${dir}/rapor-${name}.png`, fullPage });
}

async function fits(page: Page, width: number) {
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBe(width);
}
